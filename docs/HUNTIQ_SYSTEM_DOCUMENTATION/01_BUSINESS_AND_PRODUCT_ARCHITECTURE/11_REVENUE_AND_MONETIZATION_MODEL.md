# Revenue and Monetization Model
**Pillar:** 01 — Business and Product Architecture  
**Source:** membership/payment services and finance workflows; see linked implementation register.  

**Review date:** 2026-12-19  
**Business status:** Current revenue behavior is only partially implemented; no production settlement was verified.

## Current monetization surfaces

| Surface | Business meaning | Current implementation status |
|---|---|---|
| Listing fees | Fee associated with eligible listing operations. It is not payment for the listed goods. | Fee calculation and payment-order/admin review code exist; genuine provider collection is blocked. |
| Membership upgrades | Charge associated with higher account entitlements. | Upgrade and entitlement records exist; paid activation requires independently verified payment. |
| Referral rewards | Configured internal attribution/reward records. | Referral and wallet workflows exist; qualifying calculation, concurrency, and payout are not fully verified. |
| Broker commission | Proposed/recorded fee associated with broker-mediated opportunities where policy and a verified basis exist. | Do not claim a completed-connection commission is universally charged or collected; transaction completion and provider settlement are not independently verified. |
| Financial planning | Forecasts, assumptions, and actuals for planning/reporting. | FPA code and records exist; forecasts are not settled revenue or a ledger. |

## Payment boundary

The development simulator creates test-only records and moves no funds. Telebirr and CBE production adapters fail closed pending official merchant integration and end-to-end verification. An internal payment order or user-entered reference is not proof of revenue. Seller payouts, escrow, buyer goods checkout, and automatic recurring billing are not established.

## Proposed future streams

Promoted listings, paid analytics, API access revenue, and verification fast-track are proposals unless an approved decision and implemented fulfillment are linked. A pricing row, UI control, or membership name alone does not establish a saleable product.

See [financial architecture](../05_FINANCIAL_AND_PAYMENT_SYSTEM/01_FINANCIAL_ARCHITECTURE.md), [business rules](05_BUSINESS_RULES_AND_CONSTRAINTS.md), and the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
