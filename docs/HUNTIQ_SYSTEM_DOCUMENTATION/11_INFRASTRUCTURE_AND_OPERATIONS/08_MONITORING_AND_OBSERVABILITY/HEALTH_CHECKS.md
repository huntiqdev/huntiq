# Health Checks

**Pillar:** 11 — Infrastructure and Operations  
**Status:** PARTIALLY_IMPLEMENTED — HTTP health handlers exist; dependency/readiness coverage is limited and deployment probe configuration is unverified.  
**Sources:** `backend/cmd/api/main.go`, `backend/cmd/api/routes.go`, `backend/internal/ai/`, `backend/internal/handler/admin_handler.go`

## Public Health Routes

| Route | Behavior | Limit |
|---|---|---|
| `GET /health` | Returns `{"status":"ok"}` | Static response; does not query dependencies. |
| `GET /api/health` | Returns `{"status":"ok"}` | Static response; does not query PostgreSQL or workers. |
| `GET /api/ai/health` | Calls the AI service health check, which probes the local Python HTTP service | Reports the AI dependency only; Python startup can fail while the Go API continues. |

Admin-only system and operations endpoints report application-managed health/job information under route-specific authorization. They are operational views, not unauthenticated load-balancer probes.

## Startup and Runtime Limits

Database/config initialization failures can stop startup. Failure to start the Python supervisor is logged as a warning and does not stop the API. The supervisor performs an initial health check; a failed initial probe is logged. No periodic probe/restart loop was found. A later AI failure is surfaced through the AI request/health paths.

The checked-in `/health` handlers do not distinguish liveness from readiness or verify database reachability. Whether an external orchestrator probes them is deployment-specific and unverified.

## Verification Needed

Confirm the production probe path and expected failure behavior. If readiness must include PostgreSQL, AI, or workers, implement and test those checks explicitly; do not infer dependency health from the static response.
