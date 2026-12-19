# Request and Response Flow

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/internal/ai/service.go`, `backend/internal/ai/types.go`, `backend/internal/ai/python_process.go`, `backend/ai/script.py`

## Chat flow

1. The Go handler receives `message`, optional `language`, and caller supplied `history` at `POST /api/ai/chat`.
2. Go calls Python `/classify`. The Python `DomainValidator` applies local patterns and heuristics and returns intent, language, search parameters, suggested queries, and optionally an instant reply.
3. Rejected requests return immediately. A `USER_PRIVACY_PROTECTION` intent with an instant reply also returns before database lookup.
4. For search, browse, or populated filters, Go queries approved listings with a maximum of six cards. A multiword search with no results can retry individual tokens. Go then builds an aggregate summary from popular category and search repository methods.
5. Go sends the original message, client history, listing cards, trend summary, and extracted listing filters to Python `/chat`.
6. Python repeats local validation. It can return a deterministic social reply when the Gemini key is absent; otherwise it builds a prompt and attempts Gemini. On provider failure it returns a local fallback response.
7. Go attaches the listing cards, elapsed time, and a `/products` browse URL derived from extracted search, type, condition, and price filters.

## Response details

The Go response includes a reply and may include intent, path, `fallback_used`, `tokens_used`, `latency_ms`, suggested queries, listing cards, and a browse link. `latency_ms` measures the Go service's elapsed request processing time. It is returned to the caller; no persistence or user-visible display is implied.

## Translation flow

`POST /api/ai/translate` sends text to Python `/translate`, which asks Gemini for English, Amharic, Afaan Oromo, and Tigrinya JSON. If the provider call fails or output cannot be parsed, the endpoint returns the input text for all four language keys with `fallback: true`. A successful JSON parse is reported with `fallback: false`; that flag does not measure translation quality.
