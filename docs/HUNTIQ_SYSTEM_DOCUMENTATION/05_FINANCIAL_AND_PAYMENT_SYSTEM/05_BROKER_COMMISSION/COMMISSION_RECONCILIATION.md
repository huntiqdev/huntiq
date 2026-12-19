# Referral Commission Confirmation

**Document ID:** DOC-05-05-04  
**Pillar:** 05 — Financial and Payment System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Current process

Membership-upgrade approval can create an internal `referral_events` commission record with `status='pending'` and a `pending_until` timestamp. The referral confirmation worker runs at startup and hourly; it changes eligible pending commission events to `confirmed` once `pending_until` has passed.

This process confirms the internal reward record only. It does not reconcile provider payments, settlements, bank statements, completed sales, or seller payouts. The current seller agreement report is stored in the `reported_agreement` scope and does not create a broker commission.

## Withdrawal records

Referral withdrawals have request, review, and status transitions in `ReferralService` and `ReferralRepo`. An administrator can record a paid reference after approval, and the service records a ledger settlement. No bank or mobile-money API is invoked by that operation, so HUNTIQ does not verify external disbursement through this workflow.

## Source and limits

- `backend/internal/service/admin_service.go` — referral reward creation after upgrade approval.
- `backend/internal/repository/referral_repo.go` — referral event and withdrawal persistence.
- `backend/internal/worker/commission_confirm_job.go` — scheduled confirmation of pending referral events.
- `backend/internal/service/transaction_service.go` and `backend/internal/repository/transaction_repo.go` — reported agreements do not calculate fees or referral commissions.

Live database migration state and external payment evidence were not inspected. See [commission rules](COMMISSION_RULES.md) and the [payment verification document](../02_PAYMENT_PROCESSING/PAYMENT_VERIFICATION.md).
