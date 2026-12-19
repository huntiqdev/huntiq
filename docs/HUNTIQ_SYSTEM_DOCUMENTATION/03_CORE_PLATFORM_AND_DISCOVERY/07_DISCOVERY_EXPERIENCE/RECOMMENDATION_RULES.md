# Recommendations and Discovery Ranking

**Document ID:** 03/07/RECOMMENDATION_RULES  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** UNVERIFIED as a personalized recommendation feature; source confirms listing search ranking and popular-category data, not the previously described recommendation queries.

## Verified Discovery Behavior

`GET /api/products` and `/api/products/search` accept sorting through `sort_by` (or compatibility parameter `sort`). The product repository implements newest, price ascending/descending, views, nearest, and default/trending-style ranking. Default ranking combines seller-tier ordering with engagement values (`view_count * 2 + contact_count * 5`) and recency; search results first compare title exact/prefix/substring matches. The `views` sort prioritizes view count. `nearest` uses coordinates when they are supplied.

These are list ordering rules, not personalized recommendations. The repository has a separate popular-categories query exposed through `GET /api/categories/popular`.

## Not Established by This Source Review

The inspected route set did not establish a listing-to-listing recommendation endpoint or the previously documented “same category/location,” “same seller,” or curated tier-boosted home feed contracts. Collaborative filtering, user-history personalization, and embedding-based similar-item recommendations also remain unverified. Frontend placements should be traced independently before describing them as active product behavior.

## Source Anchors

- Listing routes and accepted sort parameters: `backend/cmd/api/routes.go`, `backend/internal/handler/product_handler.go`
- Search/list ranking and query ordering: `backend/internal/repository/product_repo.go` (`ListApproved`)
- Popular category route: `backend/internal/handler/product_handler.go` (`PopularCategories`)
