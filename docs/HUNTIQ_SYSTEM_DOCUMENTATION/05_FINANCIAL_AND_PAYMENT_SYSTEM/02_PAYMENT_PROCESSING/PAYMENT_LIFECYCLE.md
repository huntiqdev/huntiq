# Payment Lifecycle
**Pillar:** 05 — Financial and Payment System  
**Source:** `backend/internal/service/payment_service.go`, payment adapters, and migrations 074–076.  

**Review date:** 2026-12-18  
**Implementation status:** `PARTIALLY_IMPLEMENTED`

The lifecycle below separates implemented internal records from provider settlement. The exact enum/status fields for a payment order are defined by the current model and migrations, not by this conceptual diagram.

```mermaid
stateDiagram-v2
    [*] --> OrderCreated: server creates priced order
    OrderCreated --> TestPending: isolated development simulator
    TestPending --> TestDecided: authorized test decision; no funds move
    OrderCreated --> ProviderUnavailable: current production adapter fails closed
    OrderCreated --> ReferenceClaimed: user submits reference for review
    ReferenceClaimed --> UnderInvestigation: authorized reviewer records evidence
    UnderInvestigation --> Verified: separate authorized decision with evidence
    UnderInvestigation --> Rejected: evidence rejected or insufficient
    Verified --> EntitlementUpdated: linked business transition succeeds
    TestDecided --> [*]
    ProviderUnavailable --> [*]
    Rejected --> [*]
    EntitlementUpdated --> [*]
```

## Current behavior

- Payment orders are internal records with server-calculated pricing.
- Development simulator decisions are isolated test records and do not represent provider settlement.
- Telebirr and CBE production adapters fail closed while official provider integration remains pending.
- Migration 076 adds a manual payment-reference investigation workflow. A user reference is a claim; reviewers must record external evidence and an authorized decision.
- Genuine provider settlement, generalized reconciliation, and provider refund execution are not established.
- Membership entitlements must not be activated by an internal reference or a test decision in a production account.

The `transactions` table also stores marketplace transaction declarations and is distinct from a verified provider payment. For exact fields, use the payment model and current migration register.
