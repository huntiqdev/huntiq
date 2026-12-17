# Caching and Storage

**Source:** `backend/internal/cache/cache.go`, `backend/internal/config/config.go`, `backend/internal/database/loccatdata/`, route composition in `backend/cmd/api/routes.go`

## Redis Cache Layer

`backend/internal/cache/cache.go` wraps go-redis v9. Behavior is strictly optional:

| `REDIS_ADDR` | Behavior |
|---------------|----------|
| empty | Cache disabled; application runs fully on PostgreSQL |
| set | Client connects with optional `REDIS_PASSWORD` and `REDIS_DB` index; used for cache and limiter state |

## HTTP-Level Caching Posture

The API is dynamically generated and per-user; no CDN page caching directives are emitted from application code. Public catalog endpoints rely on PostgreSQL query performance (partial/partial-composite indexes from migrations 040/047) rather than a response cache.

## Database-Adjacent Caching Decisions

| Data | Caching Approach |
|------|------------------|
| Category/location trees | Hierarchical queries with recursive CTEs; results are read-heavy and cheap to recompute per request; no application-level memoization |
| Platform settings | Read from `platform_settings` per need; admin updates take effect immediately because values are not cached in-process |
| Product view counters | Denormalized column with atomic increments instead of a cache |
| Search analytics trends | Pre-aggregated rows in `search_analytics` queried by the AI trend tool |

## Persistent Storage

| Store | Contents | Location |
|-------|----------|----------|
| PostgreSQL | All structured data — 61 tables, 22 views, 20 triggers (Pillar 09) | Platform DB |
| Upload filesystem | Product images, verification documents | `UPLOAD_DIR` (default `./uploads`) — **not** part of database backups; separate file backup required |
| Seed/master data | Category families, ET location tree (417 nodes), manifest, search config | `backend/internal/database/loccatdata/` |
| AI policy | Domain/intent/language policy (v2.0) | `backend/ai/policy.json` |
| AI chat content | Nothing persisted — transcript retention disabled by policy |

## Integrity Notes

- Uploaded files are validated (MIME/magic bytes, size cap, 20/hour rate) before storage, and filenames are server-controlled.
- Nothing security-sensitive is stored in Redis by design; secrets remain environment-only.
- The uploads directory must be provisioned with capacity headroom for product images and KYC documents and included in backup policies separately from the database.
