# Fraud Response and Investigation

**Source:** `backend/cmd/api/routes.go`, `backend/internal/database/migrations/`

## Incident Response Workflow (Current)

HUNTIQ's fraud response is a manual process executed by admin staff. No automated incident response pipelines exist.

### Step 1: Detection

Fraud is currently detected through:
- User-submitted abuse reports (`POST /api/reports` → `abuse_reports` table)
- Admin review of flagged listings (`GET /api/admin/products/pending`)
- Admin analytics review (`GET /api/admin/analytics/*`)
- Payment anomalies in financial data (`GET /api/admin/finance/actuals`)

### Step 2: Investigation

Admins investigate using:
- Seller profile details: `GET /api/admin/sellers`
- Transaction history: `GET /api/admin/transactions`
- Product listings: `GET /api/admin/products`
- Profit data: `GET /api/admin/profit/*`
- Admin audit logs: Available through admin_logs table

### Step 3: Response Actions

| Action | API Endpoint | Permission Required |
|--------|-------------|-------------------|
| Issue warning | `POST /api/admin/users/:id/warn` | `sellers` |
| Ban user | `PUT /api/admin/users/:id/ban` | `RequirePlatformOwner` |
| Delete listing | `DELETE /api/admin/products/:id` | `products` |
| Reject listing | `PUT /api/admin/products/:id/review` | `pending` |
| Reject fee payment | `PUT /api/admin/fee-payments/:id/reject` | `products`/`transactions`/`pending` |

### Step 4: Audit Trail

All admin actions are logged in the `admin_logs` table (migration `006_admin_logs.sql`) and audit log tables (migration `032_audit_log_tables.sql`). The settings change log (`GET /api/admin/settings/log`) provides additional audit history.

## Account Appeal Process

Banned or restricted users can submit an account appeal via `POST /api/appeals`. Appeals are stored in `account_appeals` table (migration `003_account_appeals.sql`). Admins review appeals and may restore accounts if the appeal is valid.

## Missing Capabilities

| Capability | Status |
|-----------|--------|
| Automated fraud alert notifications | ❌ Not implemented |
| Fraud case management system | ❌ Not implemented |
| Cross-account investigation tools | ❌ Not implemented |
| Evidence preservation (screenshots, audit trails) | ⚠️ Partial (admin logs only) |
| Escalation workflows | ❌ Not implemented |
| Law enforcement reporting tools | ❌ Not implemented |
