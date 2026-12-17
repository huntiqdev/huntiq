# Search Relevance

**Document ID:** 03/04/SEARCH_RELEVANCE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Relevance Scoring

HUNTIQ's search relevance combines multiple signals into a composite score for each result. The goal is to surface listings that are most likely to satisfy the user's intent.

## Scoring Components

### 1. Text Relevance (60% weight)
Full-text relevance score from PostgreSQL's `ts_rank_cd()` function. This measures how well the listing's indexed content matches the query, considering:
- Term frequency in the document
- Term weight (title > description > category > attributes)
- Document normalization (longer documents don't automatically rank higher)

### 2. Trigram Similarity (15% weight)
Similarity score between the query and the listing title using PostgreSQL's `similarity()` function. High similarity indicates an exact or near-exact title match.

### 3. Membership Tier Boost (10% weight)
Higher membership tier sellers receive a relevance boost:
- Normal: multiplier 1.0
- Gold: multiplier 1.1
- Premium: multiplier 1.2
- Ultra: multiplier 1.3

This boost rewards investment in the platform and incentivizes membership upgrades.

### 4. Recency Factor (10% weight)
Newer listings receive a small recency bonus. This prevents old but very specific listings from dominating results for a long time.

Formula: `recency_score = 1 / (1 + days_since_published * 0.01)`

### 5. Location Proximity (5% weight)
If the user has a known location (from their profile or the search filter), listings in the same region receive a small boost.

## Final Score Formula

```
final_score = 0.60 * text_relevance
            + 0.15 * trigram_similarity
            + 0.10 * tier_boost
            + 0.10 * recency_factor
            + 0.05 * location_proximity
```

Weights are configurable. The 60/15/10/10/5 split prioritizes text relevance while giving meaningful signals to tier and freshness.

## Rank Override for Featured Listings

Premium and ultra members can pay for featured placement (through the banner system). Featured listings are pinned to the top of relevant search results with a "Featured" badge. They appear above organic results and are excluded from organic scoring.

## Relevance Tuning

Relevance weights should be reviewed based on:
- Click-through rate by result position (organic results getting click-through indicates good ranking)
- Zero-result rate trends (indicates gaps in coverage or indexing)
- User feedback / reported irrelevant results

Admin analytics provide a view of search performance metrics.
