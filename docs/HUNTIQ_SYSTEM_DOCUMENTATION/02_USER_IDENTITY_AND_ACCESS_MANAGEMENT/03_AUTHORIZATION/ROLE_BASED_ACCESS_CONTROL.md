# Role and Permission Based Access Control

**Source:** `backend/internal/models/user.go`, `backend/internal/models/admin_scope.go`, `backend/internal/middleware/middleware.go`, `backend/cmd/api/routes.go`

**Review date:** 2026-12-19  
**Status:** Partially implemented; deployment assignments and full route coverage are unverified.

## Authorization Model

HUNTIQ has marketplace accounts and privileged administrator accounts. Admin access is evaluated on the server using the authenticated account, current database-backed permissions, and geographic scope where the route requires it. A frontend portal or hidden navigation item is not an authorization boundary.

Keep these concepts distinct:

| Concept | Meaning |
|---|---|
| Portal/workspace | Frontend operational surface; six consoles are documented in the [admin architecture report](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/ADMINISTRATION_ARCHITECTURE_IMPLEMENTATION_REPORT.md). Finance also has a dedicated workspace. |
| Role | Account classification used by authentication and admin governance. |
| Permission | Server-checked capability such as `products`, `categories`, `finance`, or `admin.approvals.decide`. |
| Scope | Geographic records the administrator may access; active city/location assignments are persisted separately. |
| Task | Work item or assignment; a general centralized task/SLA engine is not implemented. |
| Approval | Separate request/decision record used by selected high-risk workflows; coverage is partial. |

## Enforcement Evidence

- Canonical permission keys and default permissions are in `backend/internal/models/user.go` (`AllAdminPermissions`, `DefaultAdminPermissions`).
- Route groups apply permission middleware in `backend/cmd/api/routes.go`; middleware resolves effective permission through current server-side authority in `backend/internal/middleware/middleware.go`.
- Geographic scope is represented by `backend/internal/models/admin_scope.go` and location assignment repositories/services, with migrations 066 and 070.
- The middleware and model test files cover selected authorization cases. They do not prove every route or production assignment is correct.

## Limits and Operating Rules

- New-admin defaults omit sensitive financial and audit permissions; effective grants must be reviewed and minimized.
- Scope must be enforced in backend queries and writes, not inferred from a selected portal or frontend filter.
- Permission changes and high-risk operations require audit evidence; approval controls are only wired into selected workflows.
- Do not publish an account roster or assert that a particular administrator is active without authorized live-database verification.
- Refer to the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md) for current gaps.
