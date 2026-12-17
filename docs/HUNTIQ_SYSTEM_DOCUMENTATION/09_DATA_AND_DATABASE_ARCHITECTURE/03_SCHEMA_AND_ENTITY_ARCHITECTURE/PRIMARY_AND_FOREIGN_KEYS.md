# Primary and Foreign Keys

**Source:** `backend/internal/database/migrations/001_schema.sql`, `backend/internal/database/migrations/057_database_integrity_constraints_and_indexes.sql`

## Primary Key Strategy

HUNTIQ uses two primary key strategies:

### SERIAL (Auto-increment integer) — Default for most tables

```sql
CREATE TABLE IF NOT EXISTS products (id SERIAL PRIMARY KEY);
```

SERIAL generates a PostgreSQL SEQUENCE-backed integer. All 60 of the standard tables use SERIAL integer PKs. This is consistent with the pgx v5 driver's typed scan functions and provides compact, sortable, and cacheable keys.

### Natural Key — financial_scenarios

```sql
CREATE TABLE IF NOT EXISTS financial_scenarios (id VARCHAR(50) PRIMARY KEY);
```

The `financial_scenarios` table uses a string key (scenario name) as the PK. This is the only table with a natural primary key.

### Composite Primary Key — admin_permissions

```sql
CREATE TABLE IF NOT EXISTS admin_permissions (
    admin_id INT NOT NULL,
    permission VARCHAR(50) NOT NULL,
    PRIMARY KEY (admin_id, permission)
);
```

This is the only table with a composite PK. It models the many-to-many relationship between admins and their permissions.

## Self-Referential Foreign Keys

Two tables use self-referential FKs for hierarchical data:

### category_hierarchy

```sql
-- parent_id references the same table
-- NULL = root category
category_hierarchy.parent_id → category_hierarchy(id) ON DELETE RESTRICT
```

Recursive CTEs (`WITH RECURSIVE`) are used for ancestor/descendant queries. The `get_category_ancestors()` and `get_category_descendants()` PL/pgSQL functions implement this in `038_core_views.sql`.

### location_hierarchy

```sql
-- parent_id references the same table
-- NULL = top-level region
location_hierarchy.parent_id → location_hierarchy(id) ON DELETE RESTRICT
```

## ON DELETE Behavior

| Relationship | ON DELETE |
|-------------|-----------|
| `products.seller_id → users` | RESTRICT (cannot delete user with products) |
| `products.category_id → category_hierarchy` | RESTRICT |
| `product_images.product_id → products` | CASCADE (images deleted with product) |
| `product_attributes.product_id → products` | CASCADE |
| `order_requests.product_id → products` | RESTRICT (cannot delete product with orders) |
| `category_hierarchy.parent_id → self` | RESTRICT (cannot delete parent with children) |
| `location_hierarchy.parent_id → self` | RESTRICT |
| `notifications.user_id → users` | CASCADE |
| `otp_codes.user_id → users` | CASCADE |

The CASCADE vs RESTRICT choices protect referential integrity while allowing cleanup of dependent records.
