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

Handlers perform field-specific string, numeric, and enum checks where implemented. Validation rules differ by endpoint; this page does not claim universal limits for every user-submitted field.

**File upload validation:**
- Upload route currently passes a fixed 20 MB limit to the handler; the `MAX_UPLOAD_MB` config value is not wired into it.
- JPEG, PNG, and WebP signatures are checked from file bytes. The handler does not rely on a MIME allowlist supplied by the client.

## OTP Input Validation

OTP validation depends on the flow. Normal SMS OTPs are purpose-bound, compared against a stored hash, and checked for expiry, single use, and attempt limits by `DualOTPRepo`. Legacy email OTP paths use the legacy OTP crypto/repository implementation. Password recovery uses its own session, cooldown, expiry, and attempt policy. Do not describe every OTP as decrypted or as applying one global phone-block rule.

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
| Request body size limit | Implemented in Fiber config at 22 MiB |
| Unicode normalization before storage | ❌ Not implemented |
| Duplicate submission prevention (idempotency keys) | ❌ Not implemented for most endpoints |

## Admin Input Validation

Admin operations (product review, user ban, settings update) require the `RequirePermission` middleware check in addition to field-level validation. This ensures that even if validation is bypassed, the authorization layer blocks unauthorized operations.
