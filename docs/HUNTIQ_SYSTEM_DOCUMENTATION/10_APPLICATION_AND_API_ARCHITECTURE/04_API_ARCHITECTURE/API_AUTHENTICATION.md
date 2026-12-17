# API Authentication

**Source:** `backend/cmd/api/routes.go`, `backend/internal/middleware/`, `backend/internal/config/config.go`

## Token Model

| Token | Format | Lifetime Control | Storage |
|-------|--------|------------------|---------|
| Access token | JWT signed HS256 with `JWT_SECRET` | Fixed expiry set in auth service | Client-side (browser) |
| Refresh token | Opaque server-tracked token | Revocable | `user_refresh_tokens` table |
| Admin session | Server-tracked session record | Revocable | `admin_sessions` table |
| AI internal token | 24-byte hex random (crypto/rand) | Go process lifetime | Go memory only |

## Auth Header

Authenticated requests send:

```
Authorization: Bearer <jwt>
```

The global `OptionalAuth` middleware decodes the token when present and stores `userID`, `role`, and permission context in Fiber locals. Route-level `RequireAuth` rejects requests whose locals lack an authenticated user (HTTP 401).

## Login Flows

| Flow | Endpoints |
|------|-----------|
| Unified | `POST /api/auth/login`, `POST /api/auth/register`, `POST /api/auth/refresh`, `POST /api/auth/logout`, `POST /api/auth/logout-all` |
| OTP-based | `POST /api/auth/otp/send`, `POST /api/auth/otp/verify`, `POST /api/auth/otp/login` |
| Legacy seller portal | `POST /api/seller/login` (+ register/check/forgot/reset) |
| Legacy buyer portal | `POST /api/buyer/login` (+ register/check/forgot/reset) |
| Admin password + OTP | `POST /api/admin/login`, `POST /api/admin/login/verify` (+ forgot/reset) |
| Admin passkeys (WebAuthn) | `POST /api/admin/passkeys/login/begin` → `/finish` (aliased under `/api/admin/auth/passkey/login/*`) |
| Passkey registration | `POST /api/admin/passkeys/register/begin` → `/finish`, gated by `RequireRole("admin")` |
| Admin reauth | `POST /api/admin/reauth/begin` → `/finish`, and `POST /api/admin/auth/reauth` |
| Password recovery | `POST /api/auth/forgot-password`, `POST /api/auth/verify-recovery-otp`, `POST /api/auth/reset-password` |

## OTP Security

OTP codes are AES-256-GCM encrypted at rest (`OTP_ENCRYPT_KEY`), expiry-bound, single-use, and phone-blocking applies after repeated failures (migration `045`). Dev-only endpoints (`/api/dev/otp*`) can inspect/unblock/decrypt OTPs and exist only when `APP_ENV=development`.

## Authorization Layers

| Gate | Used For |
|------|----------|
| `RequireRole("seller" / "buyer" / "admin")` | Portal route groups |
| `RequirePermission(p)` | Granular admin endpoints (analytics, finance, settings, etc.) |
| `RequireAnyPermission(ps...)` | Endpoints shared across permission holders (fee-revenue, finance views) |
| `RequireSellerTier("gold")` | Seller transaction/order endpoints |
| `RequirePlatformOwner` | User ban |
| `RequirePlatformAdmin` | System health repair |

## CSRF Interaction

State-changing requests must also carry the `X-CSRF-Token` header matching the `huntiq_csrf` cookie, except for the CSRF-exempt paths (webhooks, AI endpoints, identity callback). See `05_APPLICATION_AND_API_SECURITY/CORS_AND_SECURITY_HEADERS.md` in Pillar 08.
