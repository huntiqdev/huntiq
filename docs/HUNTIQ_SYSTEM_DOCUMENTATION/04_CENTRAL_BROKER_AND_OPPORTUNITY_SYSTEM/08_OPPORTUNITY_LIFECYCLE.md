# Opportunity Lifecycle

**Document ID:** 04/08_OPPORTUNITY_LIFECYCLE  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Lifecycle Overview

An "opportunity" in HUNTIQ is any listing-to-lead flow, whether material (physical product, rental) or non-material (job, service, announcement). The lifecycle is consistent across all types with minor variations.

```mermaid
stateDiagram-v2
    [*] --> Open : listing reaches ACTIVE (approved)
    Open --> InProgress : buyer initiates lead<br/>(order_requests status pending)
    InProgress --> ContactPhase : seller accepts<br/>(contact info released)
    InProgress --> Rejected : seller declines
    InProgress --> Open : lead closes — opportunity still open<br/>(auto-expiry window unverified — see note)
    ContactPhase --> Completed : seller records transaction<br/>(commission trigger fires)
    Completed --> Closed : listing sold / rented / paused / expired
    Rejected --> Open
    Open --> Closed : listing expired (worker) or paused
    Closed --> [*]
```

Evidence note (status vocabulary): the persisted status field is `order_requests.status varchar(20)` with handler-driven transitions (`pending` default; accepted/declined/completed/cancelled per the order endpoints). The colloquial lifecycle labels above (Open, InProgress, ContactPhase) are documentation-level phase names, not database values. The "48-hour lead auto-expiry" and "commission locked at acceptance" claims in Stage 4 below are **unverified against source** — commission timing is applied at transaction-record time by trigger logic (migrations 037/060), and no expiry timer column was found on `order_requests`.

## Full Lifecycle Stages

### Stage 1: Opportunity Creation
The seller/provider creates a listing. The opportunity becomes "open" when the listing reaches ACTIVE status.

**Key events:**
- Listing published → opportunity is open and discoverable
- AI classification check passes
- Listing is indexed for search

### Stage 2: Discovery and Interest
Buyers discover the listing through search, browse, or recommendations. The opportunity is being exposed to the market.

**Key events:**
- Listing view events are recorded (view count)
- Buyer saves/favourites the listing (future feature)
- Zero leads yet — opportunity is "open but uncontacted"

### Stage 3: Lead Initiation
Buyer initiates a connection request. The opportunity becomes "in progress."

**Key events:**
- Lead created with status `pending`
- Seller notified via SMS
- Opportunity is "in negotiation"
- Buyer lead rate limit decremented

### Stage 4: Seller Response
The seller responds to the lead.

**Path A — Accepted:**
- Contact information exchanged
- Opportunity moves to "contact phase"
- Commission rate locked
- Both parties notified

**Path B — Rejected:**
- Lead closes as rejected
- Buyer can initiate new leads on other listings
- Opportunity remains open for other buyers

**Path C — Expired:**
- Seller did not respond within 48 hours
- Lead auto-expires
- Opportunity remains open

### Stage 5: Transaction (Off-Platform)
The buyer and seller interact off-platform (phone, in-person, delivery). HUNTIQ is not involved in this stage.

### Stage 6: Completion
Seller marks the lead as completed.

**Key events:**
- Lead status → `completed`
- Commission event recorded
- Transaction record created
- Listing may be marked as sold/rented

### Stage 7: Closed Opportunity
The listing is paused, expired, or sold. The opportunity is no longer generating new leads.

## Lifecycle Variations by System

| System | Key Difference |
|---|---|
| SYS_PROD (Buy/Sell) | Commission on sale; listing marked sold after completion |
| SYS_PROD (Rent) | Recurring listings; commission at acceptance |
| SYS_SRV | Service can generate multiple leads from same listing |
| SYS_EMP | Employer can accept multiple candidates from one listing |
| SYS_GIG | Similar to SYS_EMP |
| SYS_OPP | May have no commission (public information category) |
| SYS_PRM | Minimal lead flow; some have public contact |
