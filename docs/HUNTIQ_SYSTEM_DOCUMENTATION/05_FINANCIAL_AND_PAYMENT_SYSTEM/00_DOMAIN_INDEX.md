# Pillar 05 — Financial and Payment System

**Document ID:** DOC-05-00  
**Pillar:** 05 — Financial and Payment System  
**Review date:** 2026-12-19

## Scope and status authority

This pillar covers payment orders, membership billing, listing-fee calculations, transaction reports, referral rewards, refunds, and finance records. A database object, finance screen, calculation helper, or administrator-entered reference does not by itself establish money movement or verified revenue.

For capability status, use the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md). Do not read a document's presence or an older page's `IMPLEMENTED` label as proof of a complete financial workflow.

## Documents

| File | Purpose |
|---|---|
| [01_FINANCIAL_ARCHITECTURE.md](01_FINANCIAL_ARCHITECTURE.md) | Financial records and system boundaries |
| [02_PAYMENT_PROCESSING/](02_PAYMENT_PROCESSING/PAYMENT_LIFECYCLE.md) | Payment order lifecycle, provider status, verification, callbacks, and failures |
| [03_SUBSCRIPTION_AND_MEMBERSHIP_BILLING.md](03_SUBSCRIPTION_AND_MEMBERSHIP_BILLING.md) | Membership prices, upgrade requests, and entitlement boundary |
| [04_LISTING_FEES.md](04_LISTING_FEES.md) | Listing-fee calculation and collection limitations |
| [05_BROKER_COMMISSION/](05_BROKER_COMMISSION/COMMISSION_RULES.md) | Broker-fee calculation boundary, referral rewards, and withdrawal records |
| [06_TRANSACTION_MANAGEMENT/](06_TRANSACTION_MANAGEMENT/TRANSACTION_LIFECYCLE.md) | Seller-reported agreement records and admin status changes |
| [07_REFUNDS_AND_DISPUTES/](07_REFUNDS_AND_DISPUTES/REFUND_POLICY.md) | Refund cases and current provider-execution limits |
| [08_FINANCIAL_REPORTING.md](08_FINANCIAL_REPORTING.md) | Internal finance views and reporting evidence limits |

## Current high-level status

- Development payment simulation is isolated and test-only.
- Telebirr and CBE production payments are blocked pending official merchant integration and verification.
- Seller transaction reports are unverified records; they do not represent sale settlement.
- Referral rewards and withdrawal records are partial internal workflows; no provider disbursement is initiated by the “mark paid” action.
- Escrow and buyer checkout are not implemented.
