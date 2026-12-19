# Audit and Accountability

**Source:** `backend/internal/database/migrations/032_audit_log_tables.sql`, `backend/internal/database/migrations/005_admin_logs.sql`, `backend/cmd/api/routes.go`

## Audit Log Coverage

HUNTIQ implements audit logging at the database level for high-value operations.

### Admin Action Audit

Every significant admin action is recorded in the `admin_logs` table (migration `005_admin_logs.sql`):
- Product approval and rejection
- User warning and ban
- Setting changes
- Location and category modifications
- Financial data access

### Financial Audit Trail

Migration `020_financial_audit_logs.sql` provides a dedicated audit log for financial operations:
- Assumption changes with before/after values
- Scenario creation and modification
- Actual revenue recording
- Tax rule updates

Accessible via `GET /api/admin/finance/audit-logs`.

### Settings Change Accountability

```
GET /api/admin/settings/log
PUT /api/admin/settings/with-reason
```

The settings change log requires a reason string when settings are updated via the reason-required endpoint. This creates accountability for platform configuration changes.

### Financial Export Audit

`GET /api/admin/finance/export` — Financial forecast exports are logged to track who accessed sensitive financial projections.

## Separation of Duties

| Function | Separation |
|----------|-----------|
| Product moderation vs. analytics | Different permissions: `pending` vs. `analytics` |
| Financial view vs. financial manage | `finance`/`profit` vs. `finance:manage` |
| Regular admin vs. platform ban | `sellers` vs. `RequirePlatformOwner` |
| Regular admin vs. system repair | `operations` vs. `RequirePlatformAdmin` |

This ensures that no single admin role can perform all sensitive operations.

## Non-Repudiation

Admin actions stored in `admin_logs` include the admin user ID, action type, and timestamp. This provides non-repudiation for admin operations — an admin cannot deny having taken a recorded action.

**Limitation:** The audit logs do not currently include cryptographic signatures. A sufficiently privileged database user could modify the logs. For regulated environments, immutable audit logs (append-only, signed) would be required.

## Compliance Self-Assessment

| Control | Status |
|---------|--------|
| Access logging for sensitive operations | ✅ Partial (admin actions logged) |
| Non-repudiation for admin actions | ✅ User ID + timestamp |
| Financial transaction audit trail | ✅ Implemented |
| Settings change audit with reason | ✅ Implemented |
| Immutable audit logs | ❌ Not implemented |
| Cross-system audit log correlation | ❌ Not implemented |
| Automated compliance reporting | ❌ Not implemented |
