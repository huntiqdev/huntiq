# Data Normalization

**Source:** `backend/internal/database/migrations/`

## Normalization Level

HUNTIQ's schema is generally in **Third Normal Form (3NF)** for core tables. Some deliberate denormalizations exist for performance.

## 3NF Compliance

### products Table

- `products` stores only the product's own attributes
- Category name is NOT stored in `products` — it's always joined from `category_hierarchy`
- Location name is NOT stored in `products` — always joined from `location_hierarchy`
- Seller name is NOT stored in `products` — always joined from `users`

### Category Hierarchy

- Category names (all 4 languages) are stored only in `category_hierarchy`
- `category_aliases` stores alternative names and transliterations without duplicating the canonical name
- Category attributes are defined in `attribute_definitions` and linked via `category_attributes`

### User Data

- Seller and buyer accounts share the `users` table with a role discriminator
- No separate `sellers` or `buyers` tables — all user data is in `users`
- This avoids data duplication between account types

## Deliberate Denormalizations

### View Count in products

`products.view_count` is a denormalized counter. This avoids a COUNT query on a hypothetical `product_views` table for every product listing retrieval.

**Tradeoff:** This requires careful increment logic to avoid race conditions (handled by `UPDATE products SET view_count = view_count + 1 WHERE id = $1`).

### Canonical Entity ID

`products.canonical_entity_id` (migration `055`) is a denormalized cross-category reference. It stores a precomputed canonical entity association rather than requiring a join through the classification engine on every query.

### Financial Assumptions Snapshot

The `financial_actuals` table stores point-in-time snapshots of financial data rather than recomputing from raw transactions. This is a deliberate denormalization for the financial planning module.

### Search Analytics

`search_analytics` stores pre-aggregated search data rather than raw log events. This avoids expensive aggregation queries for the AI trend summary.

## Polymorphic Schema Patterns

Migration `060_solid_polymorphic_schema_consolidation.sql` consolidates polymorphic patterns. Some tables use a discriminator column (`entity_type`) to reference different entity types (products, services, jobs) through a single classification table.

This pattern reduces the number of tables but requires application-level type checking.
