# User Roles and Account Types
> Complete role system. Source-verified. 2026-12-10.

---

## Account Model

One HUNTIQ account (`users` table) holds:

```
users.role           = "seller" (all marketplace users) | "admin"
users.admin_role     = one of 34 sub-roles (admin only)
users.tier           = seller tier: normal | gold | premium | ultra
users.buyer_tier     = buyer tier: normal | gold | premium | ultra
users.membership_tier = unified tier (highest of seller/buyer)
users.account_entity_type = INDIVIDUAL | COMPANY | GOVERNMENT | OTHER_LEGALLY_APPROVED_ENTITY
users.capabilities   = additive list: [buyer, seller, landlord, renter, service_provider, advertiser]
```

> **Note:** `role = "seller"` means "marketplace user" — not someone actively listing. Actual listing ability controlled by `seller` capability.

---

## Capabilities (Additive — `user_capabilities` table)

| Capability | Meaning | Activation |
|-----------|---------|-----------|
| `buyer` | Can browse and buy listings | Auto-granted on registration |
| `seller` | Can list products for sale | Activate separately |
| `landlord` | Can list properties for rent | Activate when seller_preference=rent |
| `renter` | Can inquire on rental listings | Same as buyer |
| `service_provider` | Can list services | Activate separately |
| `advertiser` | Can post announcements | Activate separately |

**Activation:** `POST /api/auth/capabilities/activate` with `capability` + `businessName` + `preference`

---

## Admin Sub-Roles (34 total)
**Source:** `internal/models/passkey.go`

### Department 1: Executive & Strategic Governance
| Role Code | Constant | Portal |
|-----------|---------|--------|
| `platform_owner` | `RolePlatformOwner` | Executive (all portals) |
| `gov_compliance_officer` | `RoleGovComplianceOfficer` | Executive |
| `legal_counsel` | `RoleLegalCounsel` | Executive |
| `hr_director` | `RoleHRDirector` | Executive ⚠️ (frontend bug) |

### Department 2: Cybersecurity & SOC
| Role Code | Constant | Portal |
|-----------|---------|--------|
| `ciso` | `RoleCISO` | Security + Executive |
| `security_admin` | `RoleSecurityAdmin` | Security |
| `soc_analyst` | `RoleSOCAnalyst` | Security |
| `fraud_investigator` | `RoleFraudInvestigator` | Security |
| `compliance_auditor` | `RoleComplianceAuditor` | Security |

### Department 3: Finance & Treasury
| Role Code | Constant | Portal |
|-----------|---------|--------|
| `finance_director` | `RoleFinanceDirector` | Executive ⚠️ (frontend bug) |
| `transaction_auditor` | `RoleTransactionAuditor` | Admin dashboard |
| `tax_controller` | `RoleTaxController` | Admin dashboard |
| `escrow_reconciler` | `RoleEscrowReconciler` | Admin dashboard |
| `finance_support_agent` | `RoleFinanceSupportAgent` | Admin dashboard |

### Department 4: VIP & Growth
| Role Code | Constant | Portal |
|-----------|---------|--------|
| `vip_account_director` | `RoleVIPAccountDirector` | Platform ⚠️ (frontend bug) |
| `gold_concierge` | `RoleGoldConcierge` | Support |
| `premium_concierge` | `RolePremiumConcierge` | Support |
| `referral_director` | `RoleReferralDirector` | Admin dashboard |
| `retention_specialist` | `RoleRetentionSpecialist` | Support |

### Department 5: Operations & KYC
| Role Code | Constant | Portal |
|-----------|---------|--------|
| `operations_admin` | `RoleOperationsAdmin` | Operations |
| `kyc_verification_officer` | `RoleKYCVerificationOfficer` | Operations |
| `product_inspection_officer` | `RoleProductInspectionOfficer` | Operations |
| `dispute_refund_officer` | `RoleDisputeRefundOfficer` | Operations |
| `appeals_officer` | `RoleAppealsOfficer` | Operations |

### Department 6: Catalog & Moderation
| Role Code | Constant | Portal |
|-----------|---------|--------|
| `platform_admin` | `RolePlatformAdmin` | Platform |
| `taxonomy_architect` | `RoleTaxonomyArchitect` | Platform |
| `gis_location_specialist` | `RoleGISLocationSpecialist` | Platform |
| `content_moderator` | `RoleContentModerator` | Moderation |
| `moderator` | `RoleModerator` (alias) | Moderation |
| `customer_support_lead` | `RoleCustomerSupportLead` | Support |
| `support_agent` | `RoleSupportAgent` | Support |

### Legacy (Backward Compatibility Only)
| Role Code | Constant | Status |
|-----------|---------|--------|
| `super` | `LegacyRoleSuper` | 🔴 Deprecated |
| `normal` | `LegacyRoleNormal` | 🔴 Deprecated |

---

## Admin Hierarchy Model

**File:** `internal/models/admin_hierarchy.go`

Hierarchy levels: `owner` → `super_admin` → `head_admin` → `manager` → `staff`

Each admin can have:
- `can_create`: whether they can create sub-admins
- `can_suspend`: whether they can suspend sub-admins
- Geographic scope: `scope_type` (national/regional) + `scope_region` (ALL or specific region)
- Parent admin: `parent_admin_id` on `users` table

Ethiopian Regions in hierarchy:
`addis_ababa`, `dire_dawa`, `oromia`, `amhara`, `tigray`, `snnpr`, `somali`, `afar`, `benishangul_gumuz`, `gambela`, `harari`, `sidama`

---

## Organization Accounts

**Table:** `organizations`  
**Service:** `internal/service/organization_service.go`

Organization types: COMPANY, GOVERNMENT, NGO, OTHER  
Status lifecycle: pending → approved / rejected  
Member roles: `owner`, `manager`, `staff`, `viewer` (enforced by `isValidStaffRole()`)

Admin review: `PUT /admin/organizations/:id/review` (requires `sellers` or `trust_safety`)

---

## Seller Preference

`users.seller_preference`: `sale` | `rent` | `both`  
Used to determine listing type defaults and landlord capability on registration.

---

## Account Entity Types

| Code | Description |
|------|-------------|
| `INDIVIDUAL` | Natural person |
| `COMPANY` | Registered business |
| `GOVERNMENT` | Government entity |
| `OTHER_LEGALLY_APPROVED_ENTITY` | Other registered legal entity |
