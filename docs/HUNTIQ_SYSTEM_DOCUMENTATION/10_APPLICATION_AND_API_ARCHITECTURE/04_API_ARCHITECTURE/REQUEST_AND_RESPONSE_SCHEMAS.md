# Request and Response Schemas

**Pillar:** 10 — Application and API Architecture  
**Status:** PARTIALLY_DOCUMENTED — typed AI contracts and shared response helpers exist; a complete generated OpenAPI contract was not found.  
**Sources:** `backend/internal/ai/types.go`, `backend/internal/handler/`, `backend/internal/models/`, `backend/pkg/response/`, migrations `001`–`078`

## AI Chat

`POST /api/ai/chat` accepts a `message` plus optional `language` and `history`. Each history message contains a role and text parts. The handler rejects malformed JSON and blank messages, trims and truncates the message to 2,000 characters, then invokes the AI service. The Python policy bounds retained conversation history; this service requires the Python process to be available.

When successful, the shared response envelope contains a `data` object based on `ChatResponse`, including reply, language, intent/path, out-of-domain and fallback flags, token/latency diagnostics, and optional suggestions/listings/browse fields. These diagnostics are response data, not evidence of persisted telemetry.

## AI Translation

`POST /api/ai/translate` accepts `text` and optional `from_lang`. Blank input is rejected. Success returns a response envelope with source-language, translations map, and a fallback flag. A fallback result must not be represented as a verified translation; provider/runtime behavior depends on the Python and Gemini path.

## Other API Domains

The response helper commonly wraps success values as `{"success":true,"data":...}` and errors as `success:false` with message/code fields. Direct handler responses can use different keys and envelope shapes. Request fields, status codes, and validation are endpoint-specific; use the route's handler and model rather than inferring all payloads from shared examples.

## Database Values and API Fields

Do not equate every API status string with a PostgreSQL enum. For example, the checked-in `order_requests.status` column is `varchar`, even though the baseline migration declares an `order_status` type. Product condition, product status, and listing type have separate database types; their values and later migration changes must be confirmed from the schema chain. Model fields may also be strings for values validated by application code.

Migrations describe intended schema evolution through 078; a live schema, full API schema generation, and contract-wide frontend parity check were not performed for this page.
