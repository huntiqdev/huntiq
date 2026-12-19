# Login and Logout

**Document ID:** DOC-02-02-02  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; marketplace and administrator routes exist. External OTP delivery and production operation are unverified.

## Marketplace Login

`POST /api/auth/login` runs unified phone/email login. If the account is inactive or credentials are invalid, login is rejected. If OTP is required and the account is not verified, the handler returns an OTP-pending response. On success the handler creates a session and sets the access, refresh, and CSRF cookies.

`POST /api/auth/otp/login` verifies a login-purpose phone OTP for the requested buyer/seller role and creates the same session cookies. `POST /api/auth/otp/verify` only verifies the OTP and account phone; it does not itself issue a session.

## Administrator Login

`POST /api/admin/login` accepts email and password. The service permits email-OTP bootstrap only when the administrator has no usable passkey. After bootstrap, a usable passkey is required and the administrator uses the WebAuthn routes under `/api/admin/passkeys/login/*` or `/api/admin/auth/passkey/login/*`. Email delivery is not verified in this repository review.

## Session Refresh and Logout

- `POST /api/auth/refresh` rotates the refresh token and issues new access/CSRF values. Reuse detection returns an unauthorized response and clears cookies.
- `POST /api/auth/logout` revokes all sessions for an authenticated user; if no authenticated user is present but a refresh cookie is supplied, it revokes that token. It clears the auth cookies.
- `POST /api/auth/logout-all` requires authentication, revokes the account's sessions, and clears cookies.
- `POST /api/admin/logout` uses the administrator session path.

## Source Anchors

- Route registration: `backend/cmd/api/routes.go`
- Marketplace login, OTP, refresh, and logout handlers: `backend/internal/handler/auth_handler.go`
- Credential and OTP policy: `backend/internal/service/auth_service.go`
- Refresh/session operations and cookie attributes: `backend/internal/service/session_service.go`
- Admin passkey login and session setup: `backend/internal/handler/admin_auth_handler.go`, `backend/internal/service/admin_auth_service.go`
