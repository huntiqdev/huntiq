# Search and Discovery
> Source-verified. 2026-12-10.

---

## Full-Text Search

**Column:** `products.search_vector` (tsvector)  
**Index:** GIN on `search_vector` (migration 040)  
**Extension:** `pg_trgm` (trigram), `unaccent` (accent-insensitive)

The `search_vector` column is maintained by a PostgreSQL trigger (`core_functions_and_triggers`, migration 037) that concatenates `title`, `description`, and category name into the tsvector on INSERT/UPDATE.

---

## Search Query Understanding

**Migration 039:** `query_understanding_functions.sql`  
PostgreSQL functions that:
- Parse user query into normalized search terms
- Handle Amharic, Oromo, Tigrinya characters
- Strip common noise words per language

---

## Product Search Endpoint

```
GET /api/products/search?q=...&category_id=...&type=sale|rent|announce&condition=...&min_price=...&max_price=...&region=...
GET /api/products          → paginated approved product list with all filters
```

**ProductFilter** fields (`pkg/dto`):
```go
Search       *string   // full-text search term
CategoryID   *int      // legacy category
CategoryHierarchyID *int // new taxonomy
LocationID   *int
Region       string
Zone         string
Subcity      string
Woreda       string
LocationHierarchyID *int
ListingType  *string
Condition    *string
MinPrice     *float64
MaxPrice     *float64
SellerID     *int
AccessTier   *string
Page         int
Limit        int
SortBy       string    // created_at, price, view_count
```

---

## AI-Assisted Search

**Endpoint:** `POST /api/ai/chat`

User types natural language → AI classifies intent → `ProductSearchTool.SearchListings()` queries DB → Gemini formats response with listings + browse URL.

Multi-token fallback: if `"samsung phone"` returns 0 results, splits to `"samsung"` and `"phone"` and retries.

---

## Category Intent Detection

**Endpoint:** `GET /api/categories/intent?q=...`  
Routes free-text into the most relevant classification system + category suggestion.

---

## Discovery Flow (Home Page)

```
User arrives at /
  ↓ Sees banner with location search bar
Step 1: Type location OR GPS → location confirmed
Step 2: Choose intent: Buy/Rent | Sell | Services | Browse all
  ↓ buildDiscoverySearchURL() → /products?region=...&type=...
  ↓ /products page loads with pre-filtered results
```

**File:** `frontend/src/lib/discovery-search.mjs`  
`buildDiscoverySearchURL({ query, location, categoryId, listingType })`

---

## Search Analytics

**Table:** `search_analytics`  
**Service:** `internal/repository/search_repo.go`

Logged per search:
- `LogSearch()` — query, result_count, category_id, filters, user_id, ip_address
- `LogClick()` — query, product_id, position, user_id

**Admin endpoints:**
- `GET /admin/search/popular` — top search terms
- `GET /admin/search/zero-results` — queries returning 0 results (product gap analysis)

---

## Location-First Discovery Philosophy

The home page and product listing page enforce location as the primary filter:
- Home page: location → intent → results (3-step funnel, location first)
- `/products` page: if no location in URL → shows location gate (LocationSelector before results)
- `hasDiscoveryLocation(searchParams)` → false if no location params → gate shown

This reduces irrelevant results and improves match quality for the Ethiopian market where listings are hyperlocal.

---

## Near-Me GPS Discovery

**Component:** `frontend/src/components/location/NearMeFindButton.tsx`

User taps "Near Me" → GPS coordinates → `reverseGeocode()` → auto-fills location → results filtered by proximity.

Radius options available for distance-based filtering.

---

## Trigram Indexes

**Migration 040:** Applied to `name_en/am/om/ti` on `category_hierarchy` and `location_hierarchy`.  
Enables fuzzy matching ("adisabeba" → "Addis Ababa").

---

## Multi-Language Search

The `search_vector` and category name indexes cover all 4 languages.  
`lang` parameter on search endpoints controls language of name display.  
`locale === 'or'` maps to `name_om` column (Oromo ISO 639-1 is `om`, not `or`).
