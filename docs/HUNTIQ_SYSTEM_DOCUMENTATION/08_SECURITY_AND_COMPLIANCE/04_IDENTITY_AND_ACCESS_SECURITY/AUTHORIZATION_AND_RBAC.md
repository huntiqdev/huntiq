# DOC-08-04-05 | Authorization and RBAC

**Document ID:** DOC-08-04-05  
**Pillar:** 08 — Security and Compliance  
**Domain:** Identity and Access Security  
**Implementation Status:** IMPLEMENTED (with known defects)  
**Version:** 1.0  
**Last Reviewed:** 2026-12-10  
**Source:** `backend/internal/middleware/middleware.go`, `backend/internal/service/admin_auth_service.go`

---

## 1. Authorization Architecture

HUNTIQ uses a layered authorization model:

```
Layer 1: RequireAuth middleware — validates JWT or server session token
Layer 2: RequireRole / RequireCapability — coarse role check
Layer 3: RequirePortal — portal-scoped admin access
Layer 4: RequirePermission — fine-grained DB permission check
Layer 5: Page-level guard — INCOMPLETE (see defects)
```

---

## 2. Middleware Function Inventory

| Middleware | Type | Source | Purpose |
|-----------|------|--------|---------|
| `RequireAuth` | Method on Middleware | middleware.go:94 | Validates token, sets locals |
| `OptionalAuth` | Method on Middleware | middleware.go:192 | Enriches context if authenticated |
| `RequireRole(role)` | Package function | middleware.go:255 | Enforces role or capability |
| `RequireCapability(cap)` | Package function | middleware.go:305 | Alias for RequireRole |
| `RequireSuperAdmin` | Package function | middleware.go:310 | platform_owner or super only |
| `RequirePlatformOwner` | Package function | middleware.go:319 | Alias for RequireSuperAdmin |
| `RequirePlatformAdmin` | Package function | middleware.go:324 | platform_owner or platform_admin |
| `RequireSecurityAdmin` | Package function | middleware.go:337 | CISO, security_admin, or owner |
| `RequireExplicitAdminRole(roles...)` | Package function | middleware.go:350 | Exact role match list |
| `RequireAdminLevel(minRole)` | Package function | middleware.go:371 | Deprecated — routes to above |
| `RequirePortal(portal)` | Package function | middleware.go:385 | Portal + session scope check |
| `RequireReauth(scope)` | Method on Middleware | middleware.go:444 | X-Reauth-Token validation |
| `RequirePermission(perm)` | Method on Middleware | middleware.go:472 | DB-authoritative permission |
| `RequirePermissionOrSuper(perm)` | Method on Middleware | middleware.go:502 | Alias |
| `RequireAnyPermission(perms...)` | Method on Middleware | middleware.go:509 | Any of list |
| `RequireSellerTier(minTier)` | Method on Middleware | middleware.go:543 | Minimum tier check |
| `RequireNoMaintenance` | Method on Middleware | middleware.go:570 | Blocks if maintenance_mode=true |

---

## 3. Admin Role → Portal Matrix

| Admin Role | Portal | Verified Source |
|-----------|--------|----------------|
| platform_owner | All portals | middleware.go:395 |
| super (legacy) | All portals | middleware.go:395 |
| gov_compliance_officer | executive | middleware.go:407 |
| legal_counsel | executive | middleware.go:407 |
| hr_director | executive (backend) | middleware.go:407 — **frontend MISSING** |
| finance_director | executive (backend) | middleware.go:407 — **frontend MISSING** |
| platform_admin | platform | middleware.go:411 |
| taxonomy_architect | platform | middleware.go:411 |
| gis_location_specialist | platform | middleware.go:411 |
| vip_account_director | platform (backend) | middleware.go:412 — **frontend MISSING** |
| ciso | security | middleware.go:416 |
| security_admin | security | middleware.go:416 |
| soc_analyst | security | middleware.go:418 |
| fraud_investigator | security | middleware.go:418 |
| compliance_auditor | security | middleware.go:418 |
| operations_admin | operations | middleware.go:422 |
| kyc_verification_officer | operations | middleware.go:422 |
| product_inspection_officer | operations | middleware.go:424 |
| dispute_refund_officer | operations | middleware.go:424 |
| appeals_officer | operations | middleware.go:424 |
| content_moderator | moderation | middleware.go:428 |
| moderator | moderation | middleware.go:428 |
| customer_support_lead | support | middleware.go:433 |
| support_agent | support | middleware.go:433 |
| gold_concierge | support | middleware.go:435 |
| premium_concierge | support | middleware.go:435 |
| retention_specialist | support | middleware.go:435 |

---

## 4. Permission System

**DB table:** `admin_permissions`  
**Authoritative:** DB permissions (can revoke individual permissions)  
**Fallback:** `models.RoleDomainPermissions[adminRole][permission]` — role baseline

### Available Permission Keys
`sellers`, `products`, `pending`, `categories`, `locations`, `banners`, `analytics`, `settings`, `logs`, `otp_logs`, `finance`, `finance:manage`, `profit`, `transactions`, `seller_upgrades`, `buyer_upgrades`, `premium_users`, `referrals`, `withdrawals`, `trust_safety`, `seller_verification`, `refunds`, `appeals`, `operations`, `category_trends`, `banners`

---

## 5. Known Authorization Defects (from ADMIN_ISSUES.md)

| Defect | Severity | Description |
|-------|---------|-------------|
| D-001 | Critical | 5 `/admin/*` pages (`trust-safety`, `verification`, `appeals`, `refunds`, `operations`) have sidebar-only gate — URL bypass gives full access to any authenticated admin |
| D-002 | Medium | Frontend `/executive-console` guard does not include `hr_director` or `finance_director` — backend allows them, frontend blocks them |
| D-003 | Medium | Frontend `/platform-console` guard does not include `vip_account_director` — same mismatch |
| D-004 | Medium | Sidebar shows moderation console link to `isOperationsAdmin` roles, but console page guard rejects them |

**Required fix for D-001:** Add `canAccess` check and `router.push('/admin/dashboard')` to each affected page, following the pattern in `/admin/settings/page.tsx` (the only page that correctly guards itself).

---

## 6. Capability-Based Access for Marketplace Users

```go
// In RequireRole middleware:
// All registered non-admin users have unified marketplace capabilities
if role == "seller" || role == "buyer" || role == "landlord" || role == "renter" {
    userRole, _ := c.Locals("role").(string)
    if userRole != "" && userRole != "admin" {
        return c.Next()  // Any registered user passes
    }
}
```

This is intentional: HUNTIQ's single master account model means any registered user can act as buyer, seller, or landlord. The specific capabilities (from JWT `Capabilities` array) govern what they can actually do.
