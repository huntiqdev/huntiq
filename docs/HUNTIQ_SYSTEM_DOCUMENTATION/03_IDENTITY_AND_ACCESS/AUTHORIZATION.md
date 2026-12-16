# Authorization and Access Control
> Complete permission system. Source-verified. 2026-12-10.

---

## Middleware Stack (all in `internal/middleware/middleware.go`)

| Middleware | Purpose | Location |
|-----------|---------|---------|
| `RequireAuth` | Enforce valid JWT | Any protected route |
| `OptionalAuth` | Enrich context if logged in | Public routes |
| `RequireRole(role)` | Exact role match (seller/admin) | Role-restricted routes |
| `RequireCapability(cap)` | Exact capability check | Capability-restricted routes |
| `RequireSuperAdmin` | platform_owner or super only | Governance routes |
| `RequirePlatformOwner` | platform_owner only (alias) | Critical governance |
| `RequirePlatformAdmin` | platform_owner or platform_admin | Catalog management |
| `RequireSecurityAdmin` | platform_owner, ciso, security_admin | Security routes |
| `RequireExplicitAdminRole(roles...)` | Exact admin role match | Specific role gates |
| `RequireAdminLevel(minRole)` | Level-based hierarchy gate | Legacy compat |
| `RequirePortal(portal)` | Portal + session scope enforcement | Console routes |
| `RequireReauth(scope)` | Fresh re-auth via X-Reauth-Token | High-risk operations |
| `RequirePermission(perm)` | DB-authoritative permission check | Fine-grained admin |
| `RequirePermissionOrSuper(perm)` | As above but super always passes | Admin sub-pages |
| `RequireAnyPermission(perms...)` | Any of list passes | Multi-permission routes |
| `RequireSellerTier(minTier)` | Minimum seller tier check | Tier-gated operations |
| `RequireNoMaintenance` | Block if platform in maintenance | Public routes |

---

## Permission System (`RequirePermission`)

**Source:** `middleware.go` line 472 — receiver method on `Middleware` struct  
**DB table:** `admin_permissions`  
**Hierarchy:**
1. `platform_owner` or `super` → always pass (no DB check)
2. `permissionChecker(adminID, permission)` → DB-authoritative (allows explicit revocations)
3. Fallback: `models.RoleDomainPermissions[adminRole][permission]` → role-based defaults

### Available Permission Keys
| Key | Controls |
|-----|---------|
| `sellers` | Seller management, verification |
| `products` | Product listing management |
| `pending` | Product pending review queue |
| `categories` | Category/taxonomy management |
| `locations` | Location hierarchy management |
| `banners` | Hero banner management |
| `analytics` | Analytics and dashboards |
| `settings` | Platform settings |
| `logs` | Audit logs |
| `otp_logs` | OTP audit logs |
| `finance` | Financial data |
| `finance:manage` | Financial modification |
| `profit` | Profit analytics |
| `transactions` | Transaction ledger |
| `seller_upgrades` | Seller tier upgrade requests |
| `buyer_upgrades` | Buyer tier upgrade requests |
| `premium_users` | Premium subscriber management |
| `referrals` | Referral program management |
| `withdrawals` | Referral withdrawal approvals |
| `trust_safety` | Trust & safety cases |
| `seller_verification` | KYC document verification |
| `refunds` | Refund requests |
| `appeals` | Account appeals |
| `operations` | Operations monitor and jobs |
| `category_trends` | Category popularity analytics |

---

## Portal Access Matrix

| Portal | Allowed Admin Roles | Backend | Frontend |
|--------|-------------------|---------|---------|
| `executive` | platform_owner, super, gov_compliance_officer, legal_counsel, **hr_director**, **finance_director** | ✅ | ⚠️ Missing hr_director, finance_director |
| `security` | platform_owner, super, ciso, security_admin, soc_analyst, fraud_investigator, compliance_auditor | ✅ | ✅ |
| `platform` | platform_owner, super, platform_admin, taxonomy_architect, gis_location_specialist, **vip_account_director** | ✅ | ⚠️ Missing vip_account_director |
| `operations` | platform_owner, super, operations_admin, kyc_verification_officer, product_inspection_officer, dispute_refund_officer, appeals_officer | ✅ | ✅ |
| `moderation` | platform_owner, super, content_moderator, moderator | ✅ | ✅ |
| `support` | platform_owner, super, customer_support_lead, support_agent, gold_concierge, premium_concierge, retention_specialist | ✅ | ✅ |

---

## Role Booleans in AuthContext (Frontend)

```typescript
isPlatformOwner  = adminRole === 'platform_owner' || adminRole === 'super'
isPlatformAdmin  = adminRole === 'platform_admin' || isPlatformOwner
isSecurityAdmin  = adminRole IN [security_admin, ciso, soc_analyst, fraud_investigator, compliance_auditor] || isPlatformOwner
isOperationsAdmin = adminRole IN [operations_admin, kyc_*, product_inspection, dispute_refund, appeals] || isPlatformOwner
isModerator      = adminRole IN [moderator, content_moderator] || isPlatformOwner
isSupportAgent   = adminRole IN [support_agent, customer_support_lead] || isPlatformOwner
```

---

## Seller Tier Gating (`RequireSellerTier`)

```
normal < gold < premium < ultra
```

A route gated at `gold` accepts gold, premium, and ultra sellers.  
Used for: advanced listing features, additional image slots, multi-location.

---

## Capability Gating (`RequireCapability`)

```
POST /api/seller/products      → RequireCapability("seller")
POST /api/landlord/rentals     → RequireCapability("landlord")
GET  /api/buyer/orders         → RequireCapability("buyer")
```

Capabilities come from JWT claims (authoritative) with legacy fallback to role-based inference.

---

## Known Authorization Issues

> Full details: `ADMIN_ISSUES.md`

1. **5 `/admin/*` pages have sidebar-only gate** — `/admin/trust-safety`, `/admin/verification`, `/admin/appeals`, `/admin/refunds`, `/admin/operations` — any admin can reach by direct URL
2. **Frontend/backend portal mismatch** — `hr_director`, `finance_director`, `vip_account_director` have backend access but frontend blocks them
3. **Sidebar shows moderation console link to operations admins** — clicking redirects them to login
