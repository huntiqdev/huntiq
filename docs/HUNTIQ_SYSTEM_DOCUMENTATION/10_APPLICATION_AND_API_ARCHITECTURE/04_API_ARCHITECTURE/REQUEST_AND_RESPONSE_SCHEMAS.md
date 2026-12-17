# Request and Response Schemas

**Source:** `backend/internal/ai/types.go`, `backend/internal/handler/`, `backend/internal/models/`, `backend/cmd/api/routes.go`

Schemas below are the documented contracts observed in the backend's typed structs and handler payloads. The AI subsystem's structs in `internal/ai/types.go` are the most explicit contract in the codebase.

## AI Chat Contract

**Request** (`POST /api/ai/chat`):

```json
{
  "message": "string (required, non-empty after trim)",
  "language": "en|am|ti|or (optional hint; 'om' normalized to 'or')",
  "history": [
    { "role": "user",  "parts": [ { "text": "..." } ] },
    { "role": "model", "parts": [ { "text": "..." } ] }
  ]
}
```

History is bounded to 4 turns by policy (`max_history_turns`).

**Response**:

```json
{
  "reply": "string",
  "language": "en|am|ti|or",
  "intent": "string (e.g., MARKETPLACE_SEARCH, GREETING)",
  "path": "PATH_SEARCH | PATH_ADVISORY | PATH_REJECTED | PATH_INSTANT",
  "is_out_of_domain": false,
  "fallback_used": false,
  "tokens_used": 312,
  "latency_ms": 1240,
  "suggested_queries": ["...", "...", "..."],
  "listings": [ { "id": 142, "title": "...", "price": 48000, "currency": "ETB",
                  "category_name": "...", "location_name": "...", "condition": "used",
                  "listing_type": "sale", "image_url": "...", "view_count": 12 } ],
  "browse_url": "/products?search=laptop&max_price=50000",
  "browse_label": "Browse more 'laptop' in marketplace"
}
```

## AI Translate Contract

**Request** (`POST /api/ai/translate`): `{ "text": "string (required)", "from_lang": "optional" }`

**Response**: `{ "source_language": "am", "translations": { "en": "...", "ti": "...", "or": "..." }, "fallback": false }`

## AI Classification (Go→Python internal)

Internal-only `ClassifyResponse` consumed by the Go service (never exposed to browsers): `is_allowed`, `intent`, `path`, `language`, `search_term`, `min_price`, `max_price`, `listing_type`, `condition`, `browse_all`, `instant_reply`, `suggested_queries`, `reason`.

## Common Response Envelope

Success payloads use `"success": true` with a domain key (`data`, `items`, `product`, `products`, `plans`, `settings`, ...). Failures use `"success": false, "error": "message"`. Lists pair `items` with `total`.

## Enumerated Values Crossing the API Boundary

| Field | Values (from PostgreSQL enums, migration 001) |
|-------|------------------------------------------------|
| `condition` | `new`, `like_new`, `good`, `fair`, `poor` |
| `listing_type` | `sale`, `rent` |
| rental duration | `hour`, `day`, `week`, `month`, `year` |
| product status | `pending`, `approved`, `rejected`, `expired`, `sold` |
| order status | `pending`, `accepted`, `declined`, `completed`, `cancelled` |
| transaction status | `pending`, `completed`, `cancelled` |
| tier values | `normal`, `gold`, `premium` (ULTRA is workspace-scoped, not a tier enum) |

## Pagination and Filtering

Browse/search endpoints accept query parameters including `search`, `type`, `condition`, `min_price`, `max_price`, plus limit/offset pagination. The AI-generated `browse_url` values are constructed from exactly this parameter set (`search`, `type`, `condition`, `min_price`, `max_price`), confirming the shared filter vocabulary.

## Schema Authoritative Sources

Because no OpenAPI specification exists, the Go structs (`internal/models/`, handler request structs, `internal/ai/types.go`) and the PostgreSQL schema (Pillar 09) are the authoritative schema definitions. Frontend types in `frontend/src/` mirror these shapes.
