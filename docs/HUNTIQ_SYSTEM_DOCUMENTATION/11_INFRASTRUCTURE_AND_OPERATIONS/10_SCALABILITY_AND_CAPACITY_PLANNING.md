# Scalability and Capacity Planning

**Source:** `backend/internal/config/config.go`, `backend/cmd/api/routes.go`, database index migrations (040/047)

## Current Scaling Envelope (Single Instance)

| Dimension | Current Limit | Set By |
|-----------|---------------|-------|
| Concurrent DB connections | 25 per API instance | `DB_MAX_CONNS` (pgxpool) |
| Auth attempts per IP | 10/min (120 in dev) | auth limiter |
| OTP per IP | 10/min (50 in dev) | otp limiter |
| Search per IP | 60/min | search limiter |
| AI requests per IP | 30/min | ai limiter |
| Uploads per user | 20/hour | upload limiter |
| AI context | 6 listing cards, 4 history turns | service/policy constants |
| AI engine HTTP timeout | 25s per call | supervisor client |

## Vertical Scaling Levers (Available Today)

- Raise `DB_MAX_CONNS` toward PostgreSQL's `max_connections` budget while sizing pool memory.
- Increase compute/container resources for the Go process and Next.js server (no code change).
- Enable Redis (`REDIS_ADDR`) so limiter/cache state moves off process memory.
- Database query capacity is index-backed for hot paths (partial composite indexes on approved listings; trigram and full-text search indexes), so read throughput scales with DB resources before application changes are needed.

## Horizontal Scaling Constraints (Honest Register)

| Constraint | Why It Blocks Naive Multi-Instance Deployment |
|-----------|-----------------------------------------------|
| In-process rate limiter state | Fiber limiter keys live in memory; multiple instances multiply effective limits unless limiter storage is Redis-backed |
| Python AI subprocess per instance | Each API instance spawns its own engine; Gemini usage multiplies accordingly (acceptable but must be budgeted) |
| Filesystem uploads on local disk | `UPLOAD_DIR` on instance-local storage breaks image visibility across instances; object storage or shared volume required |
| Session/refresh state | Server-side tokens live in PostgreSQL, so multi-instance auth is already viable — this is the one stateless-by-design dimension |

## Growth Path (Ordered)

1. Redis-backed limiter/cache state → enables stateless multi-instance API.
2. Object storage for uploads (swap upload handler storage target) → enables instance elasticity.
3. Multiple API replicas behind the proxy; PostgreSQL managed with read replicas for catalog reads if read volume dominates.
4. Budget Gemini quota and keys per replica set as AI traffic scales.

No autoscaling configuration, orchestration manifests, or load-testing results exist in the repository; capacity numbers above are configuration-derived limits, not measured saturation points.
