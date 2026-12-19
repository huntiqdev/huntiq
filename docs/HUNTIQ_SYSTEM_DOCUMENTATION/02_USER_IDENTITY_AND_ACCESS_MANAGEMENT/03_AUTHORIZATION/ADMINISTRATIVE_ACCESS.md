# Administrative Access

**Document ID:** 02/03/ADMINISTRATIVE_ACCESS  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; backend role, permission, geographic-scope, and session checks are present. Production deployment configuration and live administrator assignments are not verified here.

## Identity and Authentication

Administrators use rows in the shared `users` table with `role = 'admin'`, an `admin_role`, and permission records in `admin_permissions`. Marketplace registration does not create administrator access. Administrator provisioning is restricted to named privileged roles in the admin API and service layer.

The source registers email/password plus email-OTP login routes and WebAuthn passkey routes. Administrator sessions are stored server-side. After a passkey has been enrolled, the session middleware requires passkey authentication for the protected admin route group; bootstrap sessions are limited to passkey setup routes. The login and recovery code paths should be reviewed alongside [authentication security](../../08_SECURITY_AND_COMPLIANCE/04_IDENTITY_AND_ACCESS_SECURITY/AUTHENTICATION_SECURITY.md) before relying on a production policy.

## Authorization Layers

The `/api/admin` route group applies authentication, the `admin` account role, an active passkey-bound admin session, geographic-scope loading, and a geographic authorization guard. Individual routes add named permission checks such as `products`, `categories`, `locations`, `trust_safety`, or `admin.approvals.decide`. Some operations also enforce a specific `admin_role` in middleware or the handler.

Role defaults are defined in `backend/internal/models/user.go`. Explicit `admin_permissions` rows override role defaults, including explicit revocations. Portal checks exist in backend middleware for some routes and are also represented in the frontend. A portal label does not by itself prove that every route is restricted to that portal.

Geographic scope is loaded from current database state. The middleware rejects administrators without an active scope grant. Regional scope is only authorized for routes listed as safely scoped; other admin routes are blocked by the geographic authorization guard until their handlers apply appropriate data filters.

## Session and Audit Boundaries

Admin requests validate the server-side `admin_sessions` record and bind it to the shared active-session authority. Role and account-active state are read from the live user record during authentication middleware, so a stale role claim alone does not grant access. The admin session revocation route is `POST /api/admin/security/sessions/:id/revoke`; it revokes an administrative session and writes an admin log entry.

Some provisioning, permission, approval, security, and financial actions write audit records. This page does not claim complete audit coverage for every administrator action. Session duration and idle timeout come from stored/configured session values; no universal fixed duration is asserted here.

## Source Anchors

- Route group and per-route checks: `backend/cmd/api/routes.go`
- JWT/session, passkey, permission, and geographic middleware: `backend/internal/middleware/middleware.go`
- Role defaults and permission keys: `backend/internal/models/user.go`
- Role and permission persistence: `backend/internal/repository/admin_governance_repo.go`
- Admin passkey/session model: `backend/internal/models/passkey.go`
- Admin session revocation handler: `backend/internal/handler/admin_sub_security_handler.go`
- Admin role enum changes: migrations `001_schema.sql` and `071_admin_role_enum_values.sql`
