# Transaction and Financial Audit Records

**Pillar:** 05 — Financial and Payment System  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Sources:** migrations 037, 060, and 073–076; `backend/cmd/api/routes.go`; payment, transaction, and finance repositories

## Record boundaries

| Record | Meaning |
|--------|---------|
| `transactions` with `tx_scope='reported_agreement'` | Seller-submitted agreement report; current path records pending/unverified state and zero fee/proceeds. |
| `payment_orders` | Internal order tracking a payment request; does not itself prove external settlement. |
| `referral_events` | Internal referral reward event; separate from marketplace broker fees and seller proceeds. |
| `audit_logs` | Consolidated application audit/event records introduced in migration 060 from legacy audit tables. |
| `financial_audit_logs` | Legacy audit table migrated into `audit_logs` and dropped by migration 060; live database state was not inspected. |
| Payment verification cases/evidence | Internal claim, reviewer evidence, and decision records from migration 076; evidence entry does not automatically query the provider. |

## Referral trigger boundary

Migrations 037 and 060 define `trg_create_pending_commission` on `transactions`. The final function in migration 060 inserts a `referral_events` record only when a transaction is completed and `tx_scope` is `platform`. This trigger records an internal referral reward event; it does not charge the buyer or create seller proceeds. The current seller report path writes `tx_scope='reported_agreement'` and `status='pending'`, so it does not qualify. Deployment of the migration-defined trigger is unverified because no live database was inspected.

Referral rewards recorded on eligible membership-upgrade approvals are a separate application-service path. Neither workflow is a verified provider payout.

## Administrative views

| Endpoint | Gate | Purpose |
|----------|------|---------|
| `GET /api/admin/transactions` | `transactions` permission | List transaction and agreement-report records. |
| `PUT /api/admin/transactions/:id/status` | `transactions` permission | Close or cancel a pending agreement report. Legacy `completed` input is treated as `closed`. |
| `GET /api/admin/finance/audit-logs` | Finance-view permission set | Read FPA audit history. |
| `GET /api/admin/financial/ledger` | `finance` or `analytics` permission | Read the financial ledger audit trail. |

These endpoints expose internal records. Their presence does not establish immutable audit storage, verified payment, financial reconciliation, or a complete accounting ledger. See [transaction lifecycle](TRANSACTION_LIFECYCLE.md), [payment verification](../02_PAYMENT_PROCESSING/PAYMENT_VERIFICATION.md), and the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
