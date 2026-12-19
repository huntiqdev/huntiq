# Search Architecture

**Document ID:** 03/04/SEARCH_ARCHITECTURE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED for product search and category search routes; relevance quality and production performance are UNVERIFIED.

## Product Search Flow

GET /api/products and GET /api/products/search share ProductHandler.List. The handler parses search and listing filters, applies conversational query cleanup, requests counts and results from ProductService, and returns paginated metadata. ProductRepo builds parameterized PostgreSQL filters and search conditions. The result scope is approved, available, unexpired listings from active sellers.

Search can match PostgreSQL search_vector, title text, attribute text, category descendants resolved from terms, and canonical-entity aliases. A brand extractor and multilingual synonym query helper also contribute when applicable. Matching, ranking, and supported filters are implementation details in ProductRepo and are documented in FILTERING_AND_SORTING.md.

The repository uses PostgreSQL; this source path does not use an external search engine. Search analytics are queued non-blockingly from the first page of text searches when the logger is wired. Queue saturation can drop an analytics event without blocking the response.

## Category Search

GET /api/categories/search is a separate taxonomy search endpoint. It accepts q, lang, limit, and system_code and returns category matches with hierarchy/breadcrumb data. This is not a product-title autocomplete endpoint.

## Search Data and Evidence

Search-vector columns, synonym/alias support, and supporting indexes are defined across the database migrations. The presence of these schema objects does not establish query quality, index selection, latency, or result relevance in a deployed database. No numeric ranking weights or response-time guarantee is asserted here.

## Source Anchors

- Routes: backend/cmd/api/routes.go
- Product query handling: backend/internal/handler/product_handler.go
- Product filtering/search SQL: backend/internal/repository/product_repo.go
- Text processing: backend/pkg/search/
- Category search: backend/internal/handler/category_handler.go and backend/internal/repository/category_hierarchy_repo.go
