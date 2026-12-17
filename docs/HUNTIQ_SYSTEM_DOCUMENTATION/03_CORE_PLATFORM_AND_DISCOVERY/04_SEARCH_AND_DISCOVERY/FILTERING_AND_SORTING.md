# Filtering and Sorting

**Document ID:** 03/04/FILTERING_AND_SORTING  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Filter Parameters

The search API (`GET /api/search`) accepts the following filter parameters:

| Parameter | Type | Description |
|---|---|---|
| `q` | string | Full-text search query |
| `category_id` | UUID | Filter to listings in this category and its descendants |
| `system_code` | string | Filter to one classification system (SYS_PROD, etc.) |
| `location_id` | UUID | Filter to listings in this location and sub-locations |
| `listing_type` | string | sell, rent, announce, job, service, etc. |
| `min_price` | decimal | Minimum price in ETB |
| `max_price` | decimal | Maximum price in ETB |
| `condition` | string | new, used, refurbished (SYS_PROD only) |
| `tier_min` | string | Minimum seller tier (normal, gold, premium, ultra) |
| `is_verified_seller` | bool | Only show listings from phone-verified sellers |
| `page` | int | Page number (default: 1) |
| `per_page` | int | Results per page (default: 20, max: 100) |

## Category Filter with Descendants

When filtering by `category_id`, the search includes all listings in the category's entire subtree (all descendants), not just direct children. This is implemented using the materialized path prefix match:

```sql
WHERE c.path LIKE (SELECT path FROM categories WHERE id = :category_id) || '%'
```

This allows a user searching in "Electronics" to see listings in "Smartphones," "Laptops," and all other sub-categories.

## Location Filter with Hierarchy

Similarly, `location_id` filter includes all sub-locations. A filter on "Addis Ababa region" includes all zones and woredas within Addis Ababa.

## Sort Orders

| Sort Option | Description |
|---|---|
| `relevance` (default) | Composite search relevance score |
| `newest` | Most recently published first |
| `price_asc` | Lowest price first |
| `price_desc` | Highest price first |
| `tier` | Higher membership tier sellers first |

## Attribute-Based Filtering

For category-specific attributes (e.g., vehicle make/model, number of bedrooms), attribute filters are supported as additional query parameters:

```
GET /api/search?category_id=:id&attr_make=Toyota&attr_year_min=2015
```

The attribute filter parameters are dynamically built based on the category's declared filterable attributes. Only attributes marked as `is_filterable = true` in the attribute definition are exposed as filter options.

**Handler:** `backend/internal/handler/attribute_handler.go`  
**Service:** `backend/internal/service/attribute_service.go`

## Filter Validation

Invalid filter values (non-existent category ID, negative price) are rejected with a `400 Bad Request` and a descriptive error message. The backend does not silently ignore invalid filters.

## Empty Results Handling

If the applied filters yield no results, the API returns a `200 OK` with an empty `results` array and a `total_count: 0`. The frontend displays a "No listings found" state with suggestions to broaden the search.
