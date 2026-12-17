# Health Checks

**Source:** `backend/cmd/api/routes.go`, `backend/internal/ai/python_process.go`, `backend/internal/ai/service.go`

## Implemented Health Endpoints

| Endpoint | Auth | Checks | Purpose |
|----------|------|--------|---------|
| `GET /api/ai/health` | None, unlimited | Calls `AIService.Health()` → `PythonSupervisor.healthCheck()` → loopback `GET /health` with `X-Internal-Token`; expects HTTP 200 | Liveness of the Go process and the AI engine together |

## Startup Health Behavior

- The supervisor probes the AI engine once immediately after port discovery (3-second budget); failure logs `[HUNTIQ AI] Initial health check warning` but does not abort startup.
- Config validation failures are fatal at boot — the strongest "health" signal is simply that the process stays up.

## Admin Health Observability

| Endpoint | Gate | Purpose |
|----------|------|---------|
| `GET /api/admin/system/health` | `RequireAnyPermission("operations", "settings")` | Point-in-time system health report |
| `POST /api/admin/system/health/repair` | `RequirePlatformAdmin` | Executes the repair action for detected issues |

## Health Signal Limitations

| Gap | Effect |
|-----|--------|
| No `/api/health` general endpoint (DB/proxy reachability) | Load balancers can only probe the AI health path or a static route |
| Health checks do not test PostgreSQL connectivity explicitly | DB outage surfaces as request errors, not probe failure |
| No periodic internal probing of the AI engine | A crashed engine is discovered only when a chat request fails |
| Health results are not retained or trended | No historical availability record |

## Recommended Probes (Not Implemented)

1. General `GET /api/health` performing a `SELECT 1` against pgxpool plus AI engine check.
2. Reverse-proxy-level probes using that endpoint for readiness.
3. Periodic in-process AI ping (e.g., every 60s) logging failures to application logs.
