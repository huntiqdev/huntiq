# Cost and Usage Management

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/internal/ai/service.go`, `backend/internal/ai/types.go`, `backend/cmd/api/routes.go`, `backend/ai/script.py`

## Controls present in code

- Chat and translation share an IP keyed limiter of 30 requests per minute.
- Local classification rejects selected out-of-domain patterns without a Gemini call.
- The Python client sends at most four prior history entries to Gemini (`history[-4:]`).
- Gemini requests set `maxOutputTokens` to 1024 and use a per-attempt timeout of 8 seconds.
- The client attempts at most two unique model identifiers per request.
- `tokens_used` is copied from Gemini `usageMetadata.totalTokenCount` when returned. Local replies and error fallbacks report zero.

## What is not provided

`tokens_used` and `latency_ms` are response fields, not evidence of a stored usage ledger. No per-user budget, billing dashboard, time-series aggregation, or alerting pipeline was found in the reviewed AI path. A configured Gemini key and the associated provider costs have not been verified in a deployment.

The `conversation_policy` section in `policy.json` declares a four-turn bound and no permanent transcript retention. The four-entry limit is also applied directly in the Python client. The reviewed Go AI service does not store chat transcripts, but the caller supplies history on each request; frontend retention behavior is outside this backend finding.
