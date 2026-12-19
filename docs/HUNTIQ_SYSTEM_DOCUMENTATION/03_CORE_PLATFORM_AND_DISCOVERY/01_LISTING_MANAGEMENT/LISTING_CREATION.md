# Listing Creation

**Document ID:** 03/01/LISTING_CREATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED; authenticated create flow exists for sale, rent, and announce listings. Current frontend and production workflow are not end-to-end verified.

## Create Workflow

The seller submits a listing through the authenticated seller API. ProductHandler parses the request and ProductService applies type, price, text, image, location, category, tier, and link checks. The repository inserts a new listing with pending status and stores image URLs separately. Approval is a later administrative action; successful creation does not publish the listing.

The create request supports sale, rent, and announce. The seven classification-system codes categorize the taxonomy; they are not seven independent listing types.

## Main Required and Conditional Inputs

- Title and description must contain non-whitespace text. Their maximum lengths come from database settings with service-side caps.
- A selectable canonical category is required. It must be active, not archived, and outside any taxonomy-review subtree.
- Location is required through canonical/legacy location identifiers or resolvable region text.
- Sale requires positive price; rent requires rental price, duration value/unit, and available-from date; announce permits zero price.
- Images are required for sale/rent according to the configured minimum, but not for announce. A seller-tier maximum applies.

See LISTING_VALIDATION.md for the source-derived create checks. Category-specific attributes are accepted in the request, but this service path does not establish that every category's required attributes are enforced.

## Limits and Status Boundaries

The service checks active-listing entitlement, seller-tier restrictions, duplicate submissions, and external-link rules. It does not require that a listing fee was paid before insertion. Payment, moderation approval, and buyer-visible publication are distinct states and workflows.

No standalone draft-save path or automatic direct-publish path is documented by the source reviewed here. Creation persistence uses pending status.

## Source Anchors

- Route and handler: backend/cmd/api/routes.go and backend/internal/handler/product_handler.go
- Validation and create orchestration: backend/internal/service/product_service.go
- Persistence: backend/internal/repository/product_repo.go
- Request contract: backend/pkg/dto/product.go
- Frontend form: frontend/src/app/seller/product/new/page.tsx
