# Scalability and Capacity Planning

**Pillar:** 11 — Infrastructure and Operations  
**Status:** UNVERIFIED for production capacity; source exposes configuration limits but no saturation measurements.  
**Sources:** `backend/internal/config/config.go`, `backend/internal/database/db.go`, `backend/cmd/api/routes.go`, `backend/internal/cache/cache.go`

## Source-derived limits

The pgx pool defaults to max 25/min 5 connections per API process. Route rate limiters have code-defined per-IP/per-user windows. Uploads are limited to 20 requests per hour and the AI routes to 30 requests per minute per IP. These are configuration values, not estimates of supported concurrency or throughput.

The cache can use Redis when configured and reachable, otherwise it falls back to in-process memory. This cache does not distribute Fiber rate-limit state. Local filesystem uploads are not automatically shared across API replicas.

## Scaling constraints

- Each API process starts its own optional Python AI subprocess; the checked-in backend image currently omits the Python runtime and AI files.
- In-process limiter state is not shared across replicas by the cache package.
- Local upload paths need shared or object storage for multi-instance consistency.
- PostgreSQL connection capacity must account for every replica and other clients.

No load test, production telemetry, autoscaling policy, or measured user/concurrency capacity was found in this review. Do not translate pool/rate-limit values into a capacity guarantee.
