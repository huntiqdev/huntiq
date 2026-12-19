# Remote Session Revocation

**Document ID:** 02/06/REMOTE_SESSION_REVOCATION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; marketplace and administrator sessions have server-side revocation paths. End-to-end production delivery and operational behavior are not verified here.

## Marketplace Accounts

Marketplace authentication uses refresh-token records plus a per-account active-session authority (`user_auth_sessions`). Middleware checks the session authority on authenticated requests. Replacing the active session or revoking it therefore invalidates the session binding instead of relying only on the access JWT's expiry.

The code calls `RevokeAllUserSessions` on password changes and exposes `POST /api/auth/logout-all` for an authenticated user to revoke all of that user's sessions. Account deactivation is also checked by authentication middleware, and the seller deactivation service attempts to revoke the user's sessions. A specific admin route for arbitrary marketplace-session revocation was not found in the route scan.

## Administrator Accounts

Administrator requests require a valid server-side `admin_sessions` record bound to the account's active-session authority. `POST /api/admin/security/sessions/:id/revoke` revokes one administrative session; the handler records an admin log entry. Admin logout and role-change flows also revoke sessions through their respective services.

## Failure and Coverage Notes

- Revocation requires the session repository and database operations to succeed; callers may surface a failure if cleanup cannot complete.
- This document does not claim SMS notifications after revocation or a fixed residual-access window.
- Audit details vary by revocation path. The security endpoint writes an admin log, while a complete audit guarantee for every automated path is not established.
- Deployment state, active session rows, and production revocation behavior have not been queried.

## Source Anchors

- Active-session and admin-session checks: `backend/internal/middleware/middleware.go`
- Marketplace session replacement/revocation: `backend/internal/service/session_service.go`, `backend/internal/repository/session_repo.go`
- Password change and logout-all routes: `backend/cmd/api/routes.go`, `backend/internal/handler/auth_handler.go`
- Administrator session revocation: `backend/cmd/api/routes.go`, `backend/internal/handler/admin_sub_security_handler.go`
- Seller deactivation: `backend/internal/handler/admin_handler.go`, `backend/internal/service/admin_service.go`
