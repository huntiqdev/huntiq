# Search Performance

**Document ID:** 03/04/SEARCH_PERFORMANCE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** UNVERIFIED for production latency and capacity. Source-defined indexes and cache behavior are described below.

## Query Path

Product search and listing filters execute through PostgreSQL. ProductRepo uses bounded pagination, parameterized filter values, full-text search conditions, hierarchy functions, and optional coordinate-distance calculations. Query plans and production data volume determine actual response time.

## Index and Cache Support

Checked-in migrations define indexes for selected listing filters and search-related columns. Category-tree responses use the configured cache abstraction with a one-hour response TTL; selected category repository results also use a process-level cache with a 15-minute age limit. Product search results and category autocomplete datasets are not documented as cached.

Redis is optional. When configured and reachable, the cache abstraction uses it; otherwise, it falls back to process-local memory. That fallback is not shared across application instances.

## Targets and Verification

No approved search P95/P99 target or measured latency result is available in this repository review. The former targets of 500 ms, 1,000 ms, and 100 ms were proposals without supporting benchmark evidence and are not product guarantees.

Performance verification should record representative data volume, query plan, indexes used, database settings, warm/cold cache behavior, concurrency, and measured percentiles. No such benchmark is claimed here.

Source anchors: backend/internal/repository/product_repo.go, backend/internal/repository/category_hierarchy_repo.go, backend/internal/handler/category_handler.go, backend/internal/cache/cache.go, and relevant SQL migrations.
