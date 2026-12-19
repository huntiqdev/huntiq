# Search Term Matching

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/ai/script.py`, `backend/internal/ai/tools.go`, product repository search methods

## Query handling

Python removes selected request fillers, price expressions, condition and listing-type phrases, and punctuation from the message. It applies a small explicit typo/transliteration map for terms such as common phone, laptop, car, and brand spellings. This is heuristic normalization; it is not a general language model or universal transliteration service.

Go passes the extracted term and filters to `ProductSearchTool`, which asks the approved-product repository for results with a limit of six. If a multiword search returns none, it retries eligible individual words while preserving price, type, and condition filters.

## Scope and limits

This AI tool uses the repository's approved listing query. Its exact database matching behavior is defined by the product repository and database query, not by a separate embedding index in the AI package. No AI-specific vector embedding or Gemini query expansion was found.

The browse URL carries the extracted term and supported filters to `/products`. Query extraction may lose meaning or preserve the wrong token; returned cards should be treated as query results, not as proof that the AI understood every nuance.
