# Order Request Ownership and Attribution

**Document ID:** DOC-04-05  
**Pillar:** 04 — Central Broker and Opportunity System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Current record

The connection request is stored in `order_requests` and represented by `backend/internal/models/order_request.go`. The record associates a product and seller with buyer identity/contact fields, message, optional offer price, status, seller note, and buyer-tier snapshot. The table definition is in migration 022.

The schema does not store a commission rate locked at lead creation. Attribution of an enquiry does not create a broker commission, establish a transaction, or prove payment. Seller agreement reports use the separate `transactions` path and remain unverified.

## Referral attribution is separate

Referral relationships and reward events are maintained by the referral services and `referral_events`. Eligible membership-upgrade approvals can create pending referral commission records. These records are distinct from buyer/seller order attribution and do not demonstrate completed sale revenue or an external payout.

## Evidence limits

The repository does not establish the old claims that leads have immutable commission-rate snapshots, that all completed leads generate commission, or that a commission dispute workflow uses lead records. Use the [broker business rules](13_BROKER_BUSINESS_RULES.md), [commission rules](../05_FINANCIAL_AND_PAYMENT_SYSTEM/05_BROKER_COMMISSION/COMMISSION_RULES.md), and [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md) for current status.
