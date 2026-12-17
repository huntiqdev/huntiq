# Related Listings

**Document ID:** 03/07/RELATED_LISTINGS  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIAL

## Purpose

Related listings appear on a listing's detail page to give buyers alternatives to consider. This reduces bounce rate (users leaving without initiating any lead) and increases the chance of a successful match.

## Current Related Listings Logic

The related listings section on a listing detail page shows up to 8 listings selected by:

1. **Same category:** Other listings in the same leaf category
2. **Location proximity:** Listings in the same zone or region as the current listing
3. **Similar price range:** ±50% of the current listing's price
4. **Active status only:** Only active listings are shown

The query combines these filters with an OR for category and an AND for location:

```sql
SELECT l.* FROM listings l
WHERE l.category_id = :category_id  -- same category
  AND l.id != :listing_id           -- not the current listing
  AND l.status = 'active'
  AND l.price BETWEEN :min_price AND :max_price
ORDER BY 
  (CASE WHEN l.location_id = :location_id THEN 2 ELSE 1 END) DESC, -- same location first
  l.created_at DESC
LIMIT 8;
```

## Related Listings for SYS_EMP/SYS_GIG

For job and gig listings, related listings are other jobs in the same field:
- Same industry category
- Same city/region
- Similar experience requirements (if declared as attribute)

## Cross-Category Related Listings

**Status:** NOT_IMPLEMENTED — Cross-category related listings (e.g., showing phone case listings on a smartphone listing page) would require the semantic relationship graph described in `SEMANTIC_RELATIONSHIPS.md`. This is a future enhancement.

## Related Listings Display

Related listings are displayed as a horizontal scroll carousel on mobile and a 4-column grid on desktop. Each entry shows:
- Thumbnail image
- Title (truncated to 2 lines)
- Price
- Location (zone level)

## Performance

The related listings query uses existing indexes on `category_id`, `location_id`, `status`, `price`, and `created_at`. The query should be fast for typical category sizes. For very popular categories with thousands of listings, adding an index on the combined `(category_id, status, created_at)` improves performance.
