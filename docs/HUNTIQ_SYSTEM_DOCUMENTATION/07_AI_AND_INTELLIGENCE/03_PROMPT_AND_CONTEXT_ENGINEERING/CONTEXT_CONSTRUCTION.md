# Context Construction

**Source:** `backend/internal/ai/service.go`, `backend/internal/ai/tools.go`, `backend/internal/ai/types.go`

## Context Assembly Flow

Context is assembled in Go before being sent to the Python engine. The `ProcessQuestion` method in `service.go` assembles the following:

### Product Context (`ListingCard[]`)

`ProductSearchTool.SearchListings()` queries the products table with these filters (all optional):
- `searchTerm` — full-text search string extracted from the user message
- `minPrice *float64` — lower price bound in ETB
- `maxPrice *float64` — upper price bound in ETB
- `listingType string` — `"sale"` or `"rent"`
- `condition string` — `"new"` or `"used"`
- `limit int` — always 6

Each `ListingCard` returned contains:
```go
type ListingCard struct {
    ID           int
    Title        string
    Price        float64
    Currency     string   // always "ETB"
    CategoryName string
    LocationName string
    Condition    string
    ListingType  string
    ImageURL     string   // optional
    ViewCount    int      // optional
}
```

The 6-item limit is a deliberate context budget choice: enough to show real availability without flooding the prompt token budget.

### Trend Context (string)

`TrendTool.GetTrendSummary()` runs aggregate SQL queries against:
- `search_analytics` table — top search terms in the last 7 days
- Product views and category popularity (from product and transaction tables)

Returns a human-readable English string. Example:
```
Top categories this week: Electronics (342 listings), Vehicles (218), Real Estate (189).
Popular searches: laptop, iphone, toyota vitz, 1 bedroom rent bole.
```

### Classification Context (`ClassifyResponse`)

The `ClassifyResponse` contributes search parameters to context:

| Field | Used For |
|-------|---------|
| `Path` | Determines whether to run product search (`PATH_SEARCH`) |
| `SearchTerm` | Product search query |
| `MinPrice` / `MaxPrice` | Price filter for product search |
| `ListingType` | `sale` or `rent` filter |
| `Condition` | `new` or `used` filter |
| `BrowseAll` | Whether to show all products when no specific term |
| `Language` | Language for response and browse label |
| `InstantReply` | Fallback text if Gemini fails |

### Browse URL Construction

After the response is assembled, the Go service builds a browse URL:

```go
var browseParams []string
if cleanSearch != "" {
    browseParams = append(browseParams, "search="+url.QueryEscape(cleanSearch))
}
if classifyRes.ListingType != "" {
    browseParams = append(browseParams, "type="+url.QueryEscape(classifyRes.ListingType))
}
// ... min_price, max_price, condition
if len(browseParams) > 0 {
    chatRes.BrowseURL = "/products?" + strings.Join(browseParams, "&")
}
```

This URL is scoped to the user's exact search context — it will not show unrelated products.

## Context Not Included

The following are intentionally excluded from context:

| Excluded | Reason |
|---------|--------|
| User identity / userID | Privacy; AI is stateless per request |
| User account history | Not implemented |
| Seller contact details | Privacy policy |
| Admin data or platform internals | Security boundary |
| Persistent chat transcripts | `retain_permanent_chat_transcripts: false` |
