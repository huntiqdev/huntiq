# Indexes and Query Optimization

**Pillar:** 09 — Data and Database Architecture  
**Status:** PARTIALLY_DOCUMENTED — migrations define indexes; query plans and production performance are unverified.  
**Sources:** `backend/internal/database/migrations/040_search_trigram_indexes.sql`, `047_enterprise_performance_indexes_and_documentation.sql`, `057_database_integrity_constraints_and_indexes.sql`, `backend/internal/repository/`

The checked-in migrations create B-tree, GIN/trigram, and composite/partial indexes for selected listing, category, location, and search operations. Search implementation details are documented in the search domain; index presence does not prove that a specific query uses an index.

The Go application uses a pgx connection pool (default max 25/min 5, with configured lifetime limits). These values are not benchmark results. No production `EXPLAIN ANALYZE`, representative dataset, load-test result, or measured query latency was found in this documentation review.

Use the migration files and current repository SQL as the authority for exact index names and predicates. Do not assume every foreign key or filter has a matching index.
