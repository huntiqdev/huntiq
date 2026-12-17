# API Error Contracts

**Source:** `backend/internal/handler/`, `backend/cmd/api/routes.go`

## Error Envelope

Every error response uses the same JSON shape:

```json
{
  "success": false,
  "error": "human-readable message"
}
```

Successful responses use `"success": true` plus a domain-specific payload (`data`, `product`, `items`, `total`, etc.). The `error` string is always present on failure; nested error objects are not used.

## Status Code Contract

| Status | Meaning | Typical Producer |
|--------|---------|------------------|
| 200 | Success | All handlers |
| 201 | Resource created | Register/create handlers |
| 400 | Malformed body or failed validation | BodyParser failures, field checks |
| 401 | Missing/invalid authentication | `RequireAuth`, handlers reading `userID` locals |
| 403 | Role/permission/tier denied, or geo-block | `RequireRole`, `RequirePermission`, geo middleware |
| 404 | Resource not found | Detail endpoints; unmatched routes via Fiber 404 |
| 429 | Rate limit exceeded | Limiter middleware (messages per limiter family) |
| 500 | Internal failure | Service/repository errors surfaced by handlers |
| 503 | Maintenance mode | `RequireNoMaintenance` middleware |

## Handler Error Pattern

Handlers translate service errors to statuses and never leak stack traces or raw SQL errors:

```go
if err := c.BodyParser(&req); err != nil {
    return c.Status(400).JSON(fiber.Map{"success": false, "error": "invalid request body"})
}
result, err := h.svc.DoSomething(c.Context(), userID, req)
if err != nil {
    return c.Status(500).JSON(fiber.Map{"success": false, "error": err.Error()})
}
return c.JSON(fiber.Map{"success": true, "data": result})
```

Repository `pgx.ErrNoRows` is translated by the service/handler pair into 404 responses for detail lookups.

## AI Error Contract

The AI chat endpoint degrades gracefully rather than always returning 5xx:

- Out-of-domain input returns HTTP 200 with `is_out_of_domain: true` and a localized advisory `reply`; `tokens_used` is 0.
- Privacy-probing input returns HTTP 200 with `path: "PATH_ADVISORY"`.
- Gemini/Python failure with an available instant reply returns HTTP 200 with `fallback_used: true`.
- Only engine failure without any fallback, or an empty message (400), yields an error status.

See `07_AI_AND_INTELLIGENCE/02_GEMINI_INTEGRATION/REQUEST_AND_RESPONSE_FLOW.md`.

## Frontend Consumption Contract

The frontend reads `error` from failed responses and displays it (localized where translation keys exist). 401 responses clear auth state and redirect to login; 503 routes users to the maintenance page.
