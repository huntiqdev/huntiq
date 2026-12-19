# Commission and Referral Reward Rules

**Document ID:** DOC-05-05-01  
**Pillar:** 05 — Financial and Payment System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Broker transaction fee

The repository contains a `broker_fee_rate` setting (2% fallback) and fee calculation helpers in `backend/pkg/fees/calculator.go` and `backend/internal/service/fee_service.go`. These do not establish that HUNTIQ currently charges a broker fee on completed sales.

The current seller agreement report path stores `tx_scope='reported_agreement'`, `agreement_verification_status='unverified'`, `broker_fee=0`, and `seller_gets=0`. The service explicitly does not calculate fees or mark a sale. The broker transaction fee collection workflow is therefore `NOT_IMPLEMENTED`; its rate and database fields are legacy/configuration or calculation support, not proof of collected revenue.

## Referral commission records

Referral commission records are a separate feature from a broker fee. When an administrator approves an eligible membership upgrade, `AdminService` calls `ReferralService.RecordPendingCommission`. The referral service excludes normal-tier buyers and users without an eligible, unsuspended inviter. `ReferralRepo` reads `platform_settings.referral_commission_rate`, falling back to 1.2%, and writes an internal `referral_events` record.

Upgrade-related referral records are pending for 30 days. The in-process commission confirmation job marks eligible records confirmed after `pending_until`. These are internal reward records and do not independently prove payment settlement or cash revenue.

## Referral withdrawals

Users can request a withdrawal; an administrator can approve or reject it. A separate admin action can mark an approved request `paid` after recording a reference. The application records ledger entries and enforces separation checks, including a second administrator for settlements of ETB 5,000 or more. The action does not call a bank or mobile-money provider. External disbursement must be verified outside HUNTIQ; a reference alone is not proof of transfer.

## Evidence and status

| Capability | Status | Evidence and limit |
|---|---|---|
| Broker fee calculation helper | `IMPLEMENTED` within calculation scope | `pkg/fees/calculator.go`; this helper is not called by the seller agreement report flow. |
| Broker fee charged on a completed marketplace sale | `NOT_IMPLEMENTED` | `TransactionService` and `TransactionRepo` store unverified reports with zero broker fee and seller proceeds. |
| Referral rewards on approved membership upgrades | `PARTIALLY_IMPLEMENTED` | Admin approval writes pending referral events; payment basis and production settlement are not independently verified here. |
| Referral withdrawal request and review records | `PARTIALLY_IMPLEMENTED` | Request, approval/rejection, ledger reservation, and manual paid-reference recording exist; no provider disbursement connector is used. |

See the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md) for the platform-wide status and [payment verification](../02_PAYMENT_PROCESSING/PAYMENT_VERIFICATION.md) for payment evidence limits.
