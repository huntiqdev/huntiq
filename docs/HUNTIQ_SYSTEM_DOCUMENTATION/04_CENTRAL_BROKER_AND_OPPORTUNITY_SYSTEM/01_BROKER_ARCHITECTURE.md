# Broker and Enquiry Architecture

**Document ID:** DOC-04-01  
**Pillar:** 04 — Central Broker and Opportunity System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Current flow

```mermaid
flowchart LR
    U["Buyer or renter"] -->|"POST /api/orders"| API["Order request handler"]
    API --> SVC["Seller service validation"]
    SVC --> DB[("order_requests")]
    DB --> OWN["Listing owner reviews request"]
    OWN -->|"PUT /api/seller/orders/:id"| STATE["Order status updated"]
    STATE --> INFO["Enquiry workflow only"]
    SELLER["Seller reports an agreement"] -->|"POST /api/transactions"| REPORT[("transactions: pending, unverified report")]
    REPORT --> BOUNDARY["No sale, settlement, fee, or payout is verified"]
```

The public order route supports optional authentication. When authenticated, the service replaces client-supplied buyer identity fields with the account profile; unauthenticated requests must provide a valid buyer name and phone. The service also validates the listing, buyer tier eligibility, self-ordering constraints, and available seller/buyer rules implemented in that path. See `backend/internal/service/seller_service.go` and `backend/internal/handler/seller_handler.go` for current details.

The seller order list/update routes are authenticated and tier-gated in `backend/cmd/api/routes.go`. Seller updates change an order-request status. They do not execute a sale, payment, lease, seller payout, or broker-fee charge.

## Persisted records and boundaries

- `order_requests` stores buyer interest and seller response state. Its schema is defined by migration 022; the Go representation is `backend/internal/models/order_request.go`.
- `transactions` is also used for seller-reported agreement records. The current report path marks them pending and unverified, with zero broker fee and seller proceeds. It does not link the report to verified settlement.
- Referral reward events are a separate membership-upgrade workflow. They are not broker commissions on order requests.
- Public listing contact privacy and owner-approved contact access are documented in [contact and connection rules](07_CONTACT_AND_CONNECTION_RULES.md).

The old claims that a broker rules engine locks commission rates at lead creation, auto-expires leads after 48 hours, or records a commission when a sale is declared are not supported by the current source. See the [broker business rules](13_BROKER_BUSINESS_RULES.md) and [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
