# Deployment and Operations Guide
> Source-verified. 2026-12-10.

---

## First-Time Setup

```bash
# 1. Clone repo
git clone https://github.com/huntiqdev/huntiq.git
cd huntiq

# 2. Set backend env vars
cp backend/.env.example backend/.env
# Edit: JWT_SECRET, OTP_ENCRYPT_KEY, GEMINI_API_KEY (min required)

# 3. Start PostgreSQL (port 5432)

# 4. Run migrations + seed master data
cd backend && go run ./cmd/seed

# 5. Bootstrap first admin
go run ./cmd/admin-recovery \
  --action=bootstrap-owner \
  --email=owner@huntiq.et \
  --phone=+251911000001 \
  --name="Platform Owner"
# SAVE THE PRINTED PASSWORD

# 6. Start services
cd .. && ./run.sh
```

---

## run.sh

The `run.sh` script:
1. Kills existing processes on ports 8080 and 3000
2. Verifies PostgreSQL connectivity
3. Builds Go backend binary
4. Runs migrations and verifies seed data
5. Starts backend in background (port 8080)
6. Starts Next.js frontend (port 3000)
7. Streams logs

---

## Migration System

**Runner:** `internal/database/migrate.go` → `RunMigrations()`

- Migrations run automatically on server startup
- Filename-based versioning: `001_name.sql` to `065_name.sql`
- Applied in numeric order
- `schema_migrations` table tracks applied versions
- Validator checks: gaps, duplicates, format, non-transactional statements
- 3 retries per migration with 500ms/1000ms/1500ms backoff
- Non-transactional statements (`ALTER TYPE ADD VALUE`, `CREATE INDEX CONCURRENTLY`) run outside transaction

**Current:** 65 migrations (001–065), all consecutive with no gaps.

---

## Seed System

**Runner:** `internal/database/seed.go` → `VerifyOrSeed()`

Runs on startup. If categories or locations are missing:
1. Load `ET.json` → `flattenLocationTree()` → import 417 locations
2. Load 7 classification system dirs → `flattenCategoryDoc()` → import 20,528 categories

Expects: `expectedMasterCategoryCount = 20528`, `expectedMasterLocationCount = 400`

**Manual seed:** `go run ./cmd/seed`

---

## Admin Bootstrap CLI

```bash
# Check all admins
go run ./cmd/admin-recovery --action=status

# Create first admin (if DB is empty)
go run ./cmd/admin-recovery \
  --action=bootstrap-owner \
  --email=EMAIL \
  --phone=PHONE \
  --name="NAME"

# Generate emergency recovery token (locked out)
go run ./cmd/admin-recovery \
  --action=generate-recovery-token \
  --user-id=ID
# → Use at: http://localhost:3000/executive-console/login?recovery=TOKEN
# Token expires in 15 minutes
```

---

## Environment: Required vs Optional

**Fatal on missing (server won't start):**
`JWT_SECRET`, `OTP_ENCRYPT_KEY`, `ALLOW_ORIGIN`, `FRONTEND_URL`, `APP_BASE_URL`, `DB_USER`, `DB_NAME`

**Optional (features degrade gracefully):**
`GEMINI_API_KEY` (AI disabled), `TELEBIRR_*` (payment in demo mode), `NIDP_*` (identity verification unavailable), `REDIS_ADDR` (no caching), `ENABLE_ETHIOPIA_GEOBLOCK` (default false)

---

## Docker Support

Backend: `backend/Dockerfile`  
Frontend: `frontend/.dockerignore`  
Backend: `backend/.dockerignore`  
`.air.toml` for hot-reload in development.

---

## CI/CD

`.github/workflows/webpack.yml` — GitHub Actions webpack build workflow.

---

## Common Operational Tasks

| Task | Command |
|------|---------|
| Re-run migrations | `go run ./cmd/seed` |
| Check admin accounts | `go run ./cmd/admin-recovery --action=status` |
| Reset a blocked phone | `GET /api/dev/otp/unblock?phone=...` (dev mode) |
| View OTP for phone | `GET /api/dev/otp?phone=...` (dev mode) |
| Seed test data | `SEED_DEMO_PRODUCTS=true go run ./cmd/seed` |
| Check DB tables | `psql $DATABASE_URL -c "\dt"` |
| Check migration status | `psql $DATABASE_URL -c "SELECT version FROM schema_migrations ORDER BY version"` |
