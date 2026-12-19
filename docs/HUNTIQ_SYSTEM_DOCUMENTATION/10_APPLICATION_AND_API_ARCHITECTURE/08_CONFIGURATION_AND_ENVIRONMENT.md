# Configuration and Environment

**Source:** `backend/internal/config/config.go`, `backend/.env`, `backend/internal/cache/cache.go`

## Configuration Loading

`config.Load()` reads environment variables (`.env` via godotenv in development) and constructs the single `Config` struct injected into every layer. There is exactly one configuration authority — no per-layer config files, no YAML settings, and no runtime config API beyond admin-managed `platform_settings` rows.

## Complete Environment Variable Register

### Required (fatal at startup when missing/invalid)

| Variable | Validation | Consumed By |
|----------|-----------|-------------|
| `JWT_SECRET` | non-empty; ≥ 32 chars | JWT signing |
| `OTP_ENCRYPT_KEY` | non-empty; ≥ 32 chars; valid base64 | AES-256 OTP encryption |
| `ALLOW_ORIGIN` | non-empty | CORS/CSRF origin checks |
| `FRONTEND_URL` | non-empty | Payment return URLs, referral links |
| `APP_BASE_URL` | non-empty | Webhook/notify URL construction |
| `DB_USER` + `DB_NAME`, or `DATABASE_URL` | at least one path present | PostgreSQL connection |

### Database

| Variable | Default |
|----------|---------|
| `DB_HOST` | `localhost` |
| `DB_PORT` | `5432` |
| `DB_PASSWORD` | empty |
| `DB_SSLMODE` | `disable` (set `require`/`verify-full` in production) |
| `DB_MAX_CONNS` | 25 |
| `DB_MIN_CONNS` | 5 |
| `DATABASE_URL` | overrides individual DB_* values when set |

### Application

| Variable | Default |
|----------|---------|
| `APP_PORT` | 8080 |
| `APP_ENV` | unset (production posture); `development` enables development behavior and relaxed auth/OTP limits; the OTP console also requires `DEV_OTP_CONSOLE_ENABLED=true` |
| `DEV_OTP_CONSOLE_ENABLED` | false; route registration requires `APP_ENV=development`, and service use additionally requires allowlisted test accounts and an isolated database |
| `ENABLE_ETHIOPIA_GEOBLOCK` | false |

### Storage

| Variable | Default |
|----------|---------|
| `UPLOAD_DIR` | `./uploads` |
| `MAX_UPLOAD_MB` | 20 (parsed by config but not passed to the upload handler; route uses a hard-coded 20 MB limit) |

### Redis (optional)

| Variable | Default |
|----------|---------|
| `REDIS_ADDR` | empty (cache disabled) |
| `REDIS_PASSWORD` | empty |
| `REDIS_DB` | 0 |

### Telebirr Payments

| Variable | Default |
|----------|---------|
| `TELEBIRR_APP_ID` / `TELEBIRR_APP_KEY` / `TELEBIRR_SHORT_CODE` / `TELEBIRR_API_ENDPOINT` | empty — payments fail closed when unset |
| `TELEBIRR_NOTIFY_URL` | `APP_BASE_URL + /api/payments/webhook/telebirr` |
| `TELEBIRR_RETURN_URL` | `FRONTEND_URL + /payment/callback` |

Payment operating-mode keys are stored in `platform_settings`, not environment variables. A simulator is available only in isolated development when `PAYMENT_SIMULATOR_ENABLED=true`; the demo mode setting does not establish a live provider integration or successful payment processing.

### National ID (NIDP/Fayda)

| Variable | Default |
|----------|---------|
| `NIDP_ENABLED` | false (`nidp_provider_mode=unavailable`) |
| `NIDP_ENDPOINT` / `NIDP_CLIENT_ID` / `NIDP_CLIENT_SECRET` / `NIDP_WEBHOOK_SECRET` | empty |
| `NIDP_TIMEOUT_SEC` | 15 |

### ULTRA and AI

| Variable | Default |
|----------|---------|
| `ULTRA_BASE_CNAME` | `domains.huntiq.et` |
| `GEMINI_API_KEY` | empty |
| `GEMINI_MODEL` | `gemini-3.5-flash` |

## Test Configuration

`config.NewTestConfig()` provides isolated defaults (ephemeral JWT secret placeholder, base64 zero-key OTP value, loopback URLs, `DevMode: true`, DB name fallback `hulubedej_db`, reduced pool 5/1) for test binaries without production secrets.

## Fail-Secure Behavior Summary

- Missing/weak secrets: process refuses to start (`log.Fatal`).
- Payment credentials absent: Telebirr flows fail closed rather than simulating success.
- `DB_SSLMODE=disable` is the shipped default: production deployments must raise it.
- `APP_ENV=development` prints a startup warning and changes development behavior. It does not by itself register the development OTP console; that also requires `DEV_OTP_CONSOLE_ENABLED=true` and runtime isolation checks.
