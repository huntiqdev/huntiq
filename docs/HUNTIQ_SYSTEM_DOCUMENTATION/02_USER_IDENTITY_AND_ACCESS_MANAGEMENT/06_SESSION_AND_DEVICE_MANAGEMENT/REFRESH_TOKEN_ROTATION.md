# Marketplace Refresh Token Rotation

**Document ID:** 02/06/REFRESH_TOKEN_ROTATION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Current behavior

`POST /api/auth/refresh` reads the `huntiq_refresh` cookie. The backend hashes the presented token with SHA-256, looks up its database row, checks that its account-wide active session is still authoritative, and rejects expired or inactive-account sessions. It then issues a new access token, refresh token, and CSRF token.

Refresh tokens are 32 random bytes encoded as hexadecimal. Only the SHA-256 hash is stored in `user_refresh_tokens`. Rotation is transactional: the prior row is marked revoked with reason `rotated`, and a child row is inserted in the same family. The revoked row remains available for replay detection.

## Lifetime and session replacement

The initial refresh token expires seven days after login. Rotation carries forward that original expiry; it does not extend the seven-day lifetime. Access JWTs last 15 minutes. A new marketplace login replaces the account's current active-session authority, so refresh tokens tied to the previous session stop working.

Logout revokes the refresh token presented with the request. `POST /api/auth/logout-all` revokes the user's sessions. Password changes also revoke marketplace and admin session credentials through the shared session repository.

## Reuse response

If a previously rotated token is presented while its session is still active, the service detects the revoked row, logs a security alert, revokes that token family, and removes the matching active-session authority. Protected requests using access tokens for that session then fail active-session validation. The refresh handler returns an unauthorized response identifying token reuse; the code does not send a user notification.

An unknown token hash is rejected as invalid. This is distinct from replay of a known, revoked token.

## Implementation references

- Route and cookie handling: `backend/cmd/api/routes.go`, `backend/internal/handler/auth_handler.go`
- Token creation and rotation: `backend/internal/service/session_service.go`
- Atomic persistence and active-session authority: `backend/internal/repository/session_repo.go`
- Refresh-token and active-session schema: migrations `034_user_session_tables.sql` and `068_global_active_sessions.sql`

The source confirms implementation behavior. Production cookie settings and live database state depend on runtime configuration and were not independently checked in this documentation pass.
