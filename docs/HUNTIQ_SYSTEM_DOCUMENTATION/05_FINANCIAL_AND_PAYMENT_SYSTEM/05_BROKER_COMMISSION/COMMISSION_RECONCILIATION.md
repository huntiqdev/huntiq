# DOC-05-05-04 | Commission Reconciliation
**Document ID:** DOC-05-05-04 | **Pillar:** 05 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10
**Source:** `backend/internal/service/ledger_service.go`, `backend/internal/worker/commission_confirm_job.go`

## Flow
1. Transaction created → DB trigger `trg_create_pending_commission` fires
2. Commission recorded as `pending`
3. Holding period passes (configured in `referral_reward_policies`)
4. `StartCommissionConfirmJob` hourly → confirms eligible commissions → `confirmed`

## Reversal Window
During holding period: if transaction refunded → commission status set to `reversed`
This prevents: create fake upgrades → earn commission → get refund → keep commission.

## LedgerService
`CreditTransactionCommission()`, `ReserveWithdrawal()`, `SettleWithdrawal()`, `ReleaseWithdrawalReservation()`
Admin: `POST /admin/financial/compensate` for manual corrections (executive portal).
