# Input Validation Security

**Source:** `backend/internal/handler/`, `backend/internal/middleware/`

## Validation Architecture

Input validation in HUNTIQ is performed at two levels:

1. **Handler-level validation** — each handler validates its specific request body against business rules
2. **Middleware-level validation** — common checks applied globally (auth, rate limiting, maintenance mode)

There is no central validation framework (e.g., no `go-playground/validator` library in `go.mod`). Validation is hand-written per handler.

## Common Validation Patterns

**Required field checks:**
```go
if req.Message == "" {
    return c.Status(400).JSON(fiber.Map{"error": "message is required"})
}
```

**String length limits:** Applied to user-submitted text fields (titles, descriptions, names) to prevent database overflow and DoS via large payloads.

**Numeric range validation:** Price fields validated as non-negative. Category IDs validated as positive integers.

**Enum validation:** Fields like `condition` and `listing_type` are validated against known values (`new`, `used`, `sale`, `rent`).

**File upload validation:**
- Maximum file size enforced by `MAX_UPLOAD_MB` configuration (default: 20 MB)
- MIME type validated against allowlist
- Magic byte validation to prevent type spoofing

## OTP Input Validation

OTP codes are validated before the AES decryption step:
- Format: numeric digits only
- Length: fixed expected length
- Expiry: timestamp comparison against stored expiry
- Attempt counting: excessive failures trigger phone blocking (migration `045_otp_security_and_phone_blocking.sql`)

## AI Input Validation

The AI endpoint validates input before forwarding to the classification pipeline:

```go
// In service.go
trimmed := strings.TrimSpace(req.Message)
if trimmed == "" {
    return nil, fmt.Errorf("question cannot be empty")
}
```

The classifier in Python additionally handles extremely long messages — they may pass validation but are truncated before Gemini to stay within token limits.

## Missing Validation Controls

| Control | Status |
|---------|--------|
| JSON schema validation (OpenAPI spec enforcement) | ❌ Not implemented |
| Request body size limit at middleware level | ⚠️ Relies on Fiber defaults |
| Unicode normalization before storage | ❌ Not implemented |
| Duplicate submission prevention (idempotency keys) | ❌ Not implemented for most endpoints |

## Admin Input Validation

Admin operations (product review, user ban, settings update) require the `RequirePermission` middleware check in addition to field-level validation. This ensures that even if validation is bypassed, the authorization layer blocks unauthorized operations.
