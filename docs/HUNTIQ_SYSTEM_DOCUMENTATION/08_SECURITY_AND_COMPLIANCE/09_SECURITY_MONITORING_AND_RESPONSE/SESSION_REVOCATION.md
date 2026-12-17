# Session Revocation

**Source:** `backend/cmd/api/routes.go`, `backend/internal/database/migrations/034_user_session_tables.sql`, `backend/internal/database/migrations/011_admin_sessions.sql`

## Session Architecture

HUNTIQ uses JWT access tokens with server-side refresh token storage. This hybrid approach allows:
- Fast access token validation (no DB query for access token)
- Server-side session revocation (by invalidating the refresh token)

## User Session Revocation

### Single Session Logout

```
POST /api/auth/logout
```

Clears the current session's refresh token from the `user_sessions` table (migration `034_user_session_tables.sql`). Requires the current refresh token to be presented.

### All Sessions Logout

```
POST /api/auth/logout-all
Requires: RequireAuth
```

Invalidates **all** refresh tokens for the authenticated user. Used when:
- User suspects account compromise
- User changes password
- Security incident response

After calling this endpoint, all existing sessions (all devices) are invalidated. The next refresh attempt on any device will fail, requiring re-login.

## Admin Session Revocation

### Admin Self-Revoke

```
POST /api/admin/logout
```

Clears the current admin session.

### Admin Session Revoke (Targeted)

```
POST /api/admin/auth/session/revoke
Requires: RequireAuth + RequireRole("admin")
```

Allows admins to revoke specific sessions. Used for:
- Revoking a session on a lost/stolen device
- Security incident response
- Revoking another admin's session (if that admin's account is compromised)

## Passkey Revocation

```
DELETE /api/admin/passkeys/:id
DELETE /api/admin/auth/passkey/:id
Requires: RequireAuth + RequireRole("admin")
```

Revokes a registered passkey. The passkey is deleted from the `admin_passkeys` table. Future login attempts using that passkey will fail.

## Device Revocation

```
DELETE /api/admin/devices/:id
Requires: RequireAuth + RequireRole("admin")
```

Revokes a registered admin device. Device revocation is separate from session revocation — revoking a device prevents future sessions from that device but does not immediately invalidate existing sessions from that device.

## Access Token Lifetime

JWT access tokens have a fixed expiry (defined in the auth service). Once a user's sessions are revoked, any existing access tokens will continue to work until they expire. The access token lifetime determines the "grace period" before revocation takes full effect.

**Recommended access token lifetime:** 15 minutes or less. Longer lifetimes increase the window during which a stolen access token remains usable after session revocation.
