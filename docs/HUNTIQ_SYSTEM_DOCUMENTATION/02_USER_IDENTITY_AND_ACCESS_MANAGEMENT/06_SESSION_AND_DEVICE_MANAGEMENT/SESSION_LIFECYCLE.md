# Session Lifecycle

**Document ID:** 02/06/SESSION_LIFECYCLE  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Session Model

HUNTIQ uses a **stateless session model** for marketplace users. The session state lives entirely in the JWT access token and the refresh token stored in an httpOnly cookie. No server-side session record is maintained for marketplace users.

For admin users, a **hybrid model** is used: the JWT carries claims, but a server-side session record is also maintained for immediate revocation capability.

## Session Start

A session begins when:
1. User logs in successfully (`POST /api/auth/login`)
2. User completes OTP-based authentication

The server issues:
- **Access token:** JWT, 15-minute TTL, returned in response body
- **Refresh token:** Opaque random string, 7-day TTL, set as httpOnly cookie

The refresh token hash is stored in the `user_refresh_tokens` table (see `internal/repository/session_repo.go`) with: `user_id`, `token_hash`, `expires_at`, `created_at`, `ip_address`.

## Session State Diagram

```mermaid
stateDiagram-v2
    [*] --> Authenticated : login or OTP verify
    Authenticated --> Active : access token issued (15-min TTL)
    Active --> Active : refresh rotation (7-day refresh TTL)
    Active --> Revoked : logout / logout-all / password change / suspension
    Active --> Expired : refresh TTL elapsed without renewal
    Revoked --> [*]
    Expired --> [*]
    Expired --> Authenticated : full re-login
```

Text labels: **green**-track states are valid sessions; revocation and expiry terminate refresh capability immediately or at TTL respectively.

## Active Session

During an active session:
- The client sends the access token in `Authorization: Bearer` headers
- When the access token expires (after 15 minutes), the client uses the refresh token to obtain a new access token
- Each refresh rotates the refresh token (old one is invalidated, new one is issued)
- Sessions can persist for up to 7 days without re-authentication, as long as the user is active enough to trigger refresh cycles

## Session Expiry

| Condition | Behavior |
|---|---|
| Access token TTL elapsed (15 min) | Client must use refresh token to get a new access token |
| Refresh token TTL elapsed (7 days) | User must fully re-authenticate (login again) |
| Refresh token not used for 7 days | Same as above — TTL is absolute, not sliding |
| User explicitly logs out | Refresh token deleted; next access token use will be the last |

## Session Termination

A session ends when:
- The user logs out (refresh token deleted)
- The refresh token TTL expires without renewal
- An admin revokes the session (refresh token deleted by admin action)
- The user changes their password (all refresh tokens revoked)
- The account is suspended (all refresh tokens revoked)

## Session Persistence Across Devices

Because the refresh token is stored in a httpOnly cookie, sessions are device-specific. A login on a mobile browser does not carry over to a desktop browser.

There is no mechanism for a user to view active sessions across devices or selectively log out a specific device. This is a gap addressed by `DEVICE_MANAGEMENT.md`.

## Admin Session Lifecycle

Admin sessions have additional properties:
- Server-side session record in `admin_sessions` table
- Inactivity timeout: 30 minutes for normal consoles; 15 minutes for the executive portal or `platform_owner` role (`internal/service/admin_auth_service.go`)
- Hard absolute lifetime: 12 hours for normal consoles; 4 hours for executive/platform-owner sessions
- One concurrent session per admin account
- Explicit session record visible in the admin security portal
