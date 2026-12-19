# Authentication Security

**Document ID:** DOC-08-04-01  
**Pillar:** 08 — Security and Compliance  
**Domain:** Identity and Access Security  
**Implementation status:** PARTIALLY_IMPLEMENTED; source paths exist, but provider delivery, deployed configuration, and full security verification are not established.

## Marketplace Authentication

Marketplace accounts authenticate with phone/account-role flows and a numeric six-digit password PIN validated by `ValidateAccountPassword`. Password hashes use bcrypt. OTP flows exist for registration, login, password reset, phone change, and account security; actual production SMS delivery depends on provider configuration and is not verified here.

Access tokens have a 15-minute lifetime and refresh tokens default to seven days in `SessionService`. Refresh-token values are stored as hashes. A per-account active-session record is checked by authentication middleware on protected requests; replacing or revoking that authority invalidates the session binding. This is the current one-active-session behavior in source, not a production deployment verification.

## Administrator Authentication

Admin identities share the `users` table and use a separate admin login path. Email/password plus email OTP is used to bootstrap a first passkey. Once a usable passkey exists, password login is rejected and the WebAuthn login routes are the supported path. A server-side `admin_sessions` row is bound to the current account session authority. Admin authorization uses current database role, permission, and geographic-scope data.

Admin session lifetimes are assigned by `AdminAuthService`: standard consoles use a 30-minute idle timeout and 12-hour absolute lifetime; the executive/platform-owner path uses 15 minutes idle and 4 hours absolute. The email sender is injectable but not wired to a verified production provider in this repository review, so admin email OTP delivery is not confirmed.

## Token and Cookie Boundaries

Marketplace JWTs use HS256. The access token is distinct from the refresh token and CSRF token. The session service sets hardened auth cookies, with `Secure` disabled in development mode. Exact browser enforcement and deployment secret handling require environment and runtime verification.

For administrators, the JWT alone is insufficient: the request must also present a valid server-side admin session, match the session binding, and satisfy the passkey-session policy on the admin route group. See [administrative access](../../02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/03_AUTHORIZATION/ADMINISTRATIVE_ACCESS.md) for permissions and scope checks.

## Limitations and Verification Evidence

- Email/SMS provider delivery, credentials, and production callbacks are not verified.
- Live active-session rows, deployed timeout behavior, and browser cookie behavior were not inspected.
- WebAuthn code and server-side session enforcement exist; no claim of complete security or penetration-test verification is made.
- Global current role/permission behavior depends on the database and middleware configuration being available.

## Source Anchors

- Marketplace password and OTP flows: `backend/internal/service/auth_service.go`, `backend/pkg/validations/`
- Marketplace token/session lifecycle: `backend/internal/service/session_service.go`, `backend/internal/repository/session_repo.go`, `backend/internal/middleware/middleware.go`
- Admin email OTP bootstrap: `backend/internal/service/auth_service.go`, `backend/internal/handler/auth_handler.go`
- Admin passkey/session lifecycle: `backend/internal/service/admin_auth_service.go`, `backend/internal/handler/admin_auth_handler.go`
- Admin authorization middleware: `backend/internal/middleware/middleware.go`, `backend/cmd/api/routes.go`
