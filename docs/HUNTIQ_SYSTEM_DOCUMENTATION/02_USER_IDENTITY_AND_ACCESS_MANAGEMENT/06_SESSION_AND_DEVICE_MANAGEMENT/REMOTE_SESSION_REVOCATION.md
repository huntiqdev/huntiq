# Remote Session Revocation

**Document ID:** 02/06/REMOTE_SESSION_REVOCATION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Overview

Remote session revocation allows an admin or the system to invalidate a user's active sessions without requiring the user to log out. This is used in account suspension, security incident response, and password reset flows.

## Revocation Triggers

| Trigger | Actor | Scope |
|---|---|---|
| Account suspension | Admin (security sub-role) | All sessions for the user |
| Password change by user | Automated | All sessions except the current one |
| Security incident | Admin (security sub-role) | All sessions for the user |
| Admin-initiated session revoke | Admin (security sub-role) | All sessions for the user |
| Account deletion | User or admin | All sessions for the user |

## Revocation Mechanism

**Marketplace users:**

Since JWT access tokens are stateless, they cannot be directly revoked. Revocation is achieved by deleting all refresh tokens for the user from the `refresh_tokens` table.

After revocation:
- Existing access tokens remain valid until they expire (up to 15 minutes after revocation)
- The user cannot obtain new access tokens because all refresh tokens are deleted
- The user is effectively logged out within 15 minutes

This 15-minute residual access window is a known limitation of the stateless JWT model. For high-security scenarios (e.g., compromise of a financial account), this window is acceptable.

**Admin users:**

Admin session records are deleted from the `admin_sessions` table. The next admin API request will fail the middleware check immediately, with no residual access window.

## Admin-Initiated Revocation

**Endpoint:** `DELETE /api/admin/users/:user_id/sessions`  
**Required sub-role:** `sec:session:revoke`  
**Handler:** `backend/internal/handler/admin_sub_security_handler.go`

The admin provides a reason for the revocation, which is recorded in the audit log.

## User-Facing Revocation Feedback

After revocation, when the user attempts to use their refresh token:
- The refresh endpoint returns `401 Unauthorized` with reason `session_revoked`
- The frontend clears local token storage and redirects to the login page
- No specific reason is provided to the user at this point (to avoid information disclosure)

If the revocation was due to a security event, the user will receive an SMS notification explaining that their account requires re-authentication.

## Audit Trail

All session revocations are logged:
- For admin-initiated: admin_id, user_id, reason, timestamp
- For automated: system actor, user_id, trigger event, timestamp

The log is queryable through the admin security portal.
