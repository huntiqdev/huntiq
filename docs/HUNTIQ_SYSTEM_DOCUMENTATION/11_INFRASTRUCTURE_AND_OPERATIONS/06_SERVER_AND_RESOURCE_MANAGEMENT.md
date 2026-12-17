# Server and Resource Management

**Source:** `backend/internal/ai/python_process.go`, `backend/internal/config/config.go`, `backend/internal/database/db.go`

## Process Supervision

| Supervised Unit | Supervisor | Restart Policy |
|-----------------|-----------|----------------|
| Go API process | Container runtime / process manager | Platform-dependent |
| Python AI engine | `PythonSupervisor` inside the Go process | None — a crashed engine stays down until the Go process restarts |
| Next.js server | Process manager / container runtime | Platform-dependent |
| Migrations | `migrate.go` during Go startup | Not applicable (one-shot) |

The supervisor's lifecycle controls: start with 10s port-discovery budget and 3s health probe; graceful `/shutdown` (2s), exit wait (3s), then kill.

## Resource Budgets

| Resource | Budget | Source |
|----------|--------|--------|
| DB connections per API instance | 5 min / 25 max | `DB_MIN_CONNS` / `DB_MAX_CONNS` |
| HTTP client timeout to AI engine | 25s per request | `python_process.go` |
| AI engine startup | 10s | `python_process.go` |
| Upload size | 20 MB per file | `MAX_UPLOAD_MB` |
| Upload rate | 20 files/hour/user | upload limiter |
| AI request rate | 30/min/IP | ai limiter |
| Conversation history | 4 turns | AI policy |
| AI listing context | 6 listing cards per request | `SearchListings(..., 6)` |

## Concurrency Model

- Fiber serves requests on its fasthttp event-loop/worker pool; handlers are synchronous.
- Context propagation: request `context.Context` flows into repositories and the AI HTTP client, so client cancellation cancels downstream work.
- Atomic SQL updates (e.g., `view_count = view_count + 1`, single-use OTP flags) handle hot-path concurrency without locks.
- The supervisor guards its mutable state (`baseURL`, token, stopped flag) with an RWMutex.

## Known Limitations

| Limitation | Consequence |
|-----------|-------------|
| No Python engine restart loop | AI endpoints fail until full process restart after an engine crash |
| Single API instance assumed for rate limit keys | Multi-instance deployments need shared state (Redis-backed limiter storage) to preserve limits |
| No explicit CPU/memory limits in code | Container-level limits must be enforced at deployment |
| No scheduled job scheduler beyond the worker package | Session cleanup and search-analytics aggregation jobs are not yet implemented in `internal/worker/` |
