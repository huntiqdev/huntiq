# Network and Connectivity

**Source:** `backend/internal/config/config.go`, `backend/internal/ai/python_process.go`, `backend/cmd/api/routes.go`

## Listening Interfaces

| Service | Bind Address | Exposure |
|---------|-------------|----------|
| Go API | `APP_PORT` (8080) | Private — must sit behind reverse proxy |
| Next.js server | `127.0.0.1` (dev and start scripts pin the host) | Private — reverse proxy forwards public traffic |
| Python AI engine | `127.0.0.1:<ephemeral>` (`--port 0`) | Loopback only; token-gated |
| PostgreSQL | 5432 | Private network / platform-managed |
| Redis (optional) | 6379 | Private network |

## Inbound Public Path

```
Client ──HTTPS──► Reverse proxy / CDN ──► Next.js (3000) for pages
                                        └─► Go API (8080) for /api/*
```

The proxy owns TLS, HTTP→HTTPS redirect, and security headers. The Go app itself serves plain HTTP and never terminates TLS in code.

## Outbound Connectivity

| Destination | Trigger | Protocol/Auth |
|-------------|---------|---------------|
| PostgreSQL | every query | pgx binary protocol; DSN or `DATABASE_URL`; SSL per `DB_SSLMODE` |
| Redis (optional) | cache operations | RESP; optional password |
| Gemini API | AI chat/translate | HTTPS; `GEMINI_API_KEY` held by the Python engine process env |
| Telebirr | payment order creation | HTTPS; app ID/key credentials |
| NIDP/Fayda | identity verification when enabled | HTTPS; client ID/secret; 15s timeout |

## Network Access Control at the App Layer

- **Geo-block middleware** can reject non-Ethiopian source IPs when `ENABLE_ETHIOPIA_GEOBLOCK=true`; webhook/callback paths are exempt by design so external providers always reach the app.
- **Rate limiters** bound per-IP request rates on sensitive families (auth 10/min, OTP 10/min, AI 30/min, search 60/min) and per-user rates for uploads (20/hour) and referral acceptance (3/min).
- **CORS/CSRF origin validation** accepts only the exact `ALLOW_ORIGIN` (plus localhost/loopback under development).

## AI Engine Isolation

The Python subprocess binds loopback only and authenticates every request with a per-boot random token (`X-Internal-Token`). No other host process or network peer can reach it, and it holds no database credentials.

## DNS Touchpoints

- Public domain resolution to the proxy.
- ULTRA custom workspaces verify customer domains via CNAME records toward `ULTRA_BASE_CNAME` (default `domains.huntiq.et`).
