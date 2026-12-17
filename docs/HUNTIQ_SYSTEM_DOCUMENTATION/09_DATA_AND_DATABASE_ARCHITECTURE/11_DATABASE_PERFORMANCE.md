# Database Performance

**Source:** `backend/internal/config/config.go`, `backend/internal/database/migrations/047_enterprise_performance_indexes_and_documentation.sql`

## Connection Pool Performance

| Parameter | Value | Performance Impact |
|-----------|-------|------------------|
| Max connections | 25 | Prevents PostgreSQL max_connections exhaustion |
| Min connections | 5 | Keeps warm connections for low-latency requests |
| Connection reuse | pgxpool | Avoids TCP + authentication overhead per query |

Each pgx connection uses the extended query protocol with binary parameter encoding, which is faster than text-mode queries for numeric parameters.

## Query Performance Patterns

### Product Listing Query (Hot Path)

The most frequent query is public product browsing:

```sql
SELECT p.*, ch.name_en AS category_name, lh.name AS location_name
FROM products p
JOIN category_hierarchy ch ON p.category_id = ch.id
JOIN location_hierarchy lh ON p.location_id = lh.id
WHERE p.status = 'approved'
  AND (p.category_id = $1 OR $1 IS NULL)
  AND (p.location_id = $2 OR $2 IS NULL)
  AND (p.listing_type = $3 OR $3 IS NULL)
  AND (p.price >= $4 OR $4 IS NULL)
  AND (p.price <= $5 OR $5 IS NULL)
ORDER BY p.created_at DESC
LIMIT $6 OFFSET $7
```

This query uses:
- Partial index on `products WHERE status = 'approved'`
- B-tree index on `category_id`, `location_id`, `listing_type`, `price`
- B-tree index on `created_at` for the ORDER BY

### Full-Text Search Query

```sql
SELECT p.*, ts_rank(to_tsvector('english', p.title || ' ' || p.description), plainto_tsquery($1)) AS rank
FROM products p
WHERE p.status = 'approved'
  AND to_tsvector('english', p.title || ' ' || p.description) @@ plainto_tsquery($1)
ORDER BY rank DESC
LIMIT $2
```

Uses GIN index on the `tsvector` column.

### Category Hierarchy Query (Recursive)

```sql
WITH RECURSIVE descendants AS (
    SELECT id, parent_id, name_en, slug, level FROM category_hierarchy WHERE id = $1
    UNION ALL
    SELECT ch.id, ch.parent_id, ch.name_en, ch.slug, ch.level
    FROM category_hierarchy ch
    JOIN descendants d ON ch.parent_id = d.id
)
SELECT * FROM descendants ORDER BY level, display_order;
```

The recursive CTE is bounded by tree depth (typically 4–6 levels for HUNTIQ's category taxonomy).

## Enterprise Performance Indexes

Migration `047_enterprise_performance_indexes_and_documentation.sql` adds:

| Index | Table | Columns | Type |
|-------|-------|---------|------|
| Active listings composite | `products` | `(status, category_id, listing_type)` | B-tree |
| Price range | `products` | `(price) WHERE status = 'approved'` | Partial B-tree |
| Recent listings | `products` | `(created_at DESC) WHERE status = 'approved'` | Partial B-tree |
| Search terms | `search_analytics` | `(query_text)` | GIN trigram |
| Category name search | `category_hierarchy` | `(name_en)` | GIN trigram |

## Identified Performance Considerations

| Concern | Mitigation |
|---------|-----------|
| AI trend query on large `search_analytics` table | Covered by search term index |
| Recursive category hierarchy with deep trees | Tree depth kept ≤ 6; B-tree on parent_id |
| View count increment under high concurrency | Atomic SQL update; no application lock |
| Connection exhaustion under traffic spikes | pgxpool max 25 connections + queue |

## Redis Caching (Optional)

When `REDIS_ADDR` is configured, Redis is available for caching:
- Frequently accessed category trees
- Location hierarchy snapshots
- Platform settings

The specific caching strategy depends on the application cache layer (`backend/internal/cache/cache.go`). Redis is optional and the application functions without it.
