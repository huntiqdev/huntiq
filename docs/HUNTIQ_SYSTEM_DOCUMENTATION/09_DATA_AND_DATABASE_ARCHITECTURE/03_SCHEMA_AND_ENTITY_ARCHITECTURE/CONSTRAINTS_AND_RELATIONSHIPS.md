# Constraints and Relationships

**Pillar:** 09 — Data and Database Architecture  
**Status:** PARTIALLY_DOCUMENTED — examples below are migration-backed; this is not a complete constraint inventory or a live-database verification.  
**Sources:** `backend/internal/database/migrations/001_schema.sql`–`078_taxonomy_seed_guard.sql`

## Representative Relationships

| Relationship | Migration evidence | Meaning/limit |
|---|---|---|
| `products.seller_id → users.id` | `027_products.sql` | Listing ownership; that migration declares cascading delete behavior. |
| `products.category_hierarchy_id → category_hierarchy.id` | `027_products.sql` | Hierarchy classification reference; separate from the legacy `category_id` field. |
| `products.location_hierarchy_id → location_hierarchy.id` | `027_products.sql` | Product location in the location hierarchy; legacy `location_id` is a separate field. |
| `category_hierarchy.parent_id → category_hierarchy.id` | `041_schema_integrity_and_sequences.sql` | Category hierarchy is self-referential; that migration uses restrictive parent deletion. |
| `product_images.product_id → products.id` | `026_product_images.sql` | Image rows are dependent on their listing and are configured for cascade deletion. |
| `transactions.product_id → products.id` | `033_transactions.sql` | Financial transaction reference; deletion action and nullability are migration-specific. |
| `admin_location_assignments.admin_id/location_id → users/location_hierarchy` | `070_admin_location_assignments.sql` | Geographic assignments constrain administrative scope; related actor references can be nullable. |

This list is illustrative. Migrations add, alter, and occasionally consolidate constraints over time; do not use an early table definition alone as the current intended schema. For exact `ON DELETE`, nullability, and uniqueness behavior, inspect the final applicable migration sequence for the table.

## Constraint Families

- Primary/unique keys define row identity and uniqueness, including compound keys such as phone plus role where declared.
- Foreign keys encode only relationships explicitly declared in SQL; similarly named application fields may not have a foreign key.
- `CHECK` constraints protect selected values and relationships. For example, product rental and price constraints are declared in product migrations and reinforced in later migrations.
- Application validation and database constraints are complementary. Neither a model struct nor an API validator proves the live database has the intended constraint.

The repository's migrations have been reviewed through migration 078. A production schema/constraint dump and the deployed `schema_migrations` table were not inspected.
