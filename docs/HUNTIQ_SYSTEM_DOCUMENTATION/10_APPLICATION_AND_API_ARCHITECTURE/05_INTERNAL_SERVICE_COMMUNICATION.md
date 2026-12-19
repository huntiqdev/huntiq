# Internal Service Communication

**Pillar:** 10 — Application and API Architecture  
**Status:** PARTIALLY_IMPLEMENTED — most backend collaboration is in-process; the optional AI subprocess and cache have separate runtime constraints.  
**Sources:** `backend/cmd/api/main.go`, `backend/cmd/api/routes.go`, `backend/internal/ai/python_process.go`, `backend/internal/cache/cache.go`

## Go Application

Handlers, services, repositories, middleware, and workers primarily communicate through Go calls inside the API process. PostgreSQL is accessed through pgx. There is no general gRPC, event-bus, or durable message-queue implementation in the reviewed backend source. Layer boundaries are common patterns, not a guarantee that every request uses every layer.

## Go to Python AI Process

When startup succeeds, Go launches `backend/ai/script.py` with a local ephemeral port, a per-process internal token, and a 10-second port-discovery budget. Go calls the process over loopback HTTP; the configured client timeout is 25 seconds. A health probe runs at startup and `/api/ai/health` can probe the engine. Python startup failure is logged, but does not prevent the Go API from starting; no automatic restart loop was found.

The Python child receives `os.Environ()` from the Go process, plus optional Gemini variables. It therefore inherits the parent process environment, which may contain database or other secrets; do not claim environment isolation. The checked-in final backend container does not include Python, the AI script, or its policy file, so AI availability in that image requires deployment-supplied runtime artifacts.

## Redis Cache

The cache abstraction uses Redis when a configured Redis address is reachable and falls back to an in-memory TTL cache when absent or unavailable. This cache is not the storage backend for Fiber rate limiting and does not make local cache state shared when fallback is active.

## Frontend and Persistence

The frontend uses the `/api` path through the repository's Next.js API rewrite and calls the Go service. PostgreSQL stores durable domain state, but a database table is not a general event bus: no durable queue/retry contract was found for downstream work. Verify actual deployment routing, environment isolation, and external provider connectivity separately.
