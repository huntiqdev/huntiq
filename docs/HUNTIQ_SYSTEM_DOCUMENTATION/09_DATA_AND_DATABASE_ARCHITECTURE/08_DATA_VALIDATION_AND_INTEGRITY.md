# Data Validation and Integrity

**Source:** `backend/internal/database/migrations/041_schema_integrity_and_sequences.sql`, `backend/internal/database/migrations/057_database_integrity_constraints_and_indexes.sql`

## Three-Layer Validation

HUNTIQ validates data at three layers:

1. **Application layer** (Go handlers) — Type checking, format validation, business rule validation
2. **Database constraint layer** (PostgreSQL) — ENUM types, CHECK constraints, FK constraints, UNIQUE constraints, NOT NULL
3. **Trigger layer** (PL/pgSQL triggers) — Cross-table consistency, audit logging

## ENUM Type Validation

PostgreSQL ENUM types provide strict value constraints at the database level. If an application bug attempts to insert an invalid enum value, PostgreSQL rejects it with an error:

```sql
INSERT INTO products (condition) VALUES ('invalid'); -- ERROR
INSERT INTO products (condition) VALUES ('like_new'); -- OK
```

Defined ENUMs: `seller_tier`, `buyer_tier`, `admin_role`, `product_condition`, `product_status`, `transaction_status`, `order_status`, `admin_action`, `listing_type`, `rental_duration_unit`.

## CHECK Constraints

| Table | Column | Constraint |
|-------|--------|-----------|
| `products` | `price` | `CHECK (price >= 0)` |
| `products` | `rental_price` | `CHECK (rental_price IS NULL OR rental_price >= 0)` |
| `financial_tax_rules` | `rate` | `CHECK (rate >= 0 AND rate <= 1)` |
| `financial_assumptions` | Percentage fields | Range checks for valid percentages |

## NOT NULL Constraints

Critical columns with NOT NULL:
- `products.title`, `products.price`, `products.seller_id`, `products.category_id`, `products.status`
- `users.phone`, `users.role`, `users.created_at`
- `transactions.amount`, `transactions.status`, `transactions.seller_id`
- `otp_codes.expires_at`, `otp_codes.user_id`
- `admin_permissions.admin_id`, `admin_permissions.permission`

## Schema Integrity Migration

Migration `041_schema_integrity_and_sequences.sql` performs a comprehensive integrity pass:
- Verifies all sequence values are consistent with max existing IDs
- Resets sequences if needed (after data imports or bulk operations)
- Adds any missing NOT NULL constraints
- Validates existing FK relationships

This migration was particularly important after the schema restructuring during the master cleanup sprint.

## Migration 057: Comprehensive Constraints

Migration `057_database_integrity_constraints_and_indexes.sql` adds:
- All missing FK constraints that should have been in earlier migrations
- Composite unique constraints
- Additional CHECK constraints for data quality
- Performance indexes that support constraint enforcement

## Application-Level Validation Examples

Go handlers validate before database insertion:

| Validation | Example |
|-----------|---------|
| Price ≥ 0 | Rejected with HTTP 400 before DB insert |
| Title length | Max 200 characters enforced in handler |
| Category ID exists | Verified before product creation |
| Phone number format | Ethiopian phone format validation |
| File type | MIME type check before upload storage |

The combination of application validation (fast, user-friendly errors) and database constraints (defense in depth) ensures data integrity even when the application layer has bugs.
