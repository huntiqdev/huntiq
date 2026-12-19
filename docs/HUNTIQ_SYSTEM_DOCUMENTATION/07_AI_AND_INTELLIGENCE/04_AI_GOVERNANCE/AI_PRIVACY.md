# AI Privacy

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/internal/ai/service.go`, `backend/internal/ai/types.go`, `backend/ai/script.py`, `backend/ai/policy.json`

## Data in the AI request path

The Go service sends the message, client supplied history, extracted filters, up to six listing cards, and a trend summary to Python. Listing cards may include title, price, category, location, condition, type, image URL, and view count. The reviewed AI service does not add account IDs, authentication credentials, order history, or seller contact details to that request.

The Python process does not connect directly to PostgreSQL. The Go layer obtains context through repositories. When configured, the user message, supplied history, listing context, and trend text are sent to Google's Gemini API. Provider retention and handling are outside this code review.

## Local privacy refusal

`RE_USER_PRIVACY` contains specific English and selected Ethiopic patterns for requests to list users or expose account details. A match is returned as a local privacy reply before the Go service performs listing or trend lookup. This is a narrow pattern check; it does not recognize every possible request for personal data. The `policy.json` privacy declarations do not expand that regex automatically.

## Retention and aggregate signals

No persistent chat transcript store was found in the reviewed Go AI path. The caller supplies history on requests, and this finding does not determine frontend retention or external Gemini retention.

The trend tool requests popular category and search aggregates. The source review does not establish anonymization, PII exclusion, or the observation period of those repository results. Those assurances in `policy.json` are declarations, not verified runtime guarantees.
