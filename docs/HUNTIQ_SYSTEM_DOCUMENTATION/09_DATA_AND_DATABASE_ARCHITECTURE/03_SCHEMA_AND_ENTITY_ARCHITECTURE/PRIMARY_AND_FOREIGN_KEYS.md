# Primary and Foreign Keys

**Pillar:** 09 — Data and Database Architecture  
**Status:** PARTIALLY_DOCUMENTED — representative key patterns are migration-backed; table-wide key counts and deployed state are unverified.  
**Sources:** `backend/internal/database/migrations/001_schema.sql`–`078_taxonomy_seed_guard.sql`

## Key Patterns in the Checked-in Migrations

Core marketplace entities such as `users`, `products`, categories, and locations begin with integer identity keys. Other migrations use table-specific designs, including compound uniqueness/identity, string identifiers, and references to existing keys. Therefore a project-wide statement that every table uses one key strategy is not supported.

Examples to verify at the migration that owns each table:

- `products.id` and `users.id` are integer primary keys in the baseline schema.
- `admin_permissions` associates an admin and a permission; inspect its owning migration for the exact primary/unique key definition.
- `financial_scenarios` has a domain-specific identifier; do not assume it follows the numeric entity pattern.
- Later session, audit, finance, and governance migrations introduce additional primary and foreign keys beyond the initial schema.

## Relationship Rules

Foreign keys and delete actions are declared table by table. Examples include listing ownership, product images, category/location parent relationships, transaction references, and admin geographic assignments. Cascading, restrictive, `SET NULL`, and absent foreign keys all occur in the schema; the application meaning must be checked against the exact migration rather than inferred from column names.

## Verification Boundary

This document is not a generated catalog of all keys. The checked-in migration chain through 078 is the source for the intended schema, but it does not establish the production database's current keys or migration state. Compare a schema dump and migration ledger before making deployment-specific claims.
