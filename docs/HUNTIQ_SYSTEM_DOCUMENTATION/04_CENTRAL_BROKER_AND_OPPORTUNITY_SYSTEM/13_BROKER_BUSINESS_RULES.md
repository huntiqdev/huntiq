# Broker and Opportunity Business Rules

**Document ID:** DOC-04-13  
**Pillar:** 04 — Central Broker and Opportunity System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

This page records rules supported by the current source. Older proposed lead-expiry, commission-locking, and dispute policies are not current behavior unless separately approved and implemented. See the [business rule register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/BUSINESS_RULE_REGISTER.md) for system-wide rules.

| Rule | Current behavior | Evidence and status |
|---|---|---|
| `BBR-001` — Enquiry is not settlement | An order request records interest and workflow state. A party-declared completion or seller report does not prove a sale, lease, or payment. | Buyer/seller order handlers, `order_requests`, `TransactionService`; `PARTIALLY_IMPLEMENTED`. |
| `BBR-002` — Agreement reports require the listing owner | The authenticated seller must own an active, approved, non-expired product before submitting a report. | `TransactionRepo.CreateReportedAgreement`; `IMPLEMENTED` within this validation path. |
| `BBR-003` — Agreement reports remain unverified | A report is stored with `tx_scope='reported_agreement'`, `status='pending'`, `agreement_verification_status='unverified'`, `broker_fee=0`, and `seller_gets=0`. | `TransactionRepo.CreateReportedAgreement`; `IMPLEMENTED` within this reporting path. |
| `BBR-004` — Reporting does not complete a sale | Creating a report does not change listing availability, calculate fees/proceeds, update tier progress, or create a referral commission. | `TransactionService.Create` and repository comments/implementation; `IMPLEMENTED` within this path. |
| `BBR-005` — Admin close/cancel is not verification | The admin status endpoint closes or cancels a pending reported-agreement record; the legacy `completed` input maps to `closed`. | `TransactionService.UpdateStatus`, `TransactionRepo.UpdateStatus`; `IMPLEMENTED` within this endpoint. |
| `BBR-006` — Referral reward differs from broker fee | Approval of an eligible membership upgrade can create a pending referral commission event. Normal-tier buyers are excluded; the inviter must be eligible and unsuspended. | `AdminService`, `ReferralService`, `ReferralRepo`; `PARTIALLY_IMPLEMENTED`. It is an internal record, not proof of cash revenue. |

The repository does not establish a marketplace broker fee charged on completed sales, seller payout, a 48-hour lead auto-expiry, a commission rate locked at lead creation, or a commission dispute workflow. Treat those as `NOT_IMPLEMENTED` or `UNVERIFIED` according to the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md), not as active rules.
