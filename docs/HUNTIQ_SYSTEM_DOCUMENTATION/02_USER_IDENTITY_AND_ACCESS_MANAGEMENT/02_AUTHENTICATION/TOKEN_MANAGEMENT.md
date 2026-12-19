# Token and Session Credential Management

**Document ID:** DOC-02-02-05  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; token rotation and server-side session authority exist. Deployed behavior is not verified.

## Marketplace Credentials

| Credential | Source behavior |
|---|---|
| Access JWT | HS256; expires after 15 minutes. Set in HttpOnly `huntiq_session` and compatibility `hm_token` cookies; bearer tokens are also accepted. |
| Refresh token | Seven-day service lifetime; opaque value stored in the browser's HttpOnly `huntiq_refresh` cookie; repository stores a SHA-256 hash. |
| CSRF token | Client-readable `huntiq_csrf` cookie sent back in the anti-CSRF header; cookie lifetime follows the refresh lifetime. |
| Active-session authority | `user_auth_sessions` stores the per-account session hash, generation, and expiry. Middleware checks the binding on authenticated requests. |

`POST /api/auth/refresh` rotates the refresh credential and issues new access/CSRF values. Reuse handling and concurrent rotation behavior are implemented in `SessionService`; the refresh/session documents describe their current source boundary. A new login replaces the previous account session.

## Administrator Credentials

The administrator JWT expires after 12 hours, but each request also requires a valid server-side `admin_sessions` row bound to the shared account-session authority. Session idle and absolute expiry are enforced server-side: 30 minutes/12 hours for normal consoles, 15 minutes/4 hours for the executive/platform-owner path. Admin reauthentication tokens are single-use and expire after 10 minutes.

The `hm_admin_session` cookie is an opaque server-session credential; the API stores its hash. Cookie max-age settings do not override the server-side idle or absolute expiry checks.

## Storage and Limits

- Database records contain hashes for refresh, admin-session, and reauthentication tokens; they do not persist those raw secrets.
- Access JWTs are signed, not encrypted. They must not contain secrets.
- The account-session authority and admin session checks require database-backed services. Provider-independent source presence does not prove production availability.

## Source Anchors

- JWT claims and lifetimes: `backend/internal/security/jwt.go`
- Cookie attributes and lifetimes: `backend/internal/service/session_service.go`
- Marketplace rotation and session binding: `backend/internal/repository/session_repo.go`, `backend/internal/middleware/middleware.go`
- Admin session lifetimes and reauthentication: `backend/internal/service/admin_auth_service.go`
- Admin session hashing/validation: `backend/internal/repository/admin_passkey_repo.go`
