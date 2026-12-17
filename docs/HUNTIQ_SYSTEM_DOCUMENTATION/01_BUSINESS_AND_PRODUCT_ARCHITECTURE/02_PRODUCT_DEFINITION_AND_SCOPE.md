# DOC-01-02 | Product Definition and Scope

**Document ID:** DOC-01-02 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/models/product.go`, `backend/cmd/api/routes.go`

## Listing Types

| Type | DB Value | Classification Systems | Description |
|------|----------|----------------------|-------------|
| Sale | `sale` | SYS_PROD (14 families) | Physical or digital goods for sale |
| Rent | `rent` | SYS_PRM (property) | Properties, vehicles, equipment for rent |
| Announce | `announce` | SYS_SRV, SYS_EMP, SYS_GIG, SYS_MED, SYS_OPP | Services, jobs, gigs, tenders, health, opportunities |

All three types share the same `products` table (68 columns).

## Product Statuses
`pending` → `approved` → `expired` or `sold` or `rejected`

## Product Conditions (Sale only)
`new`, `like_new`, `good`, `fair`, `poor`

## In Scope
- Physical goods listing and discovery
- Rental property and equipment listing
- Service announcements
- Job and employment opportunities
- Freelance/gig work listings
- Healthcare service listings
- Business opportunities and tenders
- Geographic search (location-first)
- 4-language support
- Tier-based access control

## Out of Scope (Not Implemented)
- Goods payment processing (only membership/fee payments via Telebirr)
- Delivery coordination
- Escrow services
- Real-time messaging between parties
- Review and rating submission
