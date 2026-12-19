# Hallucination Prevention

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/ai/script.py`, `backend/internal/ai/service.go`, `backend/internal/ai/tools.go`

## Grounding inputs

For search or browse requests, Go can provide up to six approved listing cards. Python places those cards into the prompt. When a search returns no cards, Python adds instructions to say no matching listings were found and may provide general shopping advice. Go also supplies aggregate category and search summaries when repository data is available.

## Limits

The prompt tells Gemini not to invent listings, prices, seller contacts, or availability, and to separate database facts from estimates. The returned text is not checked against the database by a deterministic response validator. Generated advisory text, estimates, and trend interpretations can therefore still be wrong.

A listing card represents data returned by the repository at query time; it is not a guarantee that the listing remains available when the user acts. Trend counts and searches are aggregate signals, not verified sales or product quality measures.
