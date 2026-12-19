# AI Failure Handling

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/internal/ai/service.go`, `backend/internal/ai/python_process.go`, `backend/ai/script.py`

## Python startup and process failures

The Go supervisor resolves a Python binary and script/policy paths, starts the process, and waits up to 10 seconds for the process to publish a port. `main.go` logs a warning and continues API initialization when `PythonSupervisor.Start()` fails. The checked-in `backend/Dockerfile` final image contains only the Go binary and Alpine runtime; it does not install Python or copy `backend/ai/script.py` and `policy.json`. Without external deployment additions, AI routes cannot complete classification, while other API routes can continue serving.

The supervisor does not implement a process restart loop. If Python becomes unavailable, classification/chat requests can fail until the process is restored or the Go service restarts. A failed `/classify` call has no classified instant reply to use.

## Gemini failures

The Python Gemini client requires a nonempty key for provider calls, tries at most two unique model candidates, and has an 8-second timeout per attempt. On allowed chat requests, Python returns local fallback text when generation fails. Social intents have local replies when no key is configured; if a key is present, those requests can still reach Gemini. Go also has a fallback to the classifier's instant reply if its Python `/chat` call itself fails and that reply exists; otherwise it returns an error to the handler.

For translation, provider errors and invalid JSON return the original text under all four output language keys with `fallback: true`.

## Other behavior

The Go Python HTTP client timeout is 25 seconds. The API limiter returns HTTP 429 after 30 AI requests per IP per minute. Out-of-domain and matched privacy requests are local classified replies, not provider failures. Empty chat messages are rejected by the Go service.

The actual HTTP status presented to a caller for service failures is determined by the AI handler; local Python fallback responses are returned as successful Python responses and marked with `fallback_used: true`.
