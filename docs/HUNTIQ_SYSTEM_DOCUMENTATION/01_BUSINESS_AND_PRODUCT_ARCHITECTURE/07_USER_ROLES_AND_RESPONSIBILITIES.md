# User Roles and Responsibilities

**Document ID:** DOC-01-07  
**Pillar:** 01 — Business and Product Architecture  
**Status:** PARTIALLY_IMPLEMENTED; role, capability, and administrator-permission mechanisms exist, with workflow-specific enforcement.

## Marketplace Accounts

Marketplace accounts are rows in `users`. The `role` field distinguishes marketplace accounts from administrators; `capabilities` and service checks represent marketplace actions. The middleware includes compatibility behavior that grants non-admin marketplace access for buyer, seller, landlord, and renter route groups, so capability labels should not be treated as a uniform, globally enforced role matrix.

| Capability | Intended activity | Current boundary |
|---|---|---|
| `buyer` | Browse and make enquiries | Public browse routes exist; enquiry rules are checked by their own handlers/services. |
| `seller` | Create and manage listings | Seller routes and listing ownership/status validation apply. |
| `landlord` / `renter` | Publish or enquire on rentals | Rental listing fields and workflows exist; verify each route for its specific checks. |
| `service_provider` / `advertiser` | Use service or announcement paths | Do not infer a separate permission system from these capability names alone. |

Membership tier and account status are separate from role/capability. They can affect eligibility, limits, and visibility through service-level rules.

## Organization Membership

The organization model has an owner and active member records. Supported member roles are `owner`, `admin`, `publisher`, `finance`, and `viewer`. Current member-management checks enforce owner/admin restrictions for adding, changing, and removing members; ownership is not a general permission grant for every marketplace operation.

## Administrator Roles

Administrators are shared `users` rows with `role = 'admin'`. Their `admin_role` has role defaults, and records in `admin_permissions` can override those defaults. The role constants are maintained in `backend/internal/models/passkey.go`; legacy `super` and `normal` values remain for compatibility.

| Role domain | Named roles in source |
|---|---|
| Executive and governance | `platform_owner`, `gov_compliance_officer`, `legal_counsel`, `hr_director` |
| Security and trust | `ciso`, `security_admin`, `soc_analyst`, `fraud_investigator`, `compliance_auditor` |
| Finance | `finance_director`, `transaction_auditor`, `tax_controller`, `escrow_reconciler`, `finance_support_agent` |
| Growth and member services | `vip_account_director`, `gold_concierge`, `premium_concierge`, `referral_director`, `retention_specialist` |
| Marketplace operations | `operations_admin`, `kyc_verification_officer`, `product_inspection_officer`, `dispute_refund_officer`, `appeals_officer` |
| Platform, catalog, and support | `platform_admin`, `taxonomy_architect`, `gis_location_specialist`, `content_moderator`, `moderator`, `customer_support_lead`, `support_agent` |

Role names do not by themselves establish access to every page or API. Routes also use named permissions, selected portal checks, geographic scope, and sometimes approval or reauthentication checks. See [administrative access](../02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/03_AUTHORIZATION/ADMINISTRATIVE_ACCESS.md) for the current enforcement boundary.

## Geographic Scope and Evidence

Administrator scope is stored on the user and can include time-bounded location assignments. Some routes apply geographic SQL filtering; regional administrators are blocked from routes whose handlers are not designated as scoped. This source model does not establish physical regional offices.

Source anchors: `backend/internal/models/user.go`, `backend/internal/models/passkey.go`, `backend/internal/models/organization.go`, `backend/internal/middleware/middleware.go`, and migrations `066_admin_scope_validity.sql` and `070_admin_location_assignments.sql`.
