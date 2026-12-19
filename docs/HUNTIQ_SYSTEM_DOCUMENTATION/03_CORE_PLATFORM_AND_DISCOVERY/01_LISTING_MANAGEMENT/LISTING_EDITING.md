# Listing Editing

**Document ID:** 03/01/LISTING_EDITING  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED for seller-owned pending and rejected products; other listing states are not editable through this seller update path.

## Route and Eligibility

The seller edit route is `PUT /api/seller/products/:id`. It requires seller authentication, resolves the product by both product ID and seller ID, and accepts the pointer-based `UpdateProductRequest` for selected fields.

The service permits edits only when the product status is `pending` or `rejected`. Editing is blocked while listing-fee verification is pending. A successful repository update sets the product back to `pending` and clears prior admin notes, so the edited product returns to review.

## Validation and Side Effects

The service validates supplied title, price, description, image URLs/count, category eligibility, canonical location, coordinates, and rental fields as applicable. It also applies a deterministic prohibited-content check to the title and description. Category changes clear existing concept, placement, and canonical-entity links unless replacements are supplied.

Only fields accepted by the request DTO and update service can be changed. This endpoint does not provide a general admin-edit operation. The source reviewed here does not establish a listing revision-history feature or the claimed AI reclassification/moderation workflow.

## Source Anchors

- Route: `backend/cmd/api/routes.go` (`PUT /seller/products/:id`)
- Request DTO: `backend/pkg/dto/product.go`
- Handler: `backend/internal/handler/product_handler.go` (`SellerUpdate`)
- Validation and update rules: `backend/internal/service/product_service.go` (`UpdateForSeller`)
- Persisted status reset: `backend/internal/repository/product_repo.go` (`sqlUpdateProduct`)
