# Security Technology Inventory

**Source:** `backend/go.mod`, `backend/internal/middleware/`, `backend/cmd/api/routes.go`

## Authentication Technologies

| Technology | Version | Purpose |
|-----------|---------|---------|
| `golang-jwt/jwt/v5` | v5.3.1 | JWT access tokens for user/seller/buyer sessions |
| `go-webauthn/webauthn` | v0.18.2 | WebAuthn/FIDO2 passkey authentication for admin portal |
| `golang.org/x/crypto` | v0.58.0 | bcrypt password hashing and OTP cryptographic primitives |
| OTP via SMS | Custom | Phone-based OTP for user registration and admin 2FA |

## Session Management

| Component | Implementation |
|-----------|---------------|
| Access tokens | JWT, signed with HS256 using `JWT_SECRET` |
| Refresh tokens | Long-lived tokens stored in `user_sessions` table (migration `034_user_session_tables.sql`) |
| Admin sessions | Stored in `admin_sessions` table (migration `009_admin_sessions.sql`) |
| OTP challenges | Normal SMS codes are HMAC-hash-backed in `otp_codes`; legacy OTP paths may use AES-GCM there; password recovery and National ID use separate session storage |
| Session revocation | `POST /api/admin/auth/session/revoke`; `POST /api/auth/logout-all` |

## Rate Limiting

| Limiter | Config | Applied To |
|---------|--------|-----------|
| Public | 10 req/min/IP | Contact form, public endpoints |
| Auth | 10 req/min/IP (120 in dev) | Login, register, password reset |
| OTP | 10 req/min/IP (50 in dev) | OTP send/verify endpoints |
| Search | 60 req/min/IP | Product search and browse |
| AI | 30 req/min/IP | AI chat and translate |
| Upload | 20 uploads/hour/user | Image upload |
| Referral | 3 req/min/user | Referral code acceptance |

All rate limiters use `gofiber/fiber/v2/middleware/limiter`.

## Cryptographic Libraries

| Library | Use |
|---------|-----|
| `crypto/rand` (stdlib) | Secure random token generation (passkey auth tokens, AI supervisor token) |
| `golang.org/x/crypto/bcrypt` | Password hashing for seller/buyer/admin accounts |
| AES-256-GCM | Legacy OTP code encryption (key from `OTP_ENCRYPT_KEY`); not the storage format for every OTP path |
| HMAC-SHA256 | Purpose-bound hashes for normal SMS OTPs and keyed identity hashing (`OTP_ENCRYPT_KEY`) |
| `encoding/base64` | OTP key encoding validation |

## Network Security

| Component | Implementation |
|-----------|---------------|
| TLS | Terminated at reverse proxy (Nginx/Cloudflare); Go app listens on plain HTTP |
| CSRF protection | Custom middleware: `huntiq_csrf` cookie + `X-CSRF-Token` header validation |
| Geo-blocking | `EnableEthiopiaGeoBlock` flag; restricts public IP access to Ethiopian IPs |
| CORS | Strict origin matching via `IsAllowedOrigin()` |

## Infrastructure Security

| Component | Technology |
|-----------|-----------|
| Secret management | Environment variables (`.env` file in development) |
| AI subprocess isolation | Loopback-only binding; random auth token per process |
| Database access | pgx v5 with parameterized queries; no raw SQL string interpolation |
| Redis | Optional; authenticated via `REDIS_PASSWORD` |
