# Broker Matching

**Document ID:** 04/06_BROKER_MATCHING  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Matching Model

HUNTIQ uses a **pull model** for broker matching: buyers discover listings through search/browse and then initiate a connection. The platform does not proactively push sellers' listings to buyers based on AI matching.

A **push model** (AI-driven matching: "We found a buyer for your listing") is a future enhancement.

## Current Matching Mechanism

Matching happens through the discovery layer:
1. Buyer searches with keywords, filters, and location
2. Relevant listings are ranked by relevance score (see `SEARCH_RELEVANCE.md`)
3. Buyer views listings that match their intent
4. Buyer initiates a lead on the most relevant listing

The matching quality therefore depends entirely on:
- The accuracy of the seller's category, description, and location tagging
- The effectiveness of the search relevance algorithm
- The clarity of the buyer's search query

## AI-Assisted Matching (Partial)

The AI classification engine (`backend/internal/handler/classification_engine_handler.go`) improves matching indirectly by:
- Helping sellers categorize their listings correctly during creation
- Suggesting relevant categories for buyers during search
- Expanding search queries to find semantically related listings

## Matching Signals

| Signal | Source | Used for |
|---|---|---|
| Category match | Seller's category selection | Primary filter |
| Location match | Seller's location tag | Proximity filter |
| Price match | Seller's price | Range filter |
| Keyword match | FTS on title/description | Relevance ranking |
| Tier boost | Seller's membership tier | Rank boost |
| Recency | Listing creation date | Freshness boost |

## Future AI-Driven Push Matching

A future push matching system would:
1. When a buyer initiates a search with zero results, generate buyer intent profile
2. Store the intent profile as a "buyer request"
3. When a new listing is published that matches the saved request, notify the buyer
4. This would be a "saved search with alerts" feature

A more advanced version would proactively surface buyers to sellers when a new listing is posted (reverse matching), increasing lead velocity.

**Status:** NOT_IMPLEMENTED — requires a saved search / alert subscription system.
