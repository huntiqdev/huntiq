# Government and Sector Information

**Document ID:** 04/10/GOVERNMENT_AND_SECTOR_INFORMATION  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** PARTIALLY_IMPLEMENTED; organization verification inputs and announcement listings exist. A dedicated tender, official-information, or government-badge workflow is not established by the inspected source.

## Organization Registration

The organization API accepts `GOVERNMENT` as an entity type. Registration requires publishing-authority evidence and an institutional email. The record begins in `SUBMITTED` state and can be marked verified or rejected through an admin review route that requires review notes.

This is an internal review state. The source does not integrate with a government registry or independently prove that an organization or publication is official. No special official-government badge flow was found in the inspected routes.

## Announcement Listings

The product model and API support `listing_type = 'announce'`. That type provides a general announcement path. The implementation does not establish automatic tender publication, government-to-business broker connections, a tender-specific lead fee, or an official-sector content channel. Treat those as business proposals requiring an approved workflow.

## Source Anchors

- Organization submission and review routes: `backend/cmd/api/routes.go`
- Government evidence and email requirements: `backend/internal/service/organization_service.go`
- Review status persistence: `backend/internal/repository/organization_repo.go`
- Announcement listing type: `backend/internal/models/product.go`, migration `077_three_pillars_enum_usage.sql`
