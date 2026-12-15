# HUNTIQ Infrastructure and Configuration
> All environment variables, integrations, and deployment specifics.  
> Source: `backend/internal/config/config.go` | Verified: 2026-12-10

---

## Required Environment Variables

These variables are **fatal** — the server refuses to start without them.

| Variable | Validation | Purpose |
|----------|-----------|---------|
| `JWT_SECRET` | Min 32 chars | JWT signing secret |
| `OTP_ENCRYPT_KEY` | Valid base64, min 32 chars | AES key for OTP encryption at rest |
| `ALLOW_ORIGIN` | Non-empty | CORS allowed origin |
| `FRONTEND_URL` | Non-empty | Public frontend URL (referral links) |
| `APP_BASE_URL` | Non-empty | Backend public base URL |
| `DB_USER` | Required unless `DATABASE_URL` set | PostgreSQL user |
| `DB_NAME` | Required unless `DATABASE_URL` set | PostgreSQL database name |

---

## Optional Environment Variables

| Variable | Default | Purpose |
|----------|---------|---------|
| `APP_ENV` | — | Set to `development` to enable dev endpoints and local CORS |
| `APP_PORT` | `8080` | Backend listen port |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_PASSWORD` | — | PostgreSQL password |
| `DB_SSLMODE` | `disable` | PostgreSQL SSL mode |
| `DB_MAX_CONNS` | `25` | Connection pool max |
| `DB_MIN_CONNS` | `5` | Connection pool min |
| `DATABASE_URL` | — | Full DSN (overrides individual DB_* vars) |
| `UPLOAD_DIR` | `./uploads` | Directory for uploaded files |
| `MAX_UPLOAD_MB` | `20` | Maximum file upload size in MB |
| `REDIS_ADDR` | — | Redis server address (e.g. `127.0.0.1:6379`) |
| `REDIS_PASSWORD` | — | Redis authentication password |
| `REDIS_DB` | `0` | Redis database index |
| `ENABLE_ETHIOPIA_GEOBLOCK` | `false` | Restrict to Ethiopian IPs |

### Telebirr Payment Integration
| Variable | Default | Purpose |
|----------|---------|---------|
| `TELEBIRR_APP_ID` | — | Telebirr application ID |
| `TELEBIRR_APP_KEY` | — | Telebirr application key |
| `TELEBIRR_SHORT_CODE` | — | Telebirr merchant short code |
| `TELEBIRR_API_ENDPOINT` | — | Telebirr API base URL |
| `TELEBIRR_NOTIFY_URL` | `{APP_BASE_URL}/api/payments/webhook/telebirr` | Webhook callback URL |
| `TELEBIRR_RETURN_URL` | `{FRONTEND_URL}/payment/callback` | User return URL after payment |

### Fayda/NIDP Identity Verification
| Variable | Default | Purpose |
|----------|---------|---------|
| `NIDP_ENABLED` | `false` | Enable Fayda KYC integration |
| `NIDP_ENDPOINT` | — | Fayda API base URL |
| `NIDP_CLIENT_ID` | — | OAuth client ID |
| `NIDP_CLIENT_SECRET` | — | OAuth client secret |
| `NIDP_WEBHOOK_SECRET` | — | Webhook signature verification |
| `NIDP_TIMEOUT_SEC` | `15` | Request timeout |

### AI Integration
| Variable | Default | Purpose |
|----------|---------|---------|
| `GEMINI_API_KEY` | — | Google AI Studio API key |
| `GEMINI_MODEL` | `gemini-3.5-flash` | Gemini model name |
| `AI_ENABLED` | — | *(Read from platform_settings, not config.go)* |

### Ultra Enterprise
| Variable | Default | Purpose |
|----------|---------|---------|
| `ULTRA_BASE_CNAME` | `domains.huntiq.et` | CNAME target for ultra custom domains |

---

## Current Development `.env` Values

```
APP_ENV=development
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=gedam
DB_NAME=hulubedej_db
DB_SSLMODE=disable
DB_MAX_CONNS=25
DB_MIN_CONNS=5
APP_PORT=8080
APP_BASE_URL=http://localhost:8080
ALLOW_ORIGIN=http://localhost:3000
FRONTEND_URL=http://localhost:3000
UPLOAD_DIR=./uploads
GEMINI_MODEL=gemini-3.5-flash
AI_ENABLED=true
SEED_ADMIN_EMAIL=admin@habeshamarket.com
SEED_ADMIN_PHONE=0911000000
```

> ⚠️ JWT_SECRET, OTP_ENCRYPT_KEY, and GEMINI_API_KEY are present in the `.env` file  
> but excluded from this documentation for security reasons.

---

## Background Workers

All workers start automatically on server boot and run as goroutines with graceful shutdown.

| Worker | File | Schedule | Function |
|--------|------|----------|---------|
| `expiry_job` | `worker/expiry_job.go` | Every 1 hour | Marks products with past `expires_at` as expired |
| `commission_confirm_job` | `worker/commission_confirm_job.go` | Every 1 hour | Confirms referral commissions after holding period |
| `cleanup_job` | `worker/cleanup_job.go` | 5 min startup delay, then periodic | Deletes unverified user accounts |
| `otp_cleanup_job` | `worker/otp_cleanup_job.go` | Periodic | Removes expired OTP codes |
| `job_logger` | `worker/job_logger.go` | On job events | Writes to `job_execution_log` table |

---

## Seed and Migration Commands

```bash
# Apply migrations and seed master data
cd backend && go run ./cmd/seed

# Bootstrap first platform owner admin
cd backend && go run ./cmd/admin-recovery \
  --action=bootstrap-owner \
  --email=owner@huntiq.et \
  --phone=+251911000001 \
  --name="Platform Owner"

# Check all admin accounts
cd backend && go run ./cmd/admin-recovery --action=status

# Generate emergency recovery token
cd backend && go run ./cmd/admin-recovery \
  --action=generate-recovery-token \
  --user-id=202
```

---

## Frontend Configuration

| File | Purpose |
|------|---------|
| `frontend/.env.local` | Dev environment variables |
| `frontend/next.config.js` | Rewrites `/api/*` → backend, image patterns |
| `frontend/tailwind.config.js` | Custom breakpoints, colors, fonts |

### Frontend Environment Variables
| Variable | Value | Purpose |
|----------|-------|---------|
| `NEXT_PUBLIC_API_URL` | `/api` | Frontend API base path |
| `BACKEND_URL` | `http://127.0.0.1:8080` | Server-side backend URL |

---

## Deployment Files

| File | Purpose |
|------|---------|
| `backend/Dockerfile` | Backend Docker build |
| `frontend/.dockerignore` | Docker ignore for frontend |
| `backend/.dockerignore` | Docker ignore for backend |
| `.github/workflows/webpack.yml` | GitHub Actions CI/CD |
| `backend/Makefile` | Build shortcuts |
| `backend/.air.toml` | Hot-reload for development |
