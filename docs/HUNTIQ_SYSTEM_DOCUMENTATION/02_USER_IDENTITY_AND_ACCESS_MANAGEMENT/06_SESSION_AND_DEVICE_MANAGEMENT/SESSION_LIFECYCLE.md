# Session Lifecycle

**Document ID:** 02/06/SESSION_LIFECYCLE  
**Pillar:** 02 — User Identity and Access Management  
**Implementation status:** Code updated; PostgreSQL migration/integration verification pending

## Shared session authority

Regular and administrator/staff authentication share PostgreSQL `user_auth_sessions`, keyed by `user_id`. The row contains one active session hash, generation, creation/update timestamps, and absolute expiry. A 32-byte cryptographically random session ID is SHA-256 hashed for storage and bound into the signed JWT as `auth_session_id`. The JWT is rejected unless the corresponding account/session hash is active and unexpired in PostgreSQL. Account activity is checked in the same authority query.

Regular refresh credentials are opaque 32-byte random values; only their SHA-256 hashes are stored. Each refresh row binds to the active session hash and family. Admins retain the existing `admin_sessions` row, including idle and absolute expiration, and are additionally bound to the shared authority. Admin raw session secrets are no longer included in JWT claims or login JSON responses.

## Login and replacement

A successful password, OTP, admin password/OTP, or passkey login creates a fresh session identifier. PostgreSQL serializes replacement on the user row. The transaction updates the active session pointer and revokes older regular refresh-token rows and admin session rows. Login credential creation/replacement fails closed; old regular JWTs and refresh tokens without a valid matching session are rejected.

```mermaid
stateDiagram-v2
    [*] --> Prepared: authentication succeeded
    Prepared --> Active: PostgreSQL replacement transaction commits
    Prepared --> Failed: credential or database operation fails
    Active --> Replaced: later successful login commits
    Active --> Revoked: logout, security change, disable, replay response
    Active --> Expired: session absolute expiry
    Replaced --> [*]: old access and refresh rejected
    Revoked --> [*]
    Expired --> [*]
```

## Lifetimes and refresh

| Credential/control | Current setting/behavior |
|---|---|
| Access JWT | 15 minutes; session hash validated on every protected request |
| Regular refresh token | 7 days; opaque 256-bit value; SHA-256 hash stored; bound to session hash |
| Regular session absolute expiry | 7 days from login; rotation cannot extend active session past that expiry |
| Admin session | Existing idle timeout: 30 minutes normally / 15 minutes executive; absolute lifetime: 12 / 4 hours |
| Refresh replay | Consumed token is rejected; replay revokes the matching active session/family |
| Database/session validation failure | Fail closed; do not authorize from JWT signature alone |

Refresh rotation is transactional. The refresh operation locks and verifies the active-session row while consuming the parent and inserting its child, so a concurrent login replacement cannot be undone by an old refresh. The former 10-second grace that returned a consumed parent token has been removed. Clients should serialize refresh calls; a duplicate concurrent refresh may fail rather than receive a reused credential.

## Termination and immediate rejection

Logout, logout-all, password change/reset, account security revocation, and account disable paths use the shared revocation authority. New login invalidates all prior platform sessions. A validly signed JWT with a replaced/revoked session hash is rejected. Offline clients cannot renew an obsolete refresh credential after reconnecting. No WebSocket/push logout channel is currently implemented; server-side rejection is independent of it.

## Rollout and validation status

Apply `068_global_active_sessions.sql` before the updated application. Existing credentials without a session binding are deliberately not trusted; deployment requires users to sign in again. Service-level in-memory tests have been added for login replacement, old access/refresh rejection, concurrent logins, and failed replacement rollback. They have not yet been executed in this session. PostgreSQL integration, web browser, cross-device, mobile-client, and load/performance verification remain outstanding.
