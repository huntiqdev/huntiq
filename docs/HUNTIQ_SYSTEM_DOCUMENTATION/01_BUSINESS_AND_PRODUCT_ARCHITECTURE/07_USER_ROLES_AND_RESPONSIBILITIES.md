# DOC-01-07 | User Roles and Responsibilities

**Document ID:** DOC-01-07 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/models/passkey.go`, `backend/internal/models/user.go`

## Account Model
One HUNTIQ account (`users` table) holds everything:
- `role`: `seller` (all marketplace users) or `admin`
- `admin_role`: one of 32 enterprise sub-roles (admin accounts only)
- `capabilities`: additive list — buyer, seller, landlord, renter, service_provider, advertiser
- `tier` / `buyer_tier` / `membership_tier`: Normal, Gold, Premium, Ultra

## Marketplace Capabilities
| Capability | Description |
|-----------|-------------|
| `buyer` | Browse and contact sellers |
| `seller` | List products for sale |
| `landlord` | List rental properties |
| `renter` | Enquire on rental listings |
| `service_provider` | List services |
| `advertiser` | Post announcements |

## Admin Sub-Roles (32 total)
Grouped by portal:

**Executive Portal:** platform_owner, gov_compliance_officer, legal_counsel, hr_director, finance_director  
**Security Portal:** ciso, security_admin, soc_analyst, fraud_investigator, compliance_auditor  
**Platform Portal:** platform_admin, taxonomy_architect, gis_location_specialist, vip_account_director  
**Operations Portal:** operations_admin, kyc_verification_officer, product_inspection_officer, dispute_refund_officer, appeals_officer  
**Moderation Portal:** content_moderator, moderator  
**Support Portal:** customer_support_lead, support_agent, gold_concierge, premium_concierge, retention_specialist, referral_director, retention_specialist  

**Legacy (backward compat only):** super, normal

## Account Entity Types
`INDIVIDUAL`, `COMPANY`, `GOVERNMENT`, `OTHER_LEGALLY_APPROVED_ENTITY`

## Geographic Scope (Admin only)
`scope_type`: national or regional  
`scope_region`: ALL or specific Ethiopian region  
`parent_admin_id`: hierarchical reporting chain
