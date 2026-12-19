# Single Active Session Policy

**Document ID:** 02/06/SINGLE_SESSION_POLICY  
**Pillar:** 02 — User Identity and Access Management  
**Policy:** LAST SUCCESSFUL LOGIN WINS
**Implementation status:** Code updated; migration and automated verification pending

## Required behavior

Each account has at most one authenticated session across browsers, devices, membership tiers, administrator/staff accounts, and future mobile applications. Tabs in the same browser share the same cookie-backed session. A successful new authentication replaces the prior session. IP address, user-agent, and device metadata are not authorities for selecting the current session.

## Current implementation

- PostgreSQL `user_auth_sessions` is the authoritative per-account active-session pointer, with one row per user and a SHA-256 hash of a random 256-bit session identifier.
- Regular access JWTs carry the active session hash in `auth_session_id`; the 15-minute JWT signature is insufficient by itself. `RequireAuth` and `OptionalAuth` require a matching, unexpired PostgreSQL active-session row. Database errors fail closed.
- Refresh-token records bind to that session hash. Login replacement, refresh rotation, logout, password/security revocation, and account-wide revocation coordinate through the database authority.
- Administrator password/OTP and passkey logins also establish that same authority while preserving the existing `admin_sessions` validation and admin idle/absolute expiry limits.
- Session replacement locks the account row and changes the authority pointer while revoking previous regular refresh rows and admin session rows in one PostgreSQL transaction. If that transaction fails, the previous pointer remains authoritative.
- Existing pre-migration tokens without a session binding are rejected after deployment; affected clients must sign in again.
- Push/WebSocket forced logout is not implemented. Rejection by server-side session validation is mandatory and does not depend on notification delivery.

## Sequence

```mermaid
sequenceDiagram
    participant C as Browser or future client
    participant A as Authentication service
    participant P as PostgreSQL
    C->>A: Successful authentication
    A->>A: Generate 256-bit session ID and token pair
    A->>P: Prepare credential row
    A->>P: Lock user; replace active session; revoke old credentials (transaction)
    P-->>A: Commit or rollback
    A-->>C: Bound access token and secure refresh cookie
    C->>A: Protected request with access token
    A->>P: Validate user + session hash + expiry
    P-->>A: Active / rejected
    A-->>C: Continue or 401
```

## Refresh behavior

Access tokens last 15 minutes. Refresh tokens are 256-bit random values stored as SHA-256 hashes and rotated transactionally. A refresh request verifies that its session is still authoritative, and rotation locks/compares the PostgreSQL session row to prevent a login race from restoring an old session. The former 10-second reuse grace was removed because it accepted a consumed refresh credential and returned that revoked credential. A concurrent duplicate refresh can fail; clients must serialize refresh operations. Refresh-token reuse in the still-active session invalidates that session/family.

## Operational and compatibility notes

1. Apply migration `068_global_active_sessions.sql` before deploying application binaries that require it.
2. Existing regular and admin sessions are intentionally not migrated as trusted active sessions. Users must authenticate again after rollout.
3. Web clients use the same authority as future Android/iOS clients; mobile token storage and client-specific refresh coordination remain future client work.
4. Test coverage currently includes in-memory service tests for replacement, old-token rejection, simultaneous login and replacement failure. PostgreSQL integration tests, browser/device end-to-end tests, and performance measurements remain pending.
5. The migration and application code are not production-verified until deployed against PostgreSQL 16.4 and the integration suite passes.
