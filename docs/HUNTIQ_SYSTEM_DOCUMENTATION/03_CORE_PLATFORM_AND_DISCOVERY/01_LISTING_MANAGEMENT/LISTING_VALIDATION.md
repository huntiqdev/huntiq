# Listing Validation

**Document ID:** 03/01/LISTING_VALIDATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED for the server-side checks described below; browser behavior is not verified here.

## Validation Authority

The listing form is not the validation authority. The current backend checks are in ProductService.CreateForSeller and the category/location repositories. A successful create stores the listing with status pending; it does not publish or approve it.

## Listing Type and Price

- Missing listing_type defaults to sale. Accepted create values are sale, rent, and announce.
- Sale requires a positive price.
- Rent requires a positive rental_price, duration value, one of hour/day/week/month/year, and available_from. If price is not positive, it is copied from rental_price.
- Announcements permit a zero or omitted price but reject negative prices.
- A supplied deposit_amount cannot be negative.

The code does not enforce the old documentation's universal ETB currency, negotiable-price, or configurable maximum-price rules.

## Text, Images, and Coordinates

- Title must contain non-whitespace text and cannot exceed the current database setting for maximum title length. The implementation does not enforce a five-character minimum.
- Description must contain at least one non-whitespace character. Its maximum is read from a database setting, capped at 20 characters for sale/rent listings; announcements use a minimum effective cap of 500 characters.
- A duplicate check compares seller, title, and price among non-rejected listings created in the previous 24 hours. A database error from this check does not block creation.
- Prohibited-title/description terms are checked by the product service.
- Sale and rent listings must meet the configured minimum image count; announcement listings skip that minimum. All listing types are limited by a seller-tier image limit.
- Image references must point to accepted upload paths or trusted CDN URLs. This create path does not verify the old claimed file size or image-format rules because it receives URLs, not file bytes.
- Latitude and longitude must pass coordinate-pair and global range validation. Coordinates are optional.

## Category and Location

- A category is required. The submitted hierarchy ID (or legacy category_id input) is resolved against the canonical category hierarchy when that repository is configured.
- A new listing category must exist, be active, not archived, not marked for review by itself or an ancestor, and be a selectable leaf.
- If classification_system_code is supplied, it must match the selected category.
- A parent category may be supplied as category_id alongside a hierarchy leaf; the service checks that the selected leaf is within that parent.
- A location is required through region text or a legacy/canonical location ID. Canonical IDs are validated against the offering-location policy; legacy text is resolved through the legacy location repository.

## Other Create-Time Rules

The service also checks active listing entitlement, seller-tier image and listing limits, buyer-tier access restrictions, and external-link rules. Sales and rentals with external links require Gold, Premium, or Ultra; announcements use a separate allowlist and sanitization path. These checks are separate from category attributes: this create flow accepts an attributes map but does not establish that every category-specific attribute is required or type-checked.

## Persistence and Review

The repository inserts new listings as pending and stores listing images separately. Admin review and any payment/fee workflow determine later state. The presence of a pending record does not establish payment, publication, or a buyer-visible listing.

## Source Anchors

- Backend: backend/internal/service/product_service.go, ProductService.CreateForSeller
- Category eligibility: backend/internal/repository/category_hierarchy_repo.go, ValidateListingCategory
- Location eligibility: backend/internal/repository/location_hierarchy_repo.go
- Persistence: backend/internal/repository/product_repo.go, sqlCreateProduct
- Request shape: backend/pkg/dto/product.go, CreateProductRequest
