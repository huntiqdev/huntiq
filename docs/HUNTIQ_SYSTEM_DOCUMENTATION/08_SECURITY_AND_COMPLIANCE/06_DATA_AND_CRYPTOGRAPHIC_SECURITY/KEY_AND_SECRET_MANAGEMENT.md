# DOC-08-06-04 | Key and Secret Management

**Document ID:** DOC-08-06-04 | **Pillar:** 08 | **Status:** PARTIALLY_IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/config/config.go`

---

## Required Secrets (Fatal if Missing)

| Secret | Env Var | Validation | Minimum |
|--------|---------|-----------|---------|
| JWT signing secret | `JWT_SECRET` | `len(secret) < 32` → fatal | 32 chars |
| OTP encryption key | `OTP_ENCRYPT_KEY` | Valid base64 → ≥32 bytes → fatal | 32 bytes |
| CORS origin | `ALLOW_ORIGIN` | Non-empty → fatal | Any URL |
| Frontend URL | `FRONTEND_URL` | Non-empty → fatal | Any URL |
| Backend base URL | `APP_BASE_URL` | Non-empty → fatal | Any URL |
| DB user | `DB_USER` | Required unless `DATABASE_URL` set | — |
| DB name | `DB_NAME` | Required unless `DATABASE_URL` set | — |

## Optional Secrets
| Secret | Env Var | Consequence if missing |
|--------|---------|----------------------|
| Gemini API key | `GEMINI_API_KEY` | AI disabled |
| Telebirr app key | `TELEBIRR_APP_KEY` | Optional configuration only; the current Telebirr adapter fails closed and does not support live payment |
| NIDP client secret | `NIDP_CLIENT_SECRET` | Fayda KYC unavailable |
| Redis password | `REDIS_PASSWORD` | Cache unauthenticated (if Redis used) |

## Current Storage Method
The application reads secrets from process environment; local development may load ignored dotenv files. No external secrets manager or automated secret-rotation workflow was verified in the repository.

## Production Requirements (NOT_IMPLEMENTED)
- Secrets vault (HashiCorp Vault or cloud KMS) — **P0 before production**
- Automated secret rotation for JWT_SECRET and OTP_ENCRYPT_KEY — P1
- Secret scanning in CI pipeline — P1
- Never log secret values — currently enforced (secrets never appear in log output)
