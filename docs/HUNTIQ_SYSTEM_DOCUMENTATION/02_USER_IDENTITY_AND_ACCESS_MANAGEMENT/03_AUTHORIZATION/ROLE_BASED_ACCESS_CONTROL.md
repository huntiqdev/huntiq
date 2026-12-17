# Role-Based Access Control

**Document ID:** 02/03/ROLE_BASED_ACCESS_CONTROL  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Overview

HUNTIQ implements RBAC at two levels:

1. **Marketplace RBAC:** Coarse-grained — all verified marketplace users have the same base permissions; differences are enforced by business rules (tier quotas, verification status) rather than named roles.
2. **Admin RBAC:** Fine-grained — 32 named sub-roles across 6 portals, each with a specific permission set.

---

## Marketplace User RBAC

Marketplace users are assigned a single `role` claim of `"user"` in their JWT. All verified users have the same base permission set. Access restrictions within the marketplace are enforced by:

- **Account status:** Suspended users are blocked at the middleware layer
- **Verification status:** Unverified users cannot create listings or initiate leads
- **Membership tier:** Tier-based quotas are enforced at the service layer, not through named roles
- **Ownership:** Users can only edit/delete their own listings

The JWT middleware (`backend/internal/middleware/`) reads the `role` claim. For marketplace users, the middleware primarily checks for a valid token; the application layer handles ownership and tier checks.

---

## Admin RBAC

Admin users have a `role` claim of `"admin"` plus a `sub_role` list in their JWT or session record. The sub-role list determines which admin portal endpoints are accessible.

### 6 Admin Portals

| Portal | Purpose |
|---|---|
| Operations | Content moderation, listing review, user management |
| Finance | Transaction management, refunds, commission reconciliation |
| Governance | Policy, appeals, audit log review |
| Hierarchy | Category, location, attribute masterdata management |
| Security | Account suspension, OTP unblocking, fraud investigation |
| Analytics | Financial dashboards, FP&A views, referral metrics |

### Sub-Role Permission Enforcement

Each admin API endpoint is annotated with the required sub-role(s). The admin middleware checks the requesting admin's sub-role list against the endpoint's required roles before forwarding the request.

If the sub-role is missing: the middleware returns `403 Forbidden` with a `insufficient_permissions` error code.

Handlers: `admin_operations_handler.go`, `admin_finance_handler.go`, `admin_governance_handler.go`, `admin_hierarchy_handler.go`, `admin_sub_security_handler.go`

### Sub-Role Examples

**Operations portal sub-roles:**
- `ops:listing:review` — can view and moderate listings in review queue
- `ops:listing:delete` — can delete listings
- `ops:user:review` — can view user profiles for moderation

**Finance portal sub-roles:**
- `fin:transaction:view` — read-only access to transaction records
- `fin:refund:approve` — can approve refunds
- `fin:commission:view` — can view commission reports

**Security portal sub-roles:**
- `sec:account:suspend` — can suspend user accounts
- `sec:otp:unblock` — can unblock phone numbers
- `sec:session:revoke` — can revoke user sessions

The full list of 32 sub-roles is defined in `backend/internal/models/admin.go` or equivalent.

---

## Role Assignment

- Marketplace user role is assigned automatically at registration.
- Admin sub-roles are assigned by a super admin or portal admin through the admin management portal.
- Sub-role changes take effect immediately on the server-side session; the admin must refresh their session to see updated permissions in the JWT claims.
