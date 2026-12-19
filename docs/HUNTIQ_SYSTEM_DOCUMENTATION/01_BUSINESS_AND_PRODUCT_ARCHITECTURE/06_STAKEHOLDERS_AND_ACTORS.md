# Stakeholders and Application Actors

**Document ID:** DOC-01-06  
**Pillar:** 01 — Business and Product Architecture  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Sources:** `backend/internal/models/user.go`, auth and organization services, `backend/cmd/api/routes.go`, and admin permission/scope middleware

Persona names describe business activity; they do not necessarily identify separate database roles or completed workflows.

## Marketplace actors

| Actor | Current application identity | Supported activity and boundary |
|---|---|---|
| Seller | Marketplace account with seller access | Creates listings, reviews incoming enquiries, and may submit an agreement report. The report is not a verified sale or payment. |
| Buyer | Marketplace account with buyer access | Browses listings and submits an enquiry/order request. An enquiry is not a completed purchase. |
| Landlord / renter | Seller or buyer acting on a rental listing | Uses listing and shared enquiry paths. No lease-signing, deposit, or recurring-rent workflow is established. |
| Service provider / employer / advertiser | Marketplace account creating an announcement listing | Classification and listing data support discovery; no full service fulfillment, hiring, or gig-contract lifecycle is established. |
| Organization owner/member | User associated with an organization record or Ultra workspace | Organization registration/membership and workspace operations are partial capabilities; they do not imply a complete enterprise operations suite. |

Buyer and seller access are enforced by role-specific route groups. The checked-in `users` uniqueness constraint is `(phone, role)`, so do not describe phone uniqueness as one phone across every role without accounting for role-specific records.

## Administrative actors

Administrators use an `admin` account with database-backed role/permission state and geographic scope where assigned. `platform_owner`, operational roles, reviewers, and support staff are authorization concepts; a live staff roster or active assignment cannot be inferred from role constants. Routes are permission-gated and some operations require platform-level checks or high-risk approval records.

See [role-based access control](../02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/03_AUTHORIZATION/ROLE_BASED_ACCESS_CONTROL.md), the [admin architecture report](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/ADMINISTRATION_ARCHITECTURE_IMPLEMENTATION_REPORT.md), and the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).

## External stakeholders and providers

| Stakeholder/provider | Relationship | Current implementation boundary |
|---|---|---|
| Ethio Telecom / Telebirr | Intended SMS/payment provider | AfroMessage SMS integration is partial and delivery is unverified. Telebirr production payment is blocked pending official integration and verification. |
| Commercial Bank of Ethiopia | Intended payment provider | Adapter boundary exists and fails closed pending official merchant integration. |
| Fayda/NIDP | Identity verification provider | Provider access and end-to-end verification are unavailable/unverified. |
| Google Gemini | Optional AI provider | Python AI service may call the provider when configured; availability and behavior are not verified here. |
| City-based operational staff | Virtual geographic operating scope | Assignment is application scope, not evidence of a physical regional office. The documented physical-office assumption is one central office in Addis Ababa; actual premises were not verified. |

## Route families

- Marketplace: `/api/auth/*`, `/api/seller/*`, `/api/buyer/*`, listing/search routes.
- Organization and workspace: organization routes and `/api/ultra/workspaces/*`.
- Administration: `/api/admin/*`, guarded by authentication, role, permission, and applicable scope middleware.
