# Database Technology Inventory

**Source:** `backend/go.mod`, `backend/internal/database/migrations/001_schema.sql`

## Driver and ORM

| Component | Technology | Version |
|-----------|-----------|---------|
| PostgreSQL driver | pgx | v5.12.0 |
| Connection pooling | pgxpool (bundled with pgx) | v5.12.0 |
| ORM | None — raw SQL throughout | — |

HUNTIQ uses no ORM. All queries are handwritten SQL using pgx's parameterized query API. This provides full control over query plans and avoids N+1 problems.

## pgx v5 Features Used

| Feature | Usage |
|---------|-------|
| `pgxpool.Pool` | Connection pool management |
| `pool.Query()` | Multi-row queries |
| `pool.QueryRow()` | Single-row queries |
| `pool.Exec()` | DML without result set |
| `pgx.Rows.Scan()` | Row scanning |
| Parameterized queries | All queries use `$1`, `$2`, ... placeholders |
| Context-aware queries | All queries accept `context.Context` for timeout/cancellation |

## PostgreSQL Features Used

| Feature | Used In |
|---------|---------|
| SERIAL / BIGSERIAL primary keys | Most tables |
| ENUM types | `seller_tier`, `buyer_tier`, `admin_role`, `product_condition`, `product_status`, `transaction_status`, `order_status`, `admin_action`, `listing_type`, `rental_duration_unit` |
| `tsvector` / `tsquery` | Full-text search on products |
| Trigram indexes (`pg_trgm`) | Similarity search on names and titles |
| Recursive CTEs | Category ancestor/descendant queries |
| PL/pgSQL functions | 4 search and query understanding functions |
| Triggers | SQL trigger definitions are distributed across migrations; current live count is not verified |
| Views | View definitions are distributed across migrations; current live count is not verified |
| `ltree` | Location and category hierarchical path queries |
| `uuid-ossp` | UUID generation for session and referral tokens |
| `unaccent` | Accent-insensitive search (Amharic Latin transliterations) |
| GiST indexes | EXCLUDE constraints and geometric queries |
| `JSONB` | Flexible attribute storage for products and classifications |

## Migration System

| Component | Technology |
|-----------|-----------|
| Migration runner | Custom Go code (`migrate.go`) |
| Migration format | Plain SQL files |
| Migration tracking | `schema_migrations` table |
| Migration ordering | Checked-in numeric prefix 001–077 |
| Migration execution | Sequential; most files use transactions, while recognized non-transactional operations use a separate path |

## Redis (Optional Cache)

| Component | Technology | Version |
|-----------|-----------|---------|
| Redis client | go-redis | v9.23.0 |
| Usage | Session caching, rate limiting state | — |
| Configuration | Optional — disabled when `REDIS_ADDR` is empty | — |
