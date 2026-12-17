# Search Autocompletion

**Document ID:** 03/04/SEARCH_AUTOCOMPLETION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Purpose

Search autocompletion provides instant suggestions as the user types, reducing search friction and guiding them toward relevant terms and categories. This is especially valuable for Ethiopic-script input, where typing is slower and errors are common.

## Autocomplete Sources

The autocomplete system draws from multiple sources:

1. **Category names** — matching categories from the 20,528-node taxonomy (all languages)
2. **Category synonyms** — matching alias terms that map to categories
3. **Popular searches** — frequently searched terms (future feature; requires search query logging)
4. **Listing titles** — matching words from active listing titles (prefix match on indexed terms)

## API Endpoint

**Endpoint:** `GET /api/search/autocomplete?q=:partial_query&lang=:language`  
**Handler:** `backend/internal/handler/search_handler.go`

Returns up to 10 suggestions per request. Each suggestion includes:
- `text` — the display text
- `type` — `category`, `synonym`, or `listing_term`
- `category_id` — if the suggestion maps to a specific category
- `system_code` — which classification system the category belongs to

## Response Format

```json
{
  "suggestions": [
    {
      "text": "Smartphones",
      "type": "category",
      "category_id": "uuid-of-smartphones-category",
      "system_code": "SYS_PROD"
    },
    {
      "text": "Smart TV",
      "type": "category",
      "category_id": "uuid-of-smart-tv-category",
      "system_code": "SYS_PROD"
    }
  ]
}
```

## Performance Requirements

Autocomplete must respond within 100ms to provide a smooth typing experience. This requires:
- Results served from cache (category tree is small enough to cache fully)
- Simple prefix index on category names and synonyms
- Maximum query complexity limited (no expensive full-text operations for autocomplete)

The category tree cache in `backend/internal/cache/cache.go` serves as the primary data source for category autocomplete, avoiding DB queries for most autocomplete requests.

## Multilingual Autocomplete

When `lang=am`, the autocomplete matches against Amharic category names and Amharic synonyms. When `lang=en`, it matches English names and synonyms. Mixed input (Latin and Ethiopic in the same query) is handled by running both language matching paths and merging results.

## Click-Through Behavior

When the user selects an autocomplete suggestion:
- If `type == "category"`: the search is filtered to that category's subtree
- If `type == "listing_term"`: a full text search is performed with the term
- The selection is logged (for future popular searches feature)
