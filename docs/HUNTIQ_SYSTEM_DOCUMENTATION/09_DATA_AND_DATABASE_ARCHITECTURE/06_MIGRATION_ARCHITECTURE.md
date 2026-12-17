# Migration Architecture

**Source:** `backend/internal/database/migrate.go`, `backend/internal/database/migrations/`

## Migration System Design

HUNTIQ uses a custom Go migration runner (not a third-party migration tool like goose or migrate). Migrations are plain SQL files in `backend/internal/database/migrations/`.

## Migration File Naming

```
NNN_description.sql
```

- `NNN` is a zero-padded 3-digit sequential number
- Underscore-separated description
- Always `.sql` extension

Example: `027_products.sql`, `046_unified_payments_and_accounting_architecture.sql`

## Migration Runner (`migrate.go`)

The runner:
1. Reads all `.sql` files from the `migrations/` directory
2. Sorts them by filename (lexicographic order = numeric order due to zero-padding)
3. Checks the `schema_migrations` table for already-applied versions
4. Skips migrations with matching versions in `schema_migrations`
5. Executes each new migration in a PostgreSQL transaction
6. Records the applied migration version in `schema_migrations`

### schema_migrations Table

```sql
CREATE TABLE IF NOT EXISTS schema_migrations (
    version character varying(255) PRIMARY KEY,
    applied_at timestamp with time zone NOT NULL DEFAULT now()
);
```

The version is the filename without the `.sql` extension (e.g., `027_products`).

## Migration Design Principles

### 1. Idempotent DDL

Migrations use `CREATE TABLE IF NOT EXISTS`, `CREATE INDEX IF NOT EXISTS`, and `CREATE TYPE ... IF NOT EXISTS` patterns to prevent errors on re-run:

```sql
DO $$ BEGIN
    CREATE TYPE seller_tier AS ENUM ('normal','gold','premium');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
```

### 2. Schema-First, Attributes-Later

Migration `001_schema.sql` creates all 61 table stubs with only a primary key column. Each subsequent migration (002–036) adds the actual columns, constraints, and indexes for one table.

This ensures:
- No ordering dependency between table attribute migrations
- All tables exist before FK constraints are added
- Large migrations remain focused on one domain area

### 3. Additive Only

Migrations only add new tables, columns, constraints, or indexes. They never:
- Drop columns (would break existing code)
- Rename columns (would break existing queries)
- Change column types destructively

Structural changes are handled by adding new columns and deprecating old ones through application logic.

## Migration Count

The final migration count is **65** (001–065). This was consolidated from an earlier count of 79 during the master cleanup sprint. The 79 migrations were merged and renumbered to 65 by:
- Merging small related migrations into single files
- Removing redundant or duplicate migrations
- Renaming remaining files sequentially

All 65 migrations are pre-recorded in `schema_migrations` as applied to prevent re-execution on existing deployments.
