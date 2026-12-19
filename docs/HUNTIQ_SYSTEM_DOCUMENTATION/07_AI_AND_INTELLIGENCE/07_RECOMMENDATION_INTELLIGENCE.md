# Conversational Listing Suggestions

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Status:** PARTIALLY_IMPLEMENTED; the assistant can retrieve current listings and aggregate discovery signals before generating conversational guidance. External Gemini availability and production credentials are not verified.

## Request Flow

`AIService.ProcessQuestion` first calls the local Python supervisor to classify the request and validate its domain. For an allowed search/browse intent, the Go service queries approved listings with the extracted term and filters (up to six results) and builds an aggregate trend summary from popular categories and search analytics. It sends the request, listing cards, trend summary, and conversation history to the Python chat process, which can call Gemini when configured.

If the Python/Gemini path fails and the classifier produced an instant reply, the Go service returns that fallback with the listing cards. This is a conversational assistant flow, not a personalized recommendation feed or a model retrained from marketplace activity.

## Trend Data

The Go `TrendTool` reads recent popular-category counts and popular search terms. It builds a text summary only when the repository queries return data. No fixed example counts are published here because those values depend on current database contents.

## Suggested Queries and Browse Links

The classifier returns suggested queries as part of its response. Browse links are formed from the current query and any extracted listing type, condition, or price bounds. The source does not establish that suggestions are personalized to a user's saved interests or history.

## Boundaries

- Listing cards come from the approved-listing repository query; generated advice should not be treated as a transaction, listing verification, or guaranteed inventory result.
- This path does not establish same-seller/same-location related-listing endpoints, collaborative filtering, saved-search alerts, or proactive broker matching.
- Gemini code and configuration are present, but external API reachability, credentials, model behavior, and current production usage remain unverified.

## Source Anchors

- Orchestration and fallbacks: `backend/internal/ai/service.go`
- Listing retrieval and aggregate trend queries: `backend/internal/ai/tools.go`
- Python/Gemini process configuration: `backend/internal/ai/python_process.go`, `backend/ai/script.py`
- Policy defaults: `backend/ai/policy.json`
