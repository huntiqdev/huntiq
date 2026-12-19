# Authentication Architecture

**Document ID:** DOC-02-02-01  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; marketplace and admin session authorities exist in source. Provider delivery, deployed database state, and browser behavior are not verified.

## Marketplace Accounts

Marketplace login accepts phone or email through `POST /api/auth/login`; role-specific buyer routes also remain. Password authentication checks active account state and, when the cached `otp_required` setting is enabled, requires `otp_verified`. A successful login creates a 15-minute HS256 access JWT, refresh token, CSRF token, and account-wide active-session record.

The active-session record in `user_auth_sessions` is checked by middleware on protected requests. A new login replaces the previous account session and revokes linked refresh tokens. Refresh-token rotation and reuse handling are documented in [session lifecycle](../06_SESSION_AND_DEVICE_MANAGEMENT/SESSION_LIFECYCLE.md) and [refresh-token rotation](../06_SESSION_AND_DEVICE_MANAGEMENT/REFRESH_TOKEN_ROTATION.md).

## Administrator Accounts

Admin identities use the same `users` table but a separate admin route group. Email/password plus email OTP supports initial passkey bootstrap. Once a usable passkey exists, the credential flow rejects password login and requires WebAuthn authentication. Admin API requests validate a server-side `admin_sessions` record, account-session binding, current active status, and current database role; the protected route group also loads geographic scope and individual routes apply permissions.

Admin JWT expiration is 12 hours, but the server-side session has a shorter idle/absolute limit: normal consoles use 30-minute idle / 12-hour absolute; executive/platform-owner sessions use 15-minute idle / 4-hour absolute. Email OTP delivery and passkey browser ceremonies have not been verified in production.

## Security and Runtime Boundaries

- Marketplace tokens are not purely stateless: active-session authority and account activity are checked server-side.
- Admin authorization uses live database role and scope; stale JWT role claims do not define current permissions.
- OTP-required state is cached in process for up to 60 seconds; unreadable setting lookup defaults to requiring OTP.
- Session and authorization checks depend on the configured database-backed services. This repository review did not inspect the deployed database or provider delivery.

## Source Anchors

- Auth/session routes: `backend/cmd/api/routes.go`
- Login and OTP handlers: `backend/internal/handler/auth_handler.go`
- Marketplace OTP policy, login, and account lookup: `backend/internal/service/auth_service.go`
- Shared session authority: `backend/internal/service/session_service.go`, `backend/internal/repository/session_repo.go`, migration `068_global_active_sessions.sql`
- Admin passkey/session flow: `backend/internal/service/admin_auth_service.go`, `backend/internal/middleware/middleware.go`
