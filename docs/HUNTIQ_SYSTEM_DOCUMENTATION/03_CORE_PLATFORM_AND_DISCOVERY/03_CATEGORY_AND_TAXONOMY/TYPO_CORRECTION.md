# Typo Correction

**Document ID:** 03/03/TYPO_CORRECTION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Overview

Typo correction in search and category matching ensures that users find relevant results even when their query contains spelling errors, transliteration variations, or partial words. This is particularly important for HUNTIQ given the multilingual environment and mobile-keyboard input errors.

## Implementation Approach

HUNTIQ uses fuzzy text matching for search queries. The implementation is in `backend/pkg/search/text.go`.

The fuzzy matching uses:
- **Levenshtein distance:** Allows up to 2 character edit operations (insert, delete, substitute) for queries above a minimum length
- **Trigram similarity:** PostgreSQL's `pg_trgm` extension for similarity scoring
- **Prefix matching:** Partial words match against the beginning of category names and listing titles

## Fuzzy Search in PostgreSQL

The search repository (`backend/internal/repository/search_repo.go`) uses PostgreSQL's full-text search capabilities combined with trigram matching:

```sql
-- Enable fuzzy matching
SELECT * FROM listings
WHERE similarity(title, :query) > 0.3
   OR to_tsvector('english', title || ' ' || description) 
      @@ to_tsquery(:processed_query)
ORDER BY similarity(title, :query) DESC;
```

GIN indexes on the trigram columns are required for performance. See `09_DATA_AND_DATABASE_ARCHITECTURE/05_INDEXES_AND_QUERY_OPTIMIZATION.md`.

## Category Name Fuzzy Matching

When a user types in the category search box within the listing creation form, fuzzy matching is applied against:
- English category names
- Amharic category names (Ethiopic script trigrams)
- All configured synonyms and aliases

This allows a user typing "labtop" to find "Laptops & Computers" and "smarthphone" to find "Smartphones."

## Transliteration Tolerance

Amharic words can be transliterated into Latin characters in multiple ways (e.g., "selam" vs. "selem"). The search engine handles this through synonym expansion:
- Common Amharic-to-Latin transliterations are added as synonyms
- Searching in Latin characters can match Ethiopic-script category names via synonym linking

Fully automated transliteration normalization is a future enhancement.

## Query Pre-processing

Before a search query is executed:
1. Trim whitespace
2. Lowercase (for Latin script)
3. Remove special characters that are not part of Ethiopic script
4. Remove common filler words (stop words) for the query language
5. Apply stemming (for English: "running" → "run")

The pre-processing is in `backend/pkg/search/text.go`.
