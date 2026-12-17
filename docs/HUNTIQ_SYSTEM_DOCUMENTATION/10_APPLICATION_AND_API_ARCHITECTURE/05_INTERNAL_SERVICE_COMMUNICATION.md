# Internal Service Communication

**Source:** `backend/internal/ai/python_process.go`, `backend/internal/cache/cache.go`, `backend/cmd/api/main.go`

## In-Process Communication (Primary)

All backend service-to-service communication is in-process Go method calls. Handlers hold service structs; services hold repositories and other services. There are no internal RPC, gRPC, or message-queue systems in the codebase.

```
Handler ──method call──► Service ──method call──► Repository ──pgx──► PostgreSQL
```

This in-process model means:
- No network latency or serialization between layers
- Shared `context.Context` cancellation propagates cleanly from HTTP request to SQL query
- Failure of one domain's service cannot crash another's in isolation (same process)

## Go ↔ Python AI Engine (Loopback HTTP)

The one inter-process channel is the AI supervisor:

| Aspect | Value |
|--------|-------|
| Transport | HTTP over `127.0.0.1:<ephemeral port>` |
| Discovery | Python prints `HUNTIQ_AI_PORT=<n>` on stdout; Go reads it |
| Auth | `X-Internal-Token` header with a per-boot random 48-hex-char token |
| Client timeout | 25 seconds per request |
| Endpoints | `GET /health`, `POST /classify`, `POST /chat`, `POST /translate`, `POST /shutdown` |
| Lifecycle | Started during Go startup (10s budget); graceful `/shutdown` then SIGKILL fallback on stop |

The Python engine is intentionally stateless between requests and holds no database credentials.

## Redis (Optional In-Process Adjunct)

When `REDIS_ADDR` is set, `internal/cache/cache.go` provides caching backed by go-redis v9. When the address is empty the application runs fully without Redis; the cache layer is bypassed rather than erroring.

## Database as Integration Bus

Cross-domain workflows (listing approval, membership upgrades, referral commissions) coordinate exclusively through the PostgreSQL database, using status columns (`pending`/`approved`/`completed`) as the workflow state machine. There is no event bus; downstream steps read committed rows.

## Frontend ↔ Backend

The Next.js frontend calls the Go API through the `/api` rewrite proxy with JSON payloads, JWT bearer auth, and CSRF headers. See `03_FRONTEND_NEXTJS/API_CLIENT_ARCHITECTURE.md`.
