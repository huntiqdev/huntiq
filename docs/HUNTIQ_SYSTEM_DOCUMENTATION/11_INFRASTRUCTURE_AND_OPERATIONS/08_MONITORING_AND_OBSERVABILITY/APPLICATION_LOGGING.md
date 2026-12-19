# Application Logging

**Pillar:** 11 — Infrastructure and Operations  
**Status:** PARTIALLY_IMPLEMENTED — selected events are logged; centralized structured request logging and production retention are unverified.  
**Sources:** `backend/cmd/api/main.go`, `backend/internal/`, `backend/internal/ai/python_process.go`, `backend/ai/script.py`

## Current Output

The Go application uses the standard `log` package for startup, configuration, background-worker, selected warning/error, and security events. The Python AI service uses Python's standard logging and writes diagnostic output to stderr. Container output capture and retention depend on the deployment platform and have not been verified.

This is not a complete audit stream. Some events are persisted in domain-specific database audit tables; logging alone is not evidence of durable audit retention. Selected security events are logged, including refresh-token reuse detection. Event coverage, masking, and retention must be assessed per code path; development-only OTP logging has separate behavior.

## Observability Limits

No general JSON request log schema, request/correlation ID middleware, or checked-in log aggregation/retention configuration was found. Rate-limiter responses are returned to clients, but no repository-wide limiter counter or operational alert is established. Some handler errors are logged by the Fiber error handler; this is not equivalent to tracing every request.

## Review Guidance

Before relying on logs for incident response, verify deployed collection, access controls, retention, time synchronization, redaction, and alert routing. Record concrete event coverage and avoid logging credentials, OTPs, tokens, or unnecessary personal data.
