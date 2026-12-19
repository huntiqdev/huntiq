# Related Listings

**Document ID:** 03/07/RELATED_LISTINGS  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** NOT_IMPLEMENTED as a listing-detail recommendation component

## Current state

The inspected product detail page does not implement the category/price/location-ranked related-listings carousel described in the earlier version. No dedicated related-listings route or repository query was found.

HUNTIQ does expose `GET /api/categories/:id/related`, which returns related categories from active `classification_relationships`. This supports category discovery and is not a list of recommended products. Product search also uses configured entity-to-category relationships to widen category visibility; this is a search filter behavior, not a detail-page recommendation feed.

## Future proposal

A related-listings component would need documented candidate rules, eligibility filters, sort order, category boundaries, and evidence that it is rendered on the product page. Until those pieces exist, no fixed result count, price range, layout, or ranking criteria are specified.

## Implementation references

- Related category endpoint: `backend/internal/handler/category_handler.go`
- Related category query: `backend/internal/repository/category_hierarchy_repo.go`
- Product detail page: `frontend/src/app/products/[id]/page.tsx`
- Search relationship behavior: `backend/internal/repository/product_repo.go`
