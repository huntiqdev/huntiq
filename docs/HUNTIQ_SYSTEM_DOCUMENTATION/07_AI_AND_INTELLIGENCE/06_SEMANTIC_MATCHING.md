# Semantic Matching

**Source:** `backend/internal/ai/tools.go`, `backend/internal/ai/service.go`, `backend/pkg/search/text.go`

## Search Term Extraction

The Python classifier extracts a `search_term` from the user's message. This term is then passed to `ProductSearchTool.SearchListings()` in Go, which queries the PostgreSQL products table.

The extraction logic in `script.py` strips away price expressions, condition words, listing type words, and social phrases, leaving the core commercial object the user is looking for. For example:

- "Show me used laptops under 50000 birr" → `search_term: "laptop"`, `max_price: 50000`, `condition: "used"`
- "ሁለት መኝታ ቤት ለኪራይ ቦሌ" → `search_term: "bedroom apartment"`, `listing_type: "rent"`, location signal `"bole"`
- "Find Toyota Vitz in good condition" → `search_term: "Toyota Vitz"`, `condition: "new"` or empty

## Database Search Execution

**File:** `backend/internal/ai/tools.go`

`ProductSearchTool.SearchListings()` runs a parameterized query against the products table. It applies:
- Full-text search on title and description (using PostgreSQL `to_tsvector` / `plainto_tsquery`)
- Price range filter (`price >= minPrice AND price <= maxPrice`)
- Listing type filter (`listing_type = $n`)
- Condition filter (`condition = $n`)
- Limit of 6 results

Results are ordered by a relevance score (combining text match quality and recency).

## Relationship to Platform Search

The AI search is a simplified subset of the full platform search capability. The full platform uses:
- Trigram indexes (`pg_trgm`) from migration `040_search_trigram_indexes.sql`
- Query understanding functions from migration `039_query_understanding_functions.sql`
- Announcement intelligence from migration `050_announcement_intelligence_and_contextual_search.sql`
- Universal entity intelligence from migration `043_universal_entity_intelligence_engine.sql`

The AI search uses a simpler query to keep response latency low and results predictable.

## Browse URL Generation

After search, the Go service builds a browse URL that replicates the AI's search context as platform URL parameters:

```go
browseParams = append(browseParams, "search="+url.QueryEscape(cleanSearch))
// + type, condition, min_price, max_price
chatRes.BrowseURL = "/products?" + strings.Join(browseParams, "&")
```

This allows users to continue browsing beyond the 6 AI-returned cards without re-entering their query.

## Multilingual Search Terms

The classifier extracts search terms from messages in all four supported languages. The extracted term may be in Amharic, Tigrinya, or Afaan Oromo. The database search is performed with this term as-is — PostgreSQL's full-text search handles Unicode.

However, the platform's current search index is primarily tuned for English search terms. Non-English search terms may return fewer results. Cross-language matching (Amharic query → English title) is not currently implemented.
