# Database Overview

**Source:** `backend/internal/database/migrations/001_schema.sql`, `backend/internal/config/config.go`, `backend/go.mod`

## Technology Choice

PostgreSQL is the sole persistent data store for HUNTIQ. The choice provides:
- Rich constraint system (CHECK, FK, UNIQUE, EXCLUDE)
- Full-text search with `tsvector`/`tsquery`
- Trigram similarity via `pg_trgm` extension
- Hierarchical data via `ltree` extension
- JSON support for flexible attribute storage
- Advanced indexing (GiST, GIN, B-tree)
- Procedural language (PL/pgSQL) for triggers and functions

## Connection Configuration

| Parameter | Env Var | Default |
|-----------|---------|---------|
| Host | `DB_HOST` | `localhost` |
| Port | `DB_PORT` | `5432` |
| User | `DB_USER` | — (required) |
| Password | `DB_PASSWORD` | — |
| Database name | `DB_NAME` | — (required) |
| SSL mode | `DB_SSLMODE` | `disable` |
| Max connections | `DB_MAX_CONNS` | 25 |
| Min connections | `DB_MIN_CONNS` | 5 |

Alternatively, `DATABASE_URL` can be set as a full connection string (used by cloud platforms like Render, Nhost, Railway).

## Installed Extensions

Installed in `001_schema.sql`:

| Extension | Purpose |
|-----------|---------|
| `pg_trgm` | Trigram-based text similarity and fast LIKE queries |
| `btree_gist` | GiST index support for B-tree operators (used for EXCLUDE constraints) |
| `unaccent` | Accent-insensitive text search |
| `uuid-ossp` | UUID generation functions |
| `ltree` | Hierarchical label tree data type (used in location and category hierarchies) |

## Schema Architecture

The table groupings below are representative, not an exhaustive or live table-count assertion. The current checked-in schema reference covers migrations 001–077; applied state must be checked in the target database.

The schema is organized into functional domains:

| Domain | Tables |
|--------|--------|
| User management | `users` |
| Seller accounts | In `users` with role discriminator |
| Buyer accounts | In `users` with role discriminator |
| Admin accounts | In `users` with `admin_*` supplementary tables |
| Products/Listings | `products`, `product_images`, `product_attributes` |
| Categories | `category_hierarchy`, `category_aliases`, `category_attributes`, `category_redirects` |
| Locations | `location_hierarchy`, `locations` |
| Orders | `order_requests` |
| Transactions | `transactions` |
| Payments | Multiple tables via `046_unified_payments_and_accounting_architecture.sql` |
| Financial/FPA | `financial_*` tables |
| AI/Search | `search_analytics` |
| Notifications | `notifications`, `admin_notifications` |
| Auth | `otp_codes`, `user_refresh_tokens`, `admin_sessions`, `admin_passkeys` |
| Audit | `admin_logs`, `settings_change_log`, `financial_audit_logs` |
| Classification | Via migrations `042`, `043`, `049` |
