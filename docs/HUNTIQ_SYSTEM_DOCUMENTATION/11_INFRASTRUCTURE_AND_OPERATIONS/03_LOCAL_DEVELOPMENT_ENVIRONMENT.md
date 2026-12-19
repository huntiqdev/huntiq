# Local Development Environment

**Source:** `backend/Makefile`, `backend/.air.toml`, `backend/cmd/seed/main.go`, `backend/cmd/admin-recovery/main.go`, `frontend/package.json`

## Prerequisites

| Requirement | Purpose |
|-------------|---------|
| Go 1.26 toolchain | Compile and run the backend |
| Python 3 interpreter in PATH (`python3`, fallback `python`) | AI engine subprocess |
| PostgreSQL instance | Database (credentials via `DB_*` or `DATABASE_URL`) |
| Node.js + npm | Frontend dev server and builds |
| Local `.env` (not committed) | Required secrets/URLs; startup fails fatally without them |

## Backend Development Loop

1. Prepare `backend/.env` with `JWT_SECRET` (≥32 chars), base64 `OTP_ENCRYPT_KEY` (≥32 chars), `ALLOW_ORIGIN`, `FRONTEND_URL`, `APP_BASE_URL`, and DB credentials.
2. Run migrations automatically on server start (`migrate.go`); or run `cmd/admin-recovery` / `cmd/seed` CLIs for one-off data operations.
3. `air` live-reload (configured by `.air.toml`) rebuilds and restarts the API on source change.
4. Makefile targets (in `backend/Makefile`) wrap build, run, and dev commands.

Startup validates: JWT secret length, OTP key base64 validity, required URLs, DB credentials. The Python supervisor discovers `backend/ai/script.py` and `policy.json` by walking up to six parent directories from the working directory — so the repo must be run from a descendant of the project root.

## Frontend Development Loop

```bash
npm run dev     # next dev -H 127.0.0.1  (loopback-only dev server)
npm run lint     # eslint src
npm run typecheck # tsc --noEmit
```

The dev server proxies `/api/*` requests to the Go backend via Next.js rewrites, so both processes must run concurrently for full functionality.

## Development-Only Behaviors

- The development OTP console is registered only when both `APP_ENV=development` and `DEV_OTP_CONSOLE_ENABLED=true` are set. It is under authenticated admin routes and also requires permission, allowlisted test accounts, and an isolated development database. The former public `/api/dev/otp*` routes are removed.
- Relaxed auth (120/min) and OTP (50/min) rate limits support automated local flows.
- CORS permits `http://localhost:*` and loopback IP origins in addition to `ALLOW_ORIGIN`.

## Operational CLIs

| CLI | Use |
|-----|-----|
| `backend/cmd/seed` | Seed category hierarchy, locations (loccatdata), platform settings, initial admin accounts |
| `backend/cmd/admin-recovery` | Recover admin accounts when web login is unusable |

## Data Fixtures

Seed source data lives in `backend/internal/database/loccatdata/`: `manifest.json`, `search_config.json`, category family files, location data (ET.json with 417 nodes), and import/export tooling outputs.
