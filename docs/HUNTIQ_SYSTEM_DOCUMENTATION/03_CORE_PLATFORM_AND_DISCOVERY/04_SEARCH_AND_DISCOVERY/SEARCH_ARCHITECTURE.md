# Search Architecture

**Document ID:** 03/04/SEARCH_ARCHITECTURE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Overview

HUNTIQ's search is built entirely on PostgreSQL's full-text search capabilities augmented by trigram matching. No external search engine (Elasticsearch, Meilisearch, Typesense) is used. This keeps the infrastructure simple but means search performance depends on PostgreSQL query optimization.

## Search Components

### Backend
- **Handler:** `backend/internal/handler/search_handler.go`
- **Repository:** `backend/internal/repository/search_repo.go`
- **Text utilities:** `backend/pkg/search/text.go`

### Frontend
- **Search entry points:** `frontend/src/app/find/page.tsx` (general search), `frontend/src/app/list/page.tsx` (listing browse)
- **Taxonomy integration:** `frontend/src/lib/taxonomy.ts`

## Search Query Flow

1. User submits a search query (text + optional filters).
2. Frontend posts to `GET /api/search?q=:query&category=:id&location=:id&...`.
3. Backend handler passes the query to the search repository.
4. Repository pre-processes the query (see `backend/pkg/search/text.go`).
5. Repository builds a parameterized SQL query combining:
   - Full-text search on `ts_vector` columns (title + description)
   - Trigram similarity for fuzzy matching
   - Filter conditions (category path, location, price range, listing_type)
   - Ranking factors (tier boost, recency, relevance score)
6. Query is executed against PostgreSQL.
7. Results are returned with pagination (default 20 per page).
8. Response is serialized and returned to the frontend.

## Full-Text Search (FTS)

PostgreSQL FTS is used through `tsvector` and `tsquery`:

- Each listing has a precomputed `search_vector` column of type `tsvector`
- The vector is populated from: title (weight A), description (weight B), category name (weight C), attributes (weight D)
- The vector is updated via a trigger whenever the listing is created or updated
- Queries use `@@` operator with `plainto_tsquery` or `websearch_to_tsquery`

## Multilingual FTS

PostgreSQL FTS dictionaries are language-specific. HUNTIQ requires:
- English dictionary for English queries
- Simple dictionary for Amharic, Oromo, and Tigrinya (no native language dictionaries available in PostgreSQL for these languages; simple tokenization is used)

The `search_vector` combines all language fields, so a search in any language will match content in that language's columns.

## Ranking

Results are ranked by a composite score:
1. `ts_rank` — full-text relevance score
2. `similarity` score from trigram matching
3. Tier boost — gold/premium/ultra listings get a multiplier
4. Recency factor — newer listings get a small boost
5. Location proximity — listings in the user's region are boosted

Final ranking: `rank = (0.6 * fts_rank + 0.2 * similarity + 0.1 * tier_boost + 0.1 * recency_factor)`

Weights are configurable.
