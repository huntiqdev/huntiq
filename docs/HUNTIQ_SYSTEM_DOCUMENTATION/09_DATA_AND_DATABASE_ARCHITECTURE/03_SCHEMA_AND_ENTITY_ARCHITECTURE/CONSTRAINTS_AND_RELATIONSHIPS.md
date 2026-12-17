# Constraints and Relationships

**Source:** `backend/internal/database/migrations/057_database_integrity_constraints_and_indexes.sql`, `backend/internal/database/migrations/065_broker_identity_availability_financial_integrity.sql`

## Foreign Key Constraints

Key FK relationships:

| Child Table | FK Column | References |
|-------------|----------|-----------|
| `products` | `seller_id` | `users(id)` |
| `products` | `category_id` | `category_hierarchy(id)` |
| `products` | `location_id` | `location_hierarchy(id)` |
| `product_images` | `product_id` | `products(id)` |
| `product_attributes` | `product_id` | `products(id)` |
| `product_attributes` | `attribute_id` | `attribute_definitions(id)` |
| `order_requests` | `product_id` | `products(id)` |
| `order_requests` | `buyer_id` | `users(id)` |
| `transactions` | `product_id` | `products(id)` |
| `transactions` | `seller_id` | `users(id)` |
| `transactions` | `buyer_id` | `users(id)` |
| `category_hierarchy` | `parent_id` | `category_hierarchy(id)` (self-referential) |
| `location_hierarchy` | `parent_id` | `location_hierarchy(id)` (self-referential) |
| `category_aliases` | `category_id` | `category_hierarchy(id)` |
| `category_attributes` | `category_id` | `category_hierarchy(id)` |
| `admin_permissions` | `admin_id` | `users(id)` |
| `admin_passkeys` | `admin_id` | `users(id)` |
| `admin_sessions` | `admin_id` | `users(id)` |
| `otp_codes` | `user_id` | `users(id)` |
| `user_refresh_tokens` | `user_id` | `users(id)` |
| `notifications` | `user_id` | `users(id)` |
| `seller_verification_documents` | `seller_id` | `users(id)` |
| `abuse_reports` | `reporter_id` | `users(id)` |
| `refund_requests` | `transaction_id` | `transactions(id)` |

Migration `057` adds comprehensive FK and unique constraints that were missing from earlier migrations.

Migration `065` adds broker identity and financial integrity constraints.

## UNIQUE Constraints

Key unique constraints:

| Table | Unique Columns | Purpose |
|-------|---------------|---------|
| `users` | `phone, role` | One registration per phone per role |
| `users` | `email` (where not null) | Unique email |
| `category_hierarchy` | `slug` | Unique URL-safe category identifier |
| `location_hierarchy` | `slug` | Unique URL-safe location identifier |
| `admin_passkeys` | `credential_id` | One credential per registered passkey |
| `platform_settings` | `key` | No duplicate setting keys |
| `schema_migrations` | `version` | Each migration applied once |

## CHECK Constraints

Key CHECK constraints:

| Table | Column | Constraint |
|-------|--------|-----------|
| `products` | `price` | `price >= 0` |
| `products` | `condition` | ENUM type enforces valid values |
| `users` | `role` | Valid role values only |
| `financial_tax_rules` | `rate` | `rate >= 0 AND rate <= 1` |
| `upgrade_requests` | `requested_tier` | Valid tier values |

## NOT NULL Enforcement

Critical columns with NOT NULL constraints:
- `users.phone`, `users.role`, `users.created_at`
- `products.title`, `products.price`, `products.seller_id`, `products.category_id`
- `transactions.amount`, `transactions.status`
- `otp_codes.code_hash`, `otp_codes.expires_at`
- `admin_permissions.admin_id`, `admin_permissions.permission`
