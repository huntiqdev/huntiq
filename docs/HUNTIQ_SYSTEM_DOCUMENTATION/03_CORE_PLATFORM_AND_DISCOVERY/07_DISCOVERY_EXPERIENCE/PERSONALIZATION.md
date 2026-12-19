# Personalized Discovery

**Document ID:** 03/07/PERSONALIZATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** NOT_IMPLEMENTED for a personalized feed

## Current state

The inspected product-listing API accepts explicit search, category, location, price, attribute, and sort filters. No user-interest profile or behavior-based personalized home-feed service was found. Search results are not documented as using a user's saved/viewed listings or inferred interests.

Product ranking and the conversational AI assistant are separate behaviors: search ordering can use listing/query data, while the AI assistant retrieves approved listing cards for the current question. Neither establishes an ongoing personalized recommendation feed.

## Future considerations

A future personalized feed would need an approved event model, user controls, consent and retention rules, ranking signals, and measurements showing that personalization improves discovery. No persistent interest fields, profile-scoring job, or opt-out workflow described in the earlier version was found.

## Implementation references

- Search filters and sort options: `backend/internal/handler/product_handler.go`, `backend/internal/repository/product_repo.go`
- Conversational AI retrieval: [Recommendation Intelligence](../../07_AI_AND_INTELLIGENCE/07_RECOMMENDATION_INTELLIGENCE.md)
