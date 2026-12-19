# Session and Token Security

**Document ID:** DOC-08-04-06  
**Pillar:** 08 — Security and Compliance  
**Implementation status:** Session code changed; migration, test execution, and production verification pending
**Evidence:** `backend/internal/service/session_service.go`, `backend/internal/repository/session_repo.go`, `backend/internal/middleware/middleware.go`, `backend/internal/database/migrations/068_global_active_sessions.sql`

## Global active-session authority

HUNTIQ enforces **LAST SUCCESSFUL LOGIN WINS** using PostgreSQL `user_auth_sessions`, with one active row per account. The application generates a random 256-bit session identifier, stores its SHA-256 hash in PostgreSQL, and binds that hash into the access JWT. The claim is not sufficient authorization: protected requests must validate the user, hash and expiry against PostgreSQL. Database errors fail closed. The same mechanism applies to regular and administrator/staff sessions, while admin requests additionally retain validation of `admin_sessions` and its tighter idle/absolute expiry limits.

## Credential settings

| Credential | Lifetime | Storage/validation |
|---|---:|---|
| Access JWT | 15 minutes | HttpOnly cookies in web flow; every protected request checks the server-side active session |
| Regular refresh token | 7 days absolute session lifetime | 256-bit random opaque value; SHA-256 hash in `user_refresh_tokens`, bound to active-session hash |
| Session identifier | At most regular refresh-session expiry | 256-bit random value; only SHA-256 hash stored; hash is signed into JWT as `auth_session_id` |
| CSRF token | 7 days for regular web session | JavaScript-readable double-submit cookie; current CSRF exemptions remain separately audited |
| Admin session | 12-hour normal / 4-hour executive absolute lifetime | Existing hashed server-side token row, plus shared active-session validation and 30/15-minute idle limits |

## Replacement transaction

Login credentials are prepared before the replacement transaction. PostgreSQL locks the account row, sets the single active-session hash, increments the generation, and revokes older regular refresh rows and admin rows in the same transaction. On transaction failure, the old active-session pointer remains unchanged; prepared new credentials do not match the authority. Concurrent logins serialize, and only the transaction that last commits is active.

```mermaid
sequenceDiagram
    participant Client
    participant API as Go/Fiber API
    participant DB as PostgreSQL
    Client->>API: Complete password, OTP, or passkey authentication
    API->>API: Generate 256-bit session and refresh credentials
    API->>DB: Prepare hashed credential record
    API->>DB: Lock account; replace active hash; revoke old sessions
    DB-->>API: Commit / rollback
    API-->>Client: Bound access token and HttpOnly refresh cookie
    Client->>API: Protected request
    API->>DB: Check active hash, account activity, and expiry
    DB-->>API: Active / rejected
    API-->>Client: Continue / 401
```

## Refresh rotation and replay

Rotation locks and verifies the active-session row while consuming the parent token and inserting its child transactionally. A refresh request from a replaced session is rejected before renewal. The former 10-second grace that minted an access token from a consumed token and returned that same revoked token has been removed. Reuse in the still-active session revokes the associated family and active session. Browser/client refresh operations should be serialized; duplicate simultaneous refresh calls may result in one rejected request.

## Revocation coverage

- Successful login replaces the prior regular or admin session.
- Regular logout revokes the account's active session when authenticated; a refresh-token-only logout revokes only the matching session hash.
- Logout-all, password change/reset, account deactivation/suspension paths, and security revocations remove the active authority and revoke regular/admin session rows.
- Admin passkey/password login shares this authority; passkey reauthentication verifies the challenge without creating a replacement login session.
- Session checks reject old access tokens, old refresh tokens, and offline clients reconnecting with credentials from a replaced session.

## Cookie and compatibility notes

Backend authentication cookies remain HttpOnly, Secure outside development, and SameSite=Lax. The CSRF cookie remains JavaScript-readable by design. Refresh success no longer includes access/refresh/CSRF credentials in JSON. Admin raw session tokens are not included in JWT claims or login JSON; the browser BFF receives the signed, session-bound JWT.

Migration `068_global_active_sessions.sql` is additive. Existing credentials that have no session binding are not trusted after deployment, requiring a one-time sign-in. Apply the migration before deploying code that queries its schema.

## Verification status and known gaps

Service-level tests were added for replacement, rejection of old access/refresh credentials, concurrent login and replacement transaction failure. Their execution was skipped in this session at the user's request. PostgreSQL 16.4 integration/race tests, browser/profile/device tests, web-to-mobile tests, WebSocket/push logout, and load/performance measurements remain outstanding. This document does not claim penetration testing or production assurance. CSRF exemptions, access-token disclosure during initial browser login, and other security controls remain tracked in the comprehensive security audit.
