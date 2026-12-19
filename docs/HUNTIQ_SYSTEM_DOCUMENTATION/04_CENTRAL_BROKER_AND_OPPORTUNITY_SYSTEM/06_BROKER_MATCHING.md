# Broker Matching

**Document ID:** 04/06_BROKER_MATCHING  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** PARTIALLY_IMPLEMENTED; users can discover approved listings and initiate request workflows. Proactive broker matching is not established.

## Current User-Initiated Flow

The implemented discovery path is pull-based: a user browses or searches listings, opens a listing, and uses an available contact or request action. Product listing routes filter and rank approved listings; order/enquiry request creation is a separate operation. An enquiry or order request does not prove a completed sale, rental, or service delivery.

Product ordering uses concrete repository rules documented in [search relevance](../03_CORE_PLATFORM_AND_DISCOVERY/04_SEARCH_AND_DISCOVERY/SEARCH_RELEVANCE.md). Those ranking signals help users discover listings; they do not create a broker-to-buyer match record by themselves.

## AI and Classification Boundary

The classification API can classify listing input against the taxonomy and return suggested categories/subtypes. The source reviewed here does not establish that the product search endpoint expands buyer queries with the AI assistant, nor that the classifier automatically connects a buyer request to a seller. The conversational assistant can retrieve listing cards for a response; that remains a separate interaction described in [conversational listing suggestions](../07_AI_AND_INTELLIGENCE/07_RECOMMENDATION_INTELLIGENCE.md).

## Not Implemented or Unverified

No verified saved-search-to-new-listing notification, reverse buyer/seller matching, or automated lead assignment is established by the routes and services reviewed for this page. Any future matching workflow needs explicit user intent, notification consent, ownership, expiry, and audit rules.

## Source Anchors

- Public product search and seller listing routes: `backend/cmd/api/routes.go`
- Product query filters and ranking: `backend/internal/handler/product_handler.go`, `backend/internal/repository/product_repo.go`
- Classification endpoint: `backend/internal/handler/classification_engine_handler.go`
- Order/enquiry persistence: `backend/internal/repository/order_repo.go`
