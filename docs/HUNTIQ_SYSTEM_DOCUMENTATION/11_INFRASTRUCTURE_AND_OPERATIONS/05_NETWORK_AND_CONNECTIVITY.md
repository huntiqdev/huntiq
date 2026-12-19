# Network and Connectivity

**Pillar:** 11 — Infrastructure and Operations  
**Status:** PARTIALLY_IMPLEMENTED in source; deployed network paths are unverified.  
**Sources:** `backend/cmd/api/main.go`, `backend/internal/ai/python_process.go`, `backend/internal/cache/cache.go`, `backend/cmd/api/routes.go`

## Application listeners and dependencies

| Component | Source behavior |
|---|---|
| Go API | Fiber HTTP listener; TLS termination is not configured in Go |
| Python AI | Optional child process on loopback with per-process token; startup failure is logged and API continues |
| PostgreSQL | pgx pool uses configured DSN or `DATABASE_URL` |
| Cache | Uses Redis when configured/reachable; otherwise in-memory cache |
| Uploads | Local filesystem under `UPLOAD_DIR`; served at `/uploads` |
| Gemini | HTTPS requests from Python when key is configured and Python runtime is available |

The checked-in backend Docker image omits Python and AI files, so its AI routes are unavailable unless the deployment supplies those dependencies separately.

## Network controls

Trusted proxy checking is enabled in Fiber with loopback/private default CIDRs and optional `TRUSTED_PROXIES`. The Ethiopia geoblock is disabled by default and depends on edge-supplied country headers when enabled. CORS/CSRF behavior and route rate limits are application controls; they do not prove a particular public proxy/firewall topology.

Production TLS termination, port restrictions, database network isolation, and proxy header integrity were not verified. The earlier claim that Redis moves rate-limit state is incorrect: the checked-in cache is used by selected handlers, while route limiters are separately configured.
