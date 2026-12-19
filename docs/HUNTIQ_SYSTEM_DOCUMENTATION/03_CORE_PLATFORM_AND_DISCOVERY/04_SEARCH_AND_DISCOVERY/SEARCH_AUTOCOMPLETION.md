# Search Suggestions

**Document ID:** 03/04/SEARCH_AUTOCOMPLETION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED; category search exists, while general product-title autocomplete is not established by the current route source.

## Category Suggestions

GET /api/categories/search accepts q, lang, limit, and system_code. It searches taxonomy categories and returns category IDs, localized labels, classification system, hierarchy details, and breadcrumbs. IDs are integer category_hierarchy keys.

The route returns an empty data array when q is empty. Search execution is delegated to CategoryHierarchyService and CategoryHierarchyRepo; no fixed response-time target or cache-backed autocomplete dataset is guaranteed by this endpoint.

## Product Search

GET /api/products/search performs product search as part of the listing query endpoint. It searches listings and applies the query filters documented in FILTERING_AND_SORTING.md, but the inspected route does not define a separate suggestions response for matching listing titles.

## Not Established

This source review found no /api/search/autocomplete endpoint, no response contract with category/synonym/listing_term suggestion types, and no popular-search suggestion feed. A frontend suggestion box or category cache does not by itself establish those backend capabilities.

Source anchors: backend/cmd/api/routes.go, backend/internal/handler/category_handler.go, backend/internal/service/category_hierarchy_service.go, backend/internal/repository/category_hierarchy_repo.go, and backend/internal/handler/product_handler.go.
