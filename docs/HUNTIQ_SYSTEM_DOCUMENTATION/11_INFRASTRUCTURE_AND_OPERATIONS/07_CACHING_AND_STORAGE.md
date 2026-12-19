# Caching and Storage

**Pillar:** 11 — Infrastructure and Operations  
**Status:** PARTIALLY_IMPLEMENTED  
**Source scope:** backend/internal/cache/cache.go, category tree handlers/repositories, backend/internal/config/config.go, and checked-in database migrations.

## Cache Behavior

The application cache abstraction uses Redis when REDIS_ADDR is set and the connection succeeds. Otherwise, it falls back to a process-local in-memory cache. A local fallback is not shared between application instances.

The category tree endpoint caches serialized responses for one hour. CategoryHierarchyRepo also caches selected root/tree query results in process memory for up to 15 minutes. Category write handlers invalidate category tree keys, and repository write methods invalidate the repository cache. Cache correctness across instances therefore depends on using a shared reachable cache and the active invalidation paths.

This documents implemented category caching only. It does not claim every product/search response is cached or that Redis availability is required for application startup.

## Persistent Data

| Store | Contents and boundary |
|---|---|
| PostgreSQL | Application records and schema objects described by checked-in SQL migrations. The repository currently includes migration files through 077; this does not establish the live database's migration state. |
| Upload storage | Media and verification documents use the configured upload/storage paths. File persistence, access policy, and backup coverage depend on deployment configuration and have not been verified in a running deployment. |
| Taxonomy/master data | Category and location seed inputs live under backend/internal/database/loccatdata/. Their presence does not establish which rows are installed in a database. |
| Redis or process memory | Optional application-cache backend; it is not the durable source of account, listing, or payment records. |

## Operational Evidence Boundary

This source review did not inspect production cache configuration, upload volume mounts, object-storage credentials, backup jobs, or restoration results. Operators should verify those settings against the deployment environment rather than infer them from repository defaults.
