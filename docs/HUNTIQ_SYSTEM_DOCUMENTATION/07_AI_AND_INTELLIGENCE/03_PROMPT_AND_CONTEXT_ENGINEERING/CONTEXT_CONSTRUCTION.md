# Context Construction

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/internal/ai/service.go`, `backend/internal/ai/tools.go`, `backend/internal/ai/types.go`, `backend/ai/script.py`

## Data passed to Python

For allowed requests, Go sends the message and caller supplied history. It runs product lookup when classification indicates a search/browse or filters are populated, returning up to six approved listing cards. A multiword query with no results may be retried token by token. Each card can contain ID, title, price in ETB, category, location, condition, listing type, image URL, and view count.

The Go service also calls `TrendTool.GetTrendSummary`. It asks for up to four categories whose listing and order counts are scored over the previous 30 days, and up to five rows from the `popular_searches` query. It formats whatever data those queries return. The popular-search query shown in the repository method has no time filter, and the AI tool code does not prove that a signal is anonymous.

## Prompt construction

Python builds a system instruction from hard-coded text, detected language, and the trend summary. It appends up to six listing cards to the user message when available. If a search has no cards, it adds a no-results instruction and advisory guidance. The provider receives at most the last four entries of supplied history.

## Boundaries

The reviewed Go AI flow does not add account identity, order history, or private seller contact fields to the AI request. It does pass public listing fields and aggregate search/category text. This finding concerns this AI request path; it is not a general statement about all platform storage or external provider retention.

The prompt asks the model to distinguish database results from estimates and avoid fabricated inventory. Those instructions guide generation but are not a deterministic output validator.
