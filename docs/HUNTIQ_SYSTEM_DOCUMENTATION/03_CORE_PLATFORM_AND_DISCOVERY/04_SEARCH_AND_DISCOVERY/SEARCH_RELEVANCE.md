# Search Ordering and Relevance

**Document ID:** 03/04/SEARCH_RELEVANCE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED in ProductRepo ordering branches; relevance quality and user impact are UNVERIFIED.

## Search Query Matching

Text search combines search_vector predicates with title and attribute text, detected-brand matches, category descendants resolved from terms, and canonical-entity aliases. Query cleanup and synonym expansion are handled by the search package. These matches determine which products qualify; the repository does not compute the former fixed 60/15/10/10/5 score.

## Current Ordering

- For text search, exact title matches sort ahead of title-prefix matches, then title-substring matches, followed by other matches. Seller tier, view/contact engagement, and creation time break ties.
- With no explicit sort and no search, the default ordering uses seller tier, engagement (view count weighted by 2 and contact count by 5), then creation time.
- trending and popular currently use that same default branch.
- views and most_viewed order by view count, then seller tier and creation time.
- price_asc and price_desc use rental_price when present for rental listings.
- nearest uses supplied coordinates when both are valid. If coordinates are unavailable, it falls back to the default tier/engagement ordering.
- Coordinates supplied with no explicit sort and no text search cause nearest-first ordering.

Featured/banner placement is not used as a pinned search-order override in this query. The source does not establish performance targets, configurable relevance weights, or an analytics-backed tuning loop.

Source anchor: backend/internal/repository/product_repo.go, ProductRepo.ListApproved.
