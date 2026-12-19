# Search Indexing

**Document ID:** 03/04/SEARCH_INDEXING  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED in checked-in schema and product query code; deployed index state is UNVERIFIED.

## Product Search Vector

The products table has a search_vector tsvector column. Migration 049 defines a trigger that rebuilds it on product insert/update using the simple text-search configuration:

- Weight A: title
- Weight B: subcategory, item, custom model name, and listing type
- Weight C: description, localized labels for the selected category, and flattened attribute values

The product repository searches the vector with PostgreSQL query functions and also includes title, attribute, category-descendant, brand, and canonical-entity alias matches. Exact query behavior is in backend/internal/repository/product_repo.go.

## Indexes

Migration 027 defines a GIN index on search_vector and indexes on selected product filters. Migration 040 defines partial GIN trigram indexes for approved product titles and descriptions. These are checked-in definitions; PostgreSQL may choose a different query plan, and the live indexes were not queried.

## Boundaries

The current vector definition does not use the old four-weight formula or category-name table assumed by this document. Search results are filtered to approved, available, unexpired listings from active sellers by the product query path. No external search service, fixed ranking formula, latency guarantee, or live index rebuild status is asserted.

Source anchors: migrations 027, 040, and 049; backend/internal/handler/product_handler.go; backend/internal/repository/product_repo.go.
