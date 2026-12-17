# Security Governance and Policies

**Source:** `backend/internal/config/config.go`, `backend/cmd/api/routes.go`, `backend/ai/policy.json`

## Security Governance Model

HUNTIQ's security is governed through code — there is no separate governance document or security team charter in the repository. Security policies are encoded as:

1. **Config enforcement** — `config.go` fatally exits if required secrets are absent or too short
2. **Middleware** — CSRF, rate limiting, auth, and geo-blocking applied at the route level
3. **Policy JSON** — AI security rules in `policy.json`
4. **Database constraints** — Foreign keys, NOT NULL, CHECK constraints in migrations

## Mandatory Security Configuration

`config.go` enforces these at startup (fatal if violated):

| Check | Requirement |
|-------|------------|
| `JWT_SECRET` | Required; minimum 32 characters |
| `OTP_ENCRYPT_KEY` | Required; minimum 32 characters; must be valid base64 |
| `ALLOW_ORIGIN` | Required; used for CORS and CSRF origin validation |
| `FRONTEND_URL` | Required; used for payment callbacks and referral links |
| `APP_BASE_URL` | Required; used for webhook URLs |
| `DB_USER` or `DATABASE_URL` | One of these required |
| `DB_NAME` or `DATABASE_URL` | One of these required |

## Security-Relevant Environment Variables

| Variable | Purpose | Default |
|---------|---------|---------|
| `JWT_SECRET` | JWT signing key | None (required) |
| `OTP_ENCRYPT_KEY` | AES encryption for stored OTP codes | None (required) |
| `APP_ENV` | `development` enables dev endpoints | — |
| `ENABLE_ETHIOPIA_GEOBLOCK` | Restrict to Ethiopian IPs | `false` |
| `DB_SSLMODE` | PostgreSQL SSL mode | `disable` |
| `GEMINI_API_KEY` | AI engine key | — |

## CORS Policy

CORS is enforced using the `ALLOW_ORIGIN` environment variable. The `IsAllowedOrigin()` method:
- Production: exact match against `ALLOW_ORIGIN`
- Development (`APP_ENV=development`): additionally allows `http://localhost:*` and loopback IPs
- Never allows arbitrary private-LAN origins

## Development Mode Warning

```go
if devMode {
    log.Println("[WARN] APP_ENV=development — /api/dev/* endpoints are enabled. Do NOT use in production.")
}
```

Development mode enables `GET /api/dev/otp`, `GET /api/dev/otp/unblock`, `GET /api/dev/otp/decrypt` — all dangerous endpoints that must never be exposed in production.

## Security Principles Applied

| Principle | Implementation |
|-----------|---------------|
| Least privilege | Admin routes require `RequirePermission()` per route |
| Defense in depth | Rate limiting + CSRF + auth + permission checks layered |
| Fail secure | Missing required env vars cause fatal startup failure |
| Secrets in environment | No hardcoded credentials in source code |
| Audit logging | `032_audit_log_tables.sql` migration; admin logs table |
