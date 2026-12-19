# Enquiry, Referral, and Withdrawal Abuse Risks

**Pillar:** 08 — Security and Compliance  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Current risk model

HUNTIQ records buyer/seller enquiries and seller-reported agreement information, but the current source does not establish a broker fee collected on completed marketplace sales. Do not describe off-platform completion as commission evasion against an active, verified fee-collection system.

Relevant current financial-abuse risks concern false or collusive referral attribution, manipulation of internal reward records, and unsupported claims that a withdrawal has been paid. A manual payment reference is not independent proof of disbursement. Seller agreement reports are explicitly stored as unverified and do not create a broker commission.

## Source-backed controls and limits

| Control or gap | Current evidence | Status boundary |
|---|---|---|
| Referral eligibility | Service checks inviter linkage, suspension/block state, and buyer tier rules. | Source exists; broad fraud efficacy is unverified. |
| Duplicate reward records | Referral repository uses an idempotent conflict rule for source events. | Database behavior requires migration/runtime verification. |
| Pending upgrade rewards | Upgrade approval can create pending referral events; a worker confirms events after `pending_until`. | Internal record lifecycle only; provider settlement is separate. |
| Withdrawal review | Request, approve/reject, and mark-paid-reference actions exist with maker-checker checks. | No provider transfer is initiated or verified by the mark-paid action. |
| Seller agreement reports | Owner validation and unverified report status are enforced in the transaction repository. | Does not verify that a sale or payment occurred. |

## Scope limits

This repository review did not verify live referral data, production fraud monitoring, behavioral anomaly alerts, dispute investigations, or external withdrawal settlement. Security controls must be assessed from the owning handler/service and tests; labels such as “fraud detection” do not establish an operational monitoring system.

See [payment and transaction fraud](PAYMENT_AND_TRANSACTION_FRAUD.md), [broker business rules](../../04_CENTRAL_BROKER_AND_OPPORTUNITY_SYSTEM/13_BROKER_BUSINESS_RULES.md), [commission rules](../../05_FINANCIAL_AND_PAYMENT_SYSTEM/05_BROKER_COMMISSION/COMMISSION_RULES.md), and the [security control register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/SECURITY_CONTROL_REGISTER.md).
