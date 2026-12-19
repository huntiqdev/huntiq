# Authorization and RBAC

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — middleware, database permission checks, passkey sessions, and geographic scopes are present; route behavior remains route-specific.  
**Sources:** `backend/internal/middleware/middleware.go`, `backend/internal/models/user.go`, `backend/internal/service/admin_auth_service.go`, `backend/cmd/api/routes.go`

## Authorization layers

Admin APIs commonly require an authenticated admin identity, an admin session authenticated by passkey (with a restricted first-passkey bootstrap path), an active geographic assignment, and route-specific permissions. Not every route uses the same combination; the registered route is authoritative. Some regional scopes are allowed only where the handler applies geographic SQL predicates.

`RequirePermission` asks the permission checker for the authenticated administrator's effective permission. Role defaults are defined in `RoleDomainPermissions`; explicit database permission records can override those defaults, including revocation. `RequireAnyPermission` permits any listed permission. `RequirePermissionOrSuper` is a compatibility alias and performs the same check.

Marketplace accounts use shared user identity with capabilities; admin roles and permissions are separate. A role label or visible frontend link alone does not establish backend access.

## Current evidence and limits

The older portal matrix and D-001 through D-004 defect list in this file were based on a prior frontend/backend state and are no longer a reliable current matrix. See [Administration Architecture Implementation Report](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/ADMINISTRATION_ARCHITECTURE_IMPLEMENTATION_REPORT.md) and the route inventory for current role, permission, scope, and approval evidence.

This source review does not certify deployed assignments, every endpoint's scope predicate, or a production authorization test. A route must be checked together with its middleware and handler/repository behavior.
