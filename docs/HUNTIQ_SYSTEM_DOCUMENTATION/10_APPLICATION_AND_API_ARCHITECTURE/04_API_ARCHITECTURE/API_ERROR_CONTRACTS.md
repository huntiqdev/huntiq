# API Error Contracts

**Pillar:** 10 — Application and API Architecture  
**Status:** PARTIALLY_STANDARDIZED — shared response helpers define an envelope, while handlers also return custom shapes and statuses.  
**Sources:** `backend/pkg/response/`, `backend/pkg/errors/`, `backend/internal/handler/`, `backend/cmd/api/main.go`

## Response Shape

Shared response helpers return success data in an envelope such as `{"success":true,"data":...}` and can return `error` plus a machine-readable `code`. Many handlers use these helpers. Other handlers write JSON directly, with route-specific fields such as `error_code`, `status`, or domain data. Do not assume every endpoint has one identical error body or success payload.

The API error handler logs unhandled Fiber errors and returns the status/error response for that path. Some handlers pass `err.Error()` into a response; callers must not assume all internal details are consistently redacted. Review error mapping at the specific endpoint, especially for database/provider failures.

## Common Statuses

| Status | Common use | Scope |
|---|---|---|
| 400 | Invalid body, field, or requested transition | Handler-specific validation. |
| 401 | Missing or invalid authentication on protected routes | Route middleware/handler. |
| 403 | Role, permission, scope, tier, CSRF, or geographic denial | The exact gate depends on the route. |
| 404 | Missing resource or unmatched route | Not every handler maps absence identically. |
| 429 | A route-family limiter is exceeded | Limiter response bodies differ by family. |
| 500 | Unhandled/internal operation failure | Body shape and disclosure depend on the handler. |
| 503/504 | Dependency unavailable or timed out on selected paths | AI handler maps some Python/provider failures explicitly. |

These are observed patterns, not an exhaustive contract. Treat the endpoint register and handler implementation as authoritative for a particular path.

## AI Error Behavior

When the Python AI service is running, locally handled out-of-domain/privacy paths can return an ordinary AI response without calling Gemini. Selected Gemini/model errors can produce fallback replies. If Python is unavailable, the chat handler returns service unavailable; fallback behavior does not make the missing subprocess operational. Translation validation and service errors use their own handler responses.
