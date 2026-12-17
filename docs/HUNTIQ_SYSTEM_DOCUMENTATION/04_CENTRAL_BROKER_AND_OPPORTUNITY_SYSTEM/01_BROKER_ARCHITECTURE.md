# Broker Architecture

**Document ID:** 04/01_BROKER_ARCHITECTURE  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Architecture Principle

HUNTIQ's broker architecture is based on the principle of **controlled introduction**: the platform holds all direct contact information and releases it only after both parties have consented through the lead/acceptance flow.

This is not a passive information relay — the broker layer actively validates leads, enforces rate limits, checks fraud signals, and records every connection attempt for attribution and commission purposes.

## Core Components

### Lead Record
The fundamental unit of broker interaction. Created when a buyer initiates a connection request against a listing. Contains:
- `lead_id` — unique identifier
- `buyer_id` — the requesting user
- `seller_id` — the listing's owner
- `listing_id` — the listing being inquired about
- `status` — pending/accepted/rejected/completed/expired/disputed
- `created_at`, `responded_at`, `completed_at`
- `commission_rate` — rate locked at lead creation time
- `buyer_message` — optional initial message from the buyer

### Buyer Handler
`backend/internal/handler/buyer_handler.go` handles the buyer-side of lead creation and tracking.

### Seller Handler
`backend/internal/handler/seller_handler.go` handles the seller-side of lead response (accept/reject/complete).

## Broker Rules Engine

Before creating a lead, the broker rules engine checks:
1. The buyer is a verified user (phone_verified)
2. The listing is in ACTIVE status
3. The buyer has not already initiated a pending lead on the same listing
4. The buyer's daily lead rate limit has not been exceeded
5. No active fraud flags on the buyer's account
6. The listing's seller is not suspended

If any check fails: `400 Bad Request` or `403 Forbidden` with a specific reason code.

## Contact Information Protection

Seller contact details (phone number, personal email) are never returned in listing detail API responses. The API only returns:
- Display name
- Profile photo
- Membership tier badge
- Entity name (if applicable)
- General location (not full address)

Full contact details are only returned in the lead acceptance response, and only to the buyer whose lead was accepted.

## Commission Attribution

The broker architecture ensures every commission event is traceable to a specific lead, listing, buyer, and seller. The commission rate locked at lead creation prevents retrospective rate manipulation.

## Accountability Gaps

The broker system cannot verify that:
- A transaction actually occurred (sellers may mark things as complete without a real sale)
- Parties did not exchange contact off-platform before the lead was accepted

These are policy enforcement gaps. See `11_BROKER_ACCOUNTABILITY.md`.
