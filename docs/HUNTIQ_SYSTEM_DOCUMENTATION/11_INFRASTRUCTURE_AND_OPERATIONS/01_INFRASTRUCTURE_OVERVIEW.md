# Infrastructure Overview

**Source:** `backend/cmd/api/main.go`, `backend/internal/ai/python_process.go`, `backend/Dockerfile`, `backend/internal/config/config.go`

## Component Topology

```mermaid
flowchart TB
  NET["Internet"]
  subgraph HOSTAPP["Application host / container"]
    PX["Reverse proxy (TLS termination)"]
    FE["Next.js server<br/>loopback :3000"]
    API["Go API (Fiber)<br/>loopback :8080"]
    PY["Python AI engine<br/>loopback ephemeral port<br/>+ X-Internal-Token"]
    WRK["Worker jobs<br/>expiry / cleanup / OTP / commissions"]
  end
  PG[("PostgreSQL :5432 (private)")]
  RD[("Redis :6379 (optional, private)")]
  GEM["Google Gemini API (external HTTPS)"]
  TB["Telebirr adapter (external provider; integration pending, fails closed)"]
  NET --> PX
  PX --> FE
  PX --> API
  API --> PG
  API --> RD
  API --> PY
  PY --> GEM
  API -. "optional provider call; fails closed pending integration" .-> TB
  WRK --> PG
  API --> WRK
```

```
Internet
   │
   ▼
Reverse proxy / CDN (TLS termination, HTTP→HTTPS, security headers)
   │
   ├──────────────────── /api/* ──────────────►  Go API (Fiber, APP_PORT=8080)
   │                                              ├── pgxpool ──► PostgreSQL (5432)
   │                                              ├── go-redis ─► Redis (6379, optional)
   │                                              └── loopback HTTP ──► Python AI engine
   │                                                                      └── HTTPS ──► Gemini API
   └──────────────────── /* ─────────────────►  Next.js frontend (port 3000, 127.0.0.1)
                                                  └── rewrite proxy ──► Go API /api/*
```

## Process Inventory (Per Host or Container)

| Process | Count | Lifetime | Managed By |
|---------|-------|----------|-----------|
| Go API server | 1 | Service lifetime | Process manager / container runtime |
| Python AI engine (`backend/ai/script.py`) | 1 | Child of Go process | `PythonSupervisor` (start/stop/health) |
| Next.js server | 1 | Service lifetime | Process manager / container runtime |
| PostgreSQL server | 1 | External service | Platform or DBA |
| Redis server | 0–1 | Optional external service | Platform |

## Startup Sequence (Go API)

1. `godotenv` loads `.env` (development).
2. `config.Load()` validates secrets fatally (JWT ≥ 32 chars, base64 OTP key, required URLs, DB credentials).
3. pgxpool initializes (5–25 connections) and the migration runner applies repository migration files through 077; the target database's applied state must be checked separately.
4. Repositories, services, and handlers are constructed and injected.
5. The Python supervisor launches the AI engine, reads `HUNTIQ_AI_PORT=` from stdout within 10 seconds, then probes `/health` (3s budget).
6. Routes register from `backend/cmd/api/routes.go` and related methods; Fiber listens on the configured application port.

## Shutdown Sequence

- Python engine: graceful `POST /shutdown` (2s), wait (3s), then kill.
- Go server stops accepting connections; in-flight requests complete per Fiber shutdown semantics.
- Database pool closes after handlers drain.

## Infrastructure Ownership Boundaries

| Concern | Application Code | Deployment Config |
|---------|-----------------|-------------------|
| Auth, CSRF, rate limiting, AI governance, migrations | ✅ | — |
| TLS certificates, security headers, firewall rules, backups, monitoring agents | ❌ | ✅ |
| Secrets provisioning | Reads env only | Must supply env |
