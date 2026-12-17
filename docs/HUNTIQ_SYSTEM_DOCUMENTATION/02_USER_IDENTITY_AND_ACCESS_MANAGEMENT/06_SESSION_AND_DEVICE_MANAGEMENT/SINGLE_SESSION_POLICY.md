# Single Session Policy

**Document ID:** 02/06/SINGLE_SESSION_POLICY  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED (for admin); NOT_IMPLEMENTED (single-device enforcement for marketplace users)

## Marketplace User Session Policy

**Current behavior:** HUNTIQ allows concurrent sessions across multiple devices for marketplace users. A user can be logged in on a phone browser and a desktop browser simultaneously. Each device holds its own refresh token.

This is a deliberate design choice for user convenience. Ethiopian users are accustomed to accessing services from multiple devices (personal phone, shared computer at an internet café).

**Session count limit:** Not currently enforced. Future option: limit to N concurrent refresh tokens per user.

## Admin Single Session Policy

**Admin sessions** enforce a single concurrent session per admin account.

When an admin logs in while another session is already active:
1. The existing session is detected.
2. The backend invalidates the old session record.
3. A new session is created for the new login.
4. The admin is notified (optional: a warning that another session was terminated).

This prevents shared admin credentials from being used by multiple people simultaneously.

## When Sessions Conflict with Business Rules

The stateless nature of marketplace JWTs means that session conflicts cannot be detected in real time (the server does not know how many devices hold valid access tokens). The 15-minute TTL limits the practical duration of "ghost" sessions after logout on another device.

If a tighter single-session policy is needed for marketplace users in the future (e.g., for financial security accounts), the approach would be:
1. Store a `session_version` integer in the user record
2. Embed `session_version` in JWT claims at issuance
3. Increment `session_version` on new login (invalidating all previous JWTs)
4. Middleware checks JWT `session_version` against the current DB value
5. Mismatch = access denied

This approach adds a DB lookup to every request, trading some performance for stronger session control.

## Admin Concurrent Session Alert

**Status:** NOT_IMPLEMENTED — The system logs admin re-logins but does not currently send a notification to the admin's secondary contact (email/phone) when a new session starts from an unexpected device or IP. This is a recommended security enhancement.
