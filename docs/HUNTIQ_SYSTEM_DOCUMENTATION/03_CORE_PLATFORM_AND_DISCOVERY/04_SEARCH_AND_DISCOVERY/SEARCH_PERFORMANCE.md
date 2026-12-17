# Search Performance

**Document ID:** 03/04/SEARCH_PERFORMANCE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Performance Targets

- P95 search response time: under 500ms
- P99 search response time: under 1,000ms
- Autocomplete response time: under 100ms

## Index-Based Performance

The primary search performance mechanism is proper indexing:
- GIN index on `search_vector` for full-text search
- GIN trigram index on `title` for fuzzy matching
- B-tree indexes on `category_id`, `location_id`, `status`, `created_at`, `price` for filter operations

Queries that touch only indexed columns avoid full table scans. The PostgreSQL query planner uses these indexes automatically.

## Query Plan Analysis

For slow queries, use `EXPLAIN ANALYZE` to verify index usage. The search repository (`backend/internal/repository/search_repo.go`) should not use patterns that cause sequential scans on the full listings table.

Common performance pitfalls to avoid:
- `LIKE '%keyword%'` patterns that cannot use B-tree indexes (use trigram GIN instead)
- Functions on indexed columns in WHERE clauses that prevent index use
- N+1 queries when fetching listing details (use JOIN or batch fetch)

## Caching Strategy

**Category tree cache:** The 20,528-node category tree is cached entirely in memory (`backend/internal/cache/cache.go`) with a long TTL (e.g., 1 hour). Category tree requests are served from cache on the vast majority of requests.

**Search results cache:** Popular search queries (high frequency, stable results) can be cached for a short duration (60 seconds). This reduces load for trending searches. Status: NOT_IMPLEMENTED — requires query fingerprinting and cache invalidation logic.

**Autocomplete cache:** The category name and synonym dataset for autocomplete is cached entirely in memory, making autocomplete requests extremely fast.

## Connection Pooling

PostgreSQL connections are pooled by the Go backend. The pool size is configured via environment variables. Undersized pools cause query queuing; oversized pools strain PostgreSQL. See Pillar 11 for configuration guidance.

## Pagination Performance

Large result sets are paginated using `LIMIT/OFFSET`. For large offsets (page 50+), offset-based pagination degrades because PostgreSQL must scan and discard all preceding rows.

For better performance on deep pagination, keyset pagination (cursor-based) using the listing's `id` and `created_at` as the cursor is recommended. Status: the search API currently uses OFFSET pagination; keyset pagination is a future enhancement.

## Monitoring

Slow query monitoring logs are configured to capture queries exceeding 500ms. These logs are reviewed via the admin monitoring dashboard. See Pillar 11 for observability setup.
