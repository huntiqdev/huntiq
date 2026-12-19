# Search Semantics and Query Matching

**Document ID:** 03/04/SEMANTIC_SEARCH  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED

## Current search behavior

Product search is database-backed. `products.search_vector` is a generated PostgreSQL full-text vector using the `simple` configuration. The repository builds search conditions from full-text matching, synonym query terms, title/attribute substring matches, recognized brands, category descendants, and canonical entity aliases. Category-intent endpoints separately resolve category and entity candidates, including fuzzy suggestions.

This supports multilingual catalog terms and configured aliases, but it is not embedding-based semantic search. The inspected product search request path does not call Gemini to expand queries or choose a top-three category list. Conversational AI retrieval is documented separately in Pillar 07.

## Limits and status

- No vector embeddings or `pgvector` product-ranking flow was found.
- Search does not infer intent from every natural-language phrase; it applies the database predicates and matching helpers described above.
- The available sort/filter options and synonym mappings influence results, but do not constitute a personalized recommendation feed.
- Provider availability and query quality require runtime and data evaluation; this source review does not establish them.

## Implementation references

- Generated search vector: migration `027_products.sql`
- Product filters, synonyms and entity aliases: `backend/internal/repository/product_repo.go`
- Category intent resolution: `backend/internal/repository/category_hierarchy_repo.go`
- Search-term cleanup and synonyms: `backend/pkg/search/`
- Conversational AI retrieval: [Recommendation Intelligence](../../07_AI_AND_INTELLIGENCE/07_RECOMMENDATION_INTELLIGENCE.md)
