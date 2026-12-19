# Database Performance

**Pillar:** 09 — Data and Database Architecture  
**Status:** UNVERIFIED for production performance; source configuration and query code are available.  
**Sources:** `backend/internal/config/config.go`, `backend/internal/database/db.go`, repository SQL and index migrations

The default pgx pool has a maximum of 25 and minimum of 5 connections; connections have a 30-minute maximum lifetime and 5-minute idle limit. Production `DATABASE_URL`, pool overrides, database capacity, and query behavior were not inspected.

Repositories use parameterized pgx calls and selected queries build filters from code-controlled SQL fragments. Product search and approved-listing queries are defined in repository code and supported by indexes from the migration chain. Redis may back selected cache operations when configured and reachable; otherwise cache operations use in-memory storage. This cache is not the route rate limiter.

No production query plans, `EXPLAIN ANALYZE` results, throughput measurements, or database saturation results are documented. Example query shapes in earlier versions were illustrative, not verified benchmark evidence.
