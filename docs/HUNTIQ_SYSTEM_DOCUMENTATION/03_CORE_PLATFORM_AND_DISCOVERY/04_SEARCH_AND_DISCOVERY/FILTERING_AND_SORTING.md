# Filtering and Sorting

**Document ID:** 03/04/FILTERING_AND_SORTING  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED in the registered product-list handlers; runtime and browser behavior are not verified by this page.

## Endpoints and Result Scope

Both GET /api/products and GET /api/products/search use ProductHandler.List. They return approved, available, unexpired listings from active sellers. Pagination metadata reports total_matching, returned_count, page, and limit. An empty match is represented by an empty product list and a zero matching count.

## Accepted Query Parameters

| Parameter | Behavior |
|---|---|
| category_id, category_hierarchy_id | Integer category ID. If either is supplied, the other is populated as an alias when absent. Descendants are included by default; include_descendants=false or 0 disables them. |
| min_price, max_price | Numeric bounds; for rental listings the comparison uses rental_price when present, otherwise price. |
| location_id, location_hierarchy_id | Integer legacy location ID or canonical location hierarchy ID. The canonical filter includes descendants. |
| region, zone, subcity, woreda, kebele | Text location filters. Kebele is applied independently; among woreda/subcity/zone/region, the handler selects the first present in that precedence order. |
| search | Search text truncated to 200 characters, then conversational search cleanup is applied. |
| condition | Only new and used are accepted. The repository treats used as any condition other than new. |
| subcategory, item | Text filters, each truncated to 100 characters. |
| listing_type, type | sale, rent, or announce. The alias buy is normalized to sale. listing_type takes precedence over type. |
| sort_by, sort | trending, popular, views, most_viewed, price_asc, price_desc, newest, or nearest. sort_by takes precedence. |
| lat, lng | Coordinates accepted only within global latitude and longitude ranges. |
| max_distance | Positive numeric radius in kilometers. It filters only when valid lat, lng, and max_distance are all present, and only coordinate-tagged listings match. |
| page, limit | Defaults to page 1 and limit 20. Page is clamped to at least 1; limit is capped at 100. |
| seller_tier | Accepted as a string filter by the handler; repository filtering currently recognizes normal, gold, premium, and gold,premium. |

The handler does not expose the older documented system_code, tier_min, is_verified_seller, per_page, or attr_* query contract.

## Category and Location Matching

Category filtering uses the database descendant function for canonical hierarchy IDs and also supports legacy product category IDs. Location hierarchy filtering uses get_location_descendants. Coordinate radius filtering is independent of the location tree: a listing without latitude and longitude does not match a radius query. There is no default search radius.

## Ordering

- price_asc and price_desc use rental price for rentals when available, otherwise listing price.
- newest orders by creation time.
- views and most_viewed order by view count, then seller tier and creation time.
- nearest uses distance when both query coordinates exist; listings without coordinates sort after located listings.
- trending and popular currently share the repository's default ranking, which uses seller tier, engagement counts, and creation time. Search results first rank title matches, then apply those additional signals.
- With coordinates and no explicit sort or search, the default ranking places located nearby listings first.

These are repository ordering rules, not a relevance or popularity service-level guarantee.

## Validation and Evidence Limits

Malformed category and location IDs, and malformed numeric price bounds, return a bad request. Several optional values that are not recognized (for example an unsupported condition or sort option) are ignored rather than rejected. The route and handler source establish the query contract; no end-to-end search run is recorded here.

Source anchors: backend/cmd/api/routes.go, backend/internal/handler/product_handler.go, backend/internal/repository/product_repo.go, and backend/pkg/dto/product.go.
