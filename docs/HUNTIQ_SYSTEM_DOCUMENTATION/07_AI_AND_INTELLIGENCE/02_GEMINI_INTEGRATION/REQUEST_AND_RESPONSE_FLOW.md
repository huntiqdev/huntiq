# Request and Response Flow

**Source:** `backend/internal/ai/service.go`, `backend/internal/ai/types.go`, `backend/internal/ai/python_process.go`

## End-to-End Request Flow

### Step 1: Frontend → Go API

The frontend sends a `POST /api/ai/chat` request:

```json
{
  "message": "Show me laptops under 50000 birr",
  "language": "en",
  "history": [
    {"role": "user", "parts": [{"text": "Hello"}]},
    {"role": "model", "parts": [{"text": "Hello! How can I help?"}]}
  ]
}
```

**Rate limit:** 30 requests/min/IP. The endpoint is CSRF-exempt.

### Step 2: Go → Python `/classify`

Go sends a `ClassifyRequest` to the Python engine:

```json
{
  "message": "Show me laptops under 50000 birr",
  "language": "en",
  "history": [...]
}
```

Python returns a `ClassifyResponse`:

```json
{
  "is_allowed": true,
  "intent": "MARKETPLACE_SEARCH",
  "path": "PATH_SEARCH",
  "language": "en",
  "search_term": "laptop",
  "max_price": 50000,
  "listing_type": "",
  "condition": "",
  "browse_all": false,
  "instant_reply": "",
  "suggested_queries": ["Lenovo ThinkPad used", "Dell laptop Addis Ababa"]
}
```

### Step 3: Go → PostgreSQL (Product Search)

Because `path == "PATH_SEARCH"` and `max_price` is populated, Go calls `ProductSearchTool.SearchListings("laptop", nil, 50000.0, "", "", 6)`. Returns up to 6 `ListingCard` objects from the live database.

### Step 4: Go → PostgreSQL (Trend Summary)

`TrendTool.GetTrendSummary()` runs an aggregate query and returns a string such as `"Top categories: Electronics, Vehicles, Real Estate. Popular searches: laptop, iPhone, Toyota Vitz."`.

### Step 5: Go → Python `/chat`

Go sends a `PythonChatRequest`:

```json
{
  "message": "Show me laptops under 50000 birr",
  "language": "en",
  "history": [...],
  "listings": [
    {"id": 142, "title": "Lenovo ThinkPad X1", "price": 48000, "currency": "ETB", ...},
    ...
  ],
  "trend_summary": "Top categories: Electronics...",
  "listing_type": "",
  "condition": "",
  "browse_all": false
}
```

Python augments the prompt with the listings and trend summary, then calls the Gemini API. It returns a `ChatResponse`.

### Step 6: Go Assembles Final Response

Go appends:
- `Listings` from step 3
- `BrowseURL` = `/products?search=laptop&max_price=50000`
- `BrowseLabel` = `"Browse more 'laptop' in marketplace"` (localized by `formatBrowseLabel`)
- `LatencyMs` = total elapsed time since step 1 start

### Final Response to Frontend

```json
{
  "reply": "Here are some laptops under 50,000 ETB available on HUNTIQ...",
  "language": "en",
  "intent": "MARKETPLACE_SEARCH",
  "path": "PATH_SEARCH",
  "is_out_of_domain": false,
  "fallback_used": false,
  "tokens_used": 312,
  "latency_ms": 1240,
  "suggested_queries": ["Lenovo ThinkPad used", "Dell laptop Addis Ababa"],
  "listings": [...],
  "browse_url": "/products?search=laptop&max_price=50000",
  "browse_label": "Browse more 'laptop' in marketplace"
}
```

## Out-of-Domain Fast Path

If `classifyRes.IsAllowed == false` (e.g., user asked to solve a physics equation):

```json
{
  "reply": "I am HUNTIQ AI, made by HUNTIQ. I assist exclusively with HUNTIQ marketplace listings...",
  "language": "en",
  "intent": "REJECTED",
  "path": "PATH_REJECTED",
  "is_out_of_domain": true,
  "fallback_used": false,
  "tokens_used": 0,
  "latency_ms": 12
}
```

No DB queries, no Gemini call. Total latency is typically under 20ms.

## Browse URL Query Parameters

| Parameter | Extracted from | Example |
|-----------|---------------|---------|
| `search` | `classifyRes.SearchTerm` | `laptop` |
| `type` | `classifyRes.ListingType` | `rent` |
| `condition` | `classifyRes.Condition` | `used` |
| `min_price` | `classifyRes.MinPrice` | `10000` |
| `max_price` | `classifyRes.MaxPrice` | `50000` |

The `formatBrowseLabel` function generates localized labels for the browse button in all 4 supported languages.
