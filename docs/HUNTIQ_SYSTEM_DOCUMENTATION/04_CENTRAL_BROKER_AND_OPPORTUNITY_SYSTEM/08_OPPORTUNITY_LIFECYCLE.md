# Listing Enquiry and Agreement-Report Lifecycle

**Document ID:** DOC-04-08  
**Pillar:** 04 — Central Broker and Opportunity System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Order-request flow

```mermaid
stateDiagram-v2
    [*] --> pending: POST /api/orders
    pending --> contacted: seller update
    pending --> accepted: seller update
    pending --> declined: seller update
    pending --> cancelled: buyer cancellation
    accepted --> completed: seller-declared status
    accepted --> closed: seller update
    contacted --> accepted: seller update
    contacted --> declined: seller update
    completed --> [*]
    declined --> [*]
    cancelled --> [*]
    closed --> [*]
```

This diagram shows workflow declarations supported by the current service, not a verified sale or rental. The persisted entity is `order_requests`; migration 022 defines its storage and `backend/internal/service/seller_service.go` validates supported seller status updates. No 48-hour expiry timer or commission-rate snapshot is established by this path.

## Separate seller agreement report

```mermaid
sequenceDiagram
    actor Seller
    participant API as Transaction API
    participant Service as TransactionService
    participant DB as transactions table
    Seller->>API: POST /api/transactions
    API->>Service: validate owner, amount, and buyer details
    Service->>DB: store reported_agreement, pending, unverified
    Note over DB: broker_fee=0 and seller_gets=0
```

The report does not mark a listing sold, calculate a broker fee, issue seller proceeds, or prove payment. An admin close/cancel action updates the report workflow record; it is not settlement verification.

## Scope limits

Rental, job, gig, and service listings reuse listing/classification and enquiry structures. The repository does not establish specialized lease signing, hiring, job application, service fulfillment, escrow, automatic sale completion, or payout workflows for those categories. See [broker business rules](13_BROKER_BUSINESS_RULES.md) and the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
