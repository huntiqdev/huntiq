# Broker Architecture

**Document ID:** 04/01_BROKER_ARCHITECTURE  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Architecture Principle

HUNTIQ's broker architecture is based on the principle of **controlled introduction**: the platform holds all direct contact information and releases it only after both parties have consented through the lead/acceptance flow.

This is not a passive information relay — the broker layer actively validates leads, enforces rate limits, checks fraud signals, and records every connection attempt for attribution and commission purposes.

```mermaid
flowchart LR
  B["Buyer (verified phone)"] --> REQ["Connection request<br/>POST /api/orders (publicLimiter)"]
  REQ --> RULES["Broker rules engine<br/>verified buyer · listing ACTIVE · no duplicate pending lead<br/>daily lead limit · no fraud flags · seller not suspended"]
  RULES -->|pass| REC["order_requests row (status pending)<br/>buyer contact payload withheld"]
  RULES -->|fail| REJ["Rejected — buyer notified"]
  REC --> NOTIF["Seller notified"]
  NOTIF --> ACC["Seller accepts<br/>PUT /api/seller/orders/:id"]
  NOTIF --> DEC["Seller declines"]
  ACC --> CONTACT["Contact information released<br/>(controlled introduction)"]
  ACC --> TX["Transaction recorded<br/>POST /api/transactions → commission trigger"]
  TX --> COMP["Completion recorded<br/>listing may become sold/rented"]
  DEC --> OPEN["Opportunity remains open to other buyers"]
```

## Core Components

### Lead/Connection Record (persisted shape: `order_requests`)

The fundamental unit of broker interaction. Created when a buyer initiates a connection request against a listing. **Storage note (verified):** there is no separate `leads` table; the persisted record is an `order_requests` row with these columns (`backend/internal/database/migrations/022_order_requests.sql`):

- `id` — primary key
- `product_id`, `seller_id` — listing and listing owner (NOT NULL)
- `buyer_name`, `buyer_phone`, `buyer_email`, `buyer_message`, `message` — buyer-side contact payload held by the broker layer until seller acceptance
- `offer_price` — optional buyer offer
- `status` — `varchar(20)`, default `pending`, NOT NULL (handler-driven transitions)
- `seller_note`, `buyer_tier_at_order` — seller response and tier snapshot
- `created_at`, `updated_at`
- Indexes: `buyer_phone`; `product_id`; `(seller_id, status)`

Unverified legacy vocabulary (kept flagged, not asserted as schema): earlier drafts described `lead_id`, `responded_at`, `completed_at`, per-lead `commission_rate`, and `expired`/`disputed` status values; no such columns or status CHECK set were found in migrations. Commission rate is applied at transaction-record time by trigger logic (default `0.05`, sourced from `platform_settings`) — see migrations `037_core_functions_and_triggers.sql` and `060_solid_polymorphic_schema_consolidation.sql`, and Pillar 05 commission documents.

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
