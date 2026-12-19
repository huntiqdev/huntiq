# Permission Model

**Document ID:** 02/03/PERMISSION_MODEL  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; route and handler checks are present, but authorization is not expressed as one uniform policy for every resource.

## Request Authorization

Authorization is enforced at multiple points rather than through one universal ordered checklist:

| Layer | Current behavior |
|---|---|
| Authentication | Protected routes require a valid marketplace or admin session/token. |
| Account state | Middleware checks active user state; admin requests also require a current active admin user and server-side admin session. |
| Marketplace role/capability | Marketplace routes commonly require a non-admin account or a capability/role claim. Some compatibility paths allow all non-admin accounts for marketplace roles. |
| Admin permission | Admin route handlers use `RequirePermission` or `RequireAnyPermission` for named keys. |
| Admin role and portal | Selected routes add explicit administrator-role and portal checks. |
| Geographic scope | The admin route group loads the current scope; regional administrators are allowed only on handlers designated as geographically scoped. |
| Resource ownership | Ownership and membership checks live in individual handlers/services/repositories where implemented; they are not implied by authentication alone. |
| Tier and business rules | Services enforce entitlement, status, and quota conditions on relevant workflows. |

## Administrator Permissions

`admin_role` is stored on the shared `users` record. Role defaults are defined in `backend/internal/models/user.go`; explicit rows in `admin_permissions` override those defaults, including an explicit disabled value. Routes declare required permission keys in `backend/cmd/api/routes.go`. Selected sensitive actions use additional role checks, reauthentication, or the central approval workflow.

The set of permission keys is maintained in `models.AllAdminPermissions`; this document does not duplicate the changing full list. A user interface permission or portal visibility alone does not prove backend access control. The registered route and its handler/service checks are authoritative.

## Marketplace Permissions and Limits

Public listing and category reads are available through public routes. Creation and seller updates use seller routes and service validation. Buyer, seller, renter, and landlord labels should not be read as independent roles with uniform enforcement: the middleware contains compatibility behavior for marketplace accounts, while ownership, listing state, verification, and membership checks are applied by specific workflows.

The implementation does not establish one platform-wide CRUD matrix for every resource. Check the specific route and service before documenting access to a protected object. See [resource access rules](RESOURCE_ACCESS_RULES.md) and the [API endpoint register](../../10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/ENDPOINT_REGISTER.md).

## Security Limitations

- A permission assigned in the database is only effective where the route or handler checks it.
- Geographic filtering is enabled for a selected route allowlist; other routes fail closed for regional administrators.
- Audit logging is implemented for selected operations, but complete coverage is not established.
- Live production role assignments, permission rows, and deployment configuration have not been queried as part of this source review.

## Source Anchors

- Route requirements: `backend/cmd/api/routes.go`
- Permission middleware: `backend/internal/middleware/middleware.go`
- Role defaults and permission keys: `backend/internal/models/user.go`
- Effective permission resolution: `backend/internal/repository/admin_governance_repo.go`
- Marketplace product routes and service checks: `backend/internal/handler/product_handler.go`, `backend/internal/service/product_service.go`
