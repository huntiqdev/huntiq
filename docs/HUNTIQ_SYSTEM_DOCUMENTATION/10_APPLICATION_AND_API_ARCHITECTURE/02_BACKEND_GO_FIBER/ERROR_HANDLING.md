# Error Handling

**Source:** `backend/internal/handler/`, `backend/cmd/api/routes.go`

## Error Response Format

All errors from the Go API return JSON:

```json
{
  "success": false,
  "error": "human-readable error message"
}
```

Successful responses return:
```json
{
  "success": true,
  "data": { ... }
}
```

Or for lists:
```json
{
  "success": true,
  "items": [ ... ],
  "total": 123
}
```

## HTTP Status Codes

| Scenario | HTTP Status |
|---------|------------|
| Successful creation | 201 |
| Successful read/update | 200 |
| Invalid request body | 400 |
| Missing/invalid auth | 401 |
| Insufficient permission | 403 |
| Resource not found | 404 |
| Rate limit exceeded | 429 |
| Internal server error | 500 |
| Service unavailable | 503 |

## Rate Limit Error Format

Rate limit errors use a consistent format:
```json
{
  "success": false,
  "error": "too many requests — please wait a minute and try again"
}
```

Specialized variants:
- Auth limiter: `"too many requests — please wait a minute and try again"`
- OTP limiter: `"too many OTP requests — please wait a minute"`
- Search limiter: `"search rate limit reached — please slow down"`
- AI limiter: `"Too many AI inquiries. Please wait a moment before asking again."`
- Upload limiter: `"upload limit reached — max 20 images per hour"`
- Referral limiter: `"too many referral code attempts — please wait a minute"`

## Error Propagation

```
Handler → Service → Repository

Repository: returns Go error (e.g., pgx.ErrNoRows)
Service: wraps or translates the error
Handler: maps to HTTP status code
```

Errors from the repository propagate up to the handler, which maps them to appropriate HTTP responses. The handler is responsible for not exposing internal database errors to clients.

## AI Error Handling

The AI endpoint has specific fallback handling:

```go
if err != nil {
    if classifyRes.InstantReply != "" {
        return fallbackResponse(classifyRes)  // graceful degradation
    }
    return c.Status(500).JSON(fiber.Map{"error": "AI service unavailable"})
}
```

This ensures that AI failures return a helpful response rather than a bare 500 error when possible.

## Config Fatal Errors

Startup-time configuration errors use `log.Fatal` which writes to stderr and calls `os.Exit(1)`. These are irrecoverable — missing secrets mean the application cannot start safely.

## Panic Recovery

Fiber includes built-in panic recovery middleware. Unhandled panics in handlers are caught and return HTTP 500, preventing server crashes from individual request errors.
