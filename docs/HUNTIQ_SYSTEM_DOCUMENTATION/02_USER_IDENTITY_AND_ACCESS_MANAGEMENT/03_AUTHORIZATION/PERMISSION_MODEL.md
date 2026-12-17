# Permission Model

**Document ID:** 02/03/PERMISSION_MODEL  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Model Design

HUNTIQ's permission model combines JWT-embedded claims (for fast middleware decisions) with server-side enforcement (for admin and sensitive operations). The model follows a least-privilege principle: users and admins can only perform actions explicitly permitted by their role and status.

## Permission Resolution Order

For every API request, the system evaluates permissions in this order:

1. **TLS/CORS check:** Is the request from an allowed origin?
2. **Authentication check:** Is there a valid JWT?
3. **Account status check:** Is the account active (not suspended/blocked)?
4. **Role check:** Does the token's `role` claim match what this endpoint requires?
5. **Sub-role check (admin only):** Does the admin have the specific sub-role for this action?
6. **Ownership check (resource-level):** Is this resource owned by the authenticated user?
7. **Tier/quota check:** Does the user's tier allow this action (listing quota, lead rate limit)?

If any check fails, the request is rejected with the appropriate HTTP status code.

## Permission Definitions

### Marketplace Endpoints

| Permission Class | Required State |
|---|---|
| Public browse/search | None (unauthenticated allowed) |
| View listing detail | None |
| Create listing | Verified user, within tier quota |
| Edit own listing | Verified user, listing owner |
| Delete own listing | Verified user, listing owner |
| Initiate lead | Verified user, not rate-limited |
| View own leads | Verified user |
| Update own profile | Verified user |
| Upgrade membership | Verified user |

### Admin Endpoints

Admin endpoints require:
1. Valid admin JWT (`role == "admin"`)
2. Active server-side admin session record
3. Matching sub-role in the endpoint's required sub-role list

### Super Admin Endpoints

A small set of endpoints (admin user creation, system configuration) require the super-admin flag in addition to the admin role.

## Implicit Permissions vs. Explicit Denials

The model uses **default-deny**: endpoints are protected unless explicitly marked public. The middleware denies any authenticated request that lacks the required role or sub-role.

There is no explicit "deny" rule layer — denied access is the absence of an allow rule. This simplifies the permission configuration but means missing allow rules can accidentally block legitimate access.

## Permission Escalation Prevention

- Marketplace users cannot access any admin endpoint, regardless of JWT manipulation, because admin endpoints check for `role == "admin"` and a server-side session.
- Admin users cannot access endpoints requiring a sub-role they do not hold.
- Sub-role assignments can only be made by a super admin or portal admin, not by the sub-role holder themselves.

## Configuration

Endpoint permission requirements are declared in the route configuration (`backend/cmd/api/routes.go`) using middleware chains. Each route specifies the required role and sub-role(s) as middleware parameters.
