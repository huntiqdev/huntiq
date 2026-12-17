# DOC-01-06 | Stakeholders and Actors
**Document ID:** DOC-01-06 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Primary Actors

| Actor | Description | Account Type |
|-------|-------------|-------------|
| Seller | Lists physical goods for sale | `role=seller`, capability=seller |
| Buyer | Browses and contacts sellers | `role=seller`, capability=buyer |
| Landlord | Lists properties/equipment for rent | capability=landlord |
| Renter | Enquires on rental listings | capability=renter |
| Service Provider | Lists professional services | capability=service_provider |
| Advertiser | Posts job/gig/opportunity listings | capability=advertiser |
| Organization | Company or government account | `account_entity_type=COMPANY/GOVERNMENT` |
| Platform Owner | Full system control | `admin_role=platform_owner` |
| Operations Admin | Day-to-day marketplace management | `admin_role=operations_admin` |
| KYC Officer | Verifies seller identity documents | `admin_role=kyc_verification_officer` |
| Content Moderator | Reviews and approves/rejects listings | `admin_role=content_moderator` |
| Support Agent | Handles user enquiries | `admin_role=support_agent` |

## Indirect Stakeholders
- Ethiopian Government (ERCA tax compliance)
- Ethio Telecom (Telebirr payment provider)
- Fayda/NIDP (National ID verification)
- Google (Gemini AI)

## Actor-to-API Mapping
Marketplace actors: `/api/seller/*`, `/api/buyer/*`, `/api/products`, `/api/auth/*`  
Admin actors: `/api/admin/*` (gated by portal and permission)  
Ultra enterprise: `/api/ultra/workspaces/*`
