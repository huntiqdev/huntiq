# Browse Experience

**Document ID:** 03/07/BROWSE_EXPERIENCE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED; browse pages and product query routes exist. Complete browser behavior and performance are not verified here.

## Browse Entry Points

The frontend includes home, find, list, and rent pages, plus category selection through the category tree component. Product detail pages are separate from the list response. These page files establish route presence, not that every control or empty/error state works end to end.

## Listing Query and Filters

GET /api/products and GET /api/products/search return approved, available, unexpired listings with pagination. Their supported query parameters and ordering behavior are listed in FILTERING_AND_SORTING.md. The backend accepts sale, rent, and announce listing types; classification-system codes are taxonomy groupings, not listing types.

## Category and Location Navigation

The category tree endpoint returns a configurable-depth category tree and caches its serialized response through the configured cache abstraction. The source reviewed here does not establish equivalent cache behavior for all location selectors. Category IDs are integers from the canonical hierarchy.

## Evidence Limits

This page does not claim a rating system, universal featured placement ordering, exact card fields, or a tested mobile filter interaction. Those require a current frontend component and runtime review. Listing search latency and scalability have not been benchmarked; see SEARCH_PERFORMANCE.md.

Source anchors: frontend/src/app/find/, frontend/src/app/list/, frontend/src/app/rent/, frontend/src/components/category/, backend/internal/handler/product_handler.go, and backend/internal/handler/category_handler.go.
