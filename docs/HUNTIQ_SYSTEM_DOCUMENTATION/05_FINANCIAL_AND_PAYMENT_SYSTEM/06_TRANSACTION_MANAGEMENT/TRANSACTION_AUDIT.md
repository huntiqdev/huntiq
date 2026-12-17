# DOC-05-06-02 | Transaction Audit
**Pillar:** 05 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

Tables: `transactions`, `payment_orders`, `audit_logs` (immutable), `financial_audit_logs`

DB trigger `trg_create_pending_commission` fires on transaction INSERT/UPDATE.

Admin endpoints: `GET /admin/transactions`, `GET /admin/financial/ledger`, `GET /admin/finance/audit-logs`
