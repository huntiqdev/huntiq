# AI Monitoring and Evaluation

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/cmd/api/routes.go`, `backend/internal/ai/service.go`, `backend/internal/ai/python_process.go`, `backend/ai/script.py`

## Health check

`GET /api/ai/health` has no route authentication or AI rate limiter. The Go handler checks the Python process health endpoint and returns the result. Python `/health` reports service metadata. This checks process responsiveness; it does not test Gemini credentials, provider availability, or answer quality.

The supervisor also makes a startup health check with a 3-second context timeout after the Python process publishes its port. It logs a warning if that check fails.

## Returned diagnostics and logs

Chat responses include `latency_ms`, `tokens_used`, and `fallback_used`. These are returned to the request caller. The reviewed AI path contains lifecycle logs for Python startup/shutdown and provider errors, but no persisted usage ledger, time-series metrics, alerting pipeline, or evaluation dashboard was found.

No benchmark or human evaluation results for classification, language detection, answer accuracy, latency distribution, cost, or safety were found in the reviewed AI documentation and code.
