# Personalization

**Document ID:** 03/07/PERSONALIZATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** NOT_IMPLEMENTED

## Current State

HUNTIQ does not currently implement a personalized discovery experience. All logged-in users see the same search results, same home page, and same category browse results (with tier-based ranking being the only user-dependent factor).

## Planned Personalization Signals

When personalization is implemented, the following signals would be used:

1. **User's registered location:** Boost listings in the user's city/zone
2. **User's search history:** Track which queries the user submitted; use to infer interests
3. **User's viewed listings:** Categories and price ranges of recently viewed listings
4. **User's initiated leads:** Categories where the user has shown purchase intent
5. **User's saved/favourited listings:** Explicit preference signal
6. **Membership tier of the user:** Higher-tier users may see premium features earlier

## Proposed Personalization Architecture

### Session-Level Personalization
Using signals from the current session (search terms, viewed categories), apply lightweight boosting to results without requiring a persistent user history store.

This can be implemented client-side by passing recent category IDs as search context parameters.

### Profile-Based Personalization
Store a user's interest profile in their account record:
- `interest_categories`: top-N category IDs based on activity
- `preferred_location`: primary browse location
- `price_range_preference`: inferred from viewed listings

These fields would be computed by a background job that processes user activity logs.

### Personalized Home Feed
Instead of showing the same home page listings to all users, show:
- Listings in the user's preferred categories
- Listings in the user's location
- New listings in categories where the user has previously initiated leads

## Privacy Considerations

Personalization requires storing user activity data. This must be:
- Disclosed in the platform's privacy policy
- Opt-out available for users who prefer not to be tracked
- Subject to data retention limits (activity older than X months may not be used)

## Implementation Priority

Personalization is a Phase 3 feature. Phase 1 and 2 focus on core marketplace functionality. When traffic and user volume are sufficient to generate meaningful signal data, personalization becomes viable and valuable.
