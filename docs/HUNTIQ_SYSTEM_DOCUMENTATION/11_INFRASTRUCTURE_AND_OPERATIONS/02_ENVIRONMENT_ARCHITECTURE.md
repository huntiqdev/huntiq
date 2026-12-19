# Environment Architecture

**Source:** `backend/internal/config/config.go`, `backend/.env`, `backend/.gitignore`, `backend/cmd/api/routes.go`

## Environment Tiers

The codebase distinguishes exactly two application environment postures, selected by `APP_ENV`:

| Aspect | Development | Production |
|--------|-------------|-----------|
| Selector | `APP_ENV=development` | unset or any other value |
| Development OTP console | Registered only with `DEV_OTP_CONSOLE_ENABLED=true`, authenticated admin routes, permission, test-account allowlist, and isolated DB | Not registered |
| Auth rate limit | 120/min/IP | 10/min/IP |
| OTP rate limit | 50/min/IP | 10/min/IP |
| CSRF cookie `Secure` flag | off | on |
| CORS allowances | exact `ALLOW_ORIGIN` + `http://localhost:*` + loopback IPs | exact `ALLOW_ORIGIN` only |
| Startup warning | `[WARN] APP_ENV=development …` printed | none |

There is no dedicated staging tier defined in the repository; a staging deployment would be a production-posture instance with staging-valued environment variables.

## Secrets and Configuration Per Tier

- Secrets are environment-only: `JWT_SECRET`, `OTP_ENCRYPT_KEY`, `GEMINI_API_KEY`, Telebirr and NIDP credentials, DB credentials. None are stored in code; `backend/.env` is git-ignored.
- Public URLs (`ALLOW_ORIGIN`, `FRONTEND_URL`, `APP_BASE_URL`) differ per tier and are required at startup.
- `DATABASE_URL` supports platform-managed databases (Render/Nhost-style) while individual `DB_*` variables support self-hosted instances.

## Data Tier Per Environment

| Concern | Development | Production Expectation |
|---------|-------------|-----------------------|
| DB SSL | `DB_SSLMODE=disable` | `require` or `verify-full` |
| Migrations | Applied on boot | Applied on boot by the migration runner; applied-version state is database-specific and must be verified for the target deployment |
| Seed data | `cmd/seed` run on demand | Seed only bootstrap-critical rows (admins, settings) |
| Payment mode | Development payment simulator available only behind test isolation and feature flags | Provider integrations fail closed where required credentials or provider support are unavailable; do not infer live processing from a `demo` setting |

## Environment Promotion Path

1. Build artifacts (Go binary/image, Next.js build) from a clean checkout on the release commit.
2. Provision target environment variables for the tier (never copy `.env` between tiers).
3. Apply schema via migration runner (idempotent — recorded versions are skipped).
4. Verify `/api/ai/health` and representative public endpoints post-deploy.
