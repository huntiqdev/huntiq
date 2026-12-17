# Indexes and Query Optimization

**Source:** `backend/internal/database/migrations/040_search_trigram_indexes.sql`, `backend/internal/database/migrations/047_enterprise_performance_indexes_and_documentation.sql`, `backend/internal/database/migrations/057_database_integrity_constraints_and_indexes.sql`

## Index Strategies

### B-tree Indexes (Standard)

Applied to all foreign key columns and frequently filtered columns:

| Table | Indexed Column(s) | Purpose |
|-------|------------------|---------|
| `products` | `seller_id` | Seller's listing queries |
| `products` | `category_id` | Category browse queries |
| `products` | `location_id` | Location-filtered browse |
| `products` | `status` | Pending/approved filtering |
| `products` | `listing_type` | Sale/rent filtering |
| `products` | `condition` | Condition filtering |
| `products` | `price` | Price range queries |
| `products` | `created_at` | Recency sorting |
| `category_hierarchy` | `parent_id` | Child category queries |
| `category_hierarchy` | `slug` (UNIQUE) | Slug-based lookup |
| `location_hierarchy` | `parent_id` | Child location queries |
| `location_hierarchy` | `slug` (UNIQUE) | Slug-based lookup |
| `users` | `phone, role` (UNIQUE) | Login/registration lookup |

### Full-Text Search (GIN tsvector)

Products table has a `tsvector` column (or generated column) on `title` and `description` with a GIN index. Queries use `to_tsquery` for fast full-text search.

### Trigram Indexes (GIN with pg_trgm)

Migration `040_search_trigram_indexes.sql` adds `gin_trgm_ops` indexes:

```sql
CREATE INDEX ON products USING GIN (title gin_trgm_ops);
CREATE INDEX ON category_hierarchy USING GIN (name_en gin_trgm_ops);
```

These enable:
- Partial match queries (`LIKE '%laptop%'`)
- Spelling-tolerance queries (fuzzy matching)
- Fast auto-complete suggestions

### GiST Indexes (btree_gist)

Used for EXCLUDE constraints and range queries. The `btree_gist` extension is installed for this purpose.

## Query Understanding Functions

Migration `039_query_understanding_functions.sql` adds PL/pgSQL functions that pre-process search queries:

| Function | Purpose |
|---------|---------|
| `normalize_search_query()` | Strips stopwords, normalizes Amharic Latin transliterations |
| `expand_search_tokens()` | Expands common abbreviations (e.g., "eth" → "ethiopia") |

These functions reduce the need for client-side query preprocessing.

## Connection Pool Efficiency

The `pgxpool` connection pool with 5–25 connections ensures:
- Connections are reused (avoid TCP/PostgreSQL handshake overhead)
- Idle connections maintained (avoid cold-start latency)
- Max connections limit prevents PostgreSQL connection exhaustion

## Performance Migration

Migration `047_enterprise_performance_indexes_and_documentation.sql` adds:
- Composite indexes for common filter combinations (e.g., `(category_id, status, listing_type)`)
- Partial indexes (e.g., `WHERE status = 'approved'` for active listings only)
- Index documentation comments

Partial indexes on `products WHERE status = 'approved'` are particularly effective because only ~30% of listings are active at any time. Filtering on the smaller active set without scanning rejected/pending records significantly reduces I/O.
