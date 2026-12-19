# Organization and People Opportunities

**Document ID:** 04/10/ORGANIZATIONS_AND_PEOPLE  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** PARTIALLY_IMPLEMENTED

## Current state

HUNTIQ has organization-account records with owner/member roles and an organization review flow. Listings can be associated with an organization and categorized through the shared classification and listing system. These components allow organizational announcements and opportunity listings to use the same public listing and enquiry mechanisms.

The generic POST /api/orders enquiry flow can be used on eligible listings. It creates an order request for the listing owner; it does not provide a dedicated partnership, investment, volunteer, or co-founder workflow.

## Limits

The inspected code does not establish a public directory of individual professional profiles, people search, investor matching, volunteer placement, organization staff-based enquiry routing, or SYS_OPP-specific fees. A classification category is not evidence of a dedicated service workflow. LinkedIn matching and reusable professional profiles are not implemented.

Organization verification and membership details are documented in Pillar 02. Enquiry behavior is described in [Enquiries and Order Requests](../04_LEAD_GENERATION.md).

## Implementation references

- Organization routes and roles: backend/cmd/api/routes.go, backend/internal/service/organization_service.go
- Organization-linked listings: backend/internal/service/product_service.go
- Generic enquiry route and persistence: backend/internal/repository/seller_repo.go
