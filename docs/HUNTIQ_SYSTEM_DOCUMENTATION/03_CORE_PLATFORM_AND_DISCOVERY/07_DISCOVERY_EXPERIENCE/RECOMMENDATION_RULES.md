# Recommendation Rules

**Document ID:** 03/07/RECOMMENDATION_RULES  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIAL

## Purpose

Recommendation rules define how HUNTIQ suggests listings to users beyond their explicit search queries. Good recommendations increase session engagement, lead initiation rates, and time-on-platform.

## Current Implementation

Rule-based recommendations are partially implemented. The current rules are:

### Rule 1: Same Category, Same Location
When viewing a listing, show other active listings in the same category and approximate location.

```sql
SELECT * FROM listings
WHERE category_id = :category_id
  AND location_id IN (SELECT id FROM locations WHERE path LIKE :location_path || '%')
  AND id != :current_listing_id
  AND status = 'active'
ORDER BY created_at DESC
LIMIT 8;
```

### Rule 2: Same Seller
When viewing a listing, show other active listings from the same seller.

```sql
SELECT * FROM listings
WHERE user_id = :seller_id
  AND id != :current_listing_id
  AND status = 'active'
ORDER BY created_at DESC
LIMIT 4;
```

### Rule 3: Home Page Featured Listings
The home page shows a curated set of recently published, tier-boosted listings. This is not personalized — all users see the same selection based on tier boost and recency.

## Missing Recommendation Capabilities

The following recommendation approaches are **NOT_IMPLEMENTED**:

**Collaborative filtering:** "Users who viewed this also viewed..." requires tracking user browsing sessions and computing co-view patterns. Requires significant data volume to work well.

**User history-based recommendations:** Surfacing listings relevant to a user's past searches and leads. Requires search history logging.

**Content-based filtering:** Finding listings semantically similar to viewed listings using AI embeddings. Requires vector embeddings and pgvector.

## Recommendation Diversity

**Status:** NOT_IMPLEMENTED — Current recommendations do not enforce diversity (they may show 8 very similar listings). Future recommendation logic should ensure variety in price range, seller, and sub-category.
