# Error Handling

**Pillar:** 10 — Application and API Architecture  
**Status:** PARTIALLY_DOCUMENTED — handlers map errors individually; a single universal response contract is not established.  
**Sources:** `backend/cmd/api/main.go`, `backend/internal/handler/`, `pkg/response/`

Handlers use shared response helpers for many success/error responses, but status codes and response shapes vary by endpoint. The Fiber global error handler maps framework errors and sanitizes selected internal errors; custom handlers may return their own fields and messages. Use endpoint-specific docs for request/response contracts.

The AI handler has explicit mappings for timeout, unavailable Python service, provider errors, and other failures. Python may instead return local `fallback_used: true` responses. Empty or malformed input may be rejected before calling the AI service.

Configuration loading and startup errors can stop initialization, while failure to start the Python AI supervisor is logged and API initialization continues. Panic recovery and error redaction should be checked in the actual app middleware; no claim of a uniform JSON contract or universal database-error sanitization is made here.
