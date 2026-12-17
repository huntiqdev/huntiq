# Incident Response

**Source:** `backend/cmd/api/routes.go`, `backend/internal/database/migrations/`

## Current Incident Response Capability

HUNTIQ has basic incident response capability through admin portal tools. No formal incident response plan or runbook is documented. No automated alerting or on-call rotation is established.

## Available Response Tools

### Account Actions

| Scenario | Tool | Endpoint |
|---------|------|---------|
| Account compromise detected | Ban user | `PUT /api/admin/users/:id/ban` |
| Revoke all user sessions | Logout all | `POST /api/auth/logout-all` (user-initiated) |
| Admin account compromised | Revoke admin session | `POST /api/admin/auth/session/revoke` |
| Revoke specific passkey | Delete passkey | `DELETE /api/admin/passkeys/:id` |
| Revoke specific device | Revoke device | `DELETE /api/admin/devices/:id` |

### System Actions

| Scenario | Tool | Endpoint |
|---------|------|---------|
| System health degradation | Health check | `GET /api/admin/system/health` |
| System health repair | Repair | `POST /api/admin/system/health/repair` |
| Enable maintenance mode | Settings update | `PUT /api/admin/settings` |

### Content Actions

| Scenario | Tool | Endpoint |
|---------|------|---------|
| Fraudulent listing detected | Delete product | `DELETE /api/admin/products/:id` |
| Payment system anomaly | Review fee payments | `GET /api/admin/fee-payments/pending` |

## Maintenance Mode

Maintenance mode can be activated via the platform settings. When active, the `RequireNoMaintenance` middleware rejects all API requests with a maintenance response. This can be used to:
- Take the platform offline during a security incident
- Prevent further damage while investigating
- Perform emergency database changes

## Recommended Incident Response Process (Not Formally Documented)

1. **Detection** — Identify incident via abuse reports, admin analytics, or external report
2. **Containment** — Enable maintenance mode if widespread; ban specific accounts if targeted
3. **Assessment** — Review admin logs, transaction history, and affected accounts
4. **Eradication** — Remove fraudulent content, restore account states, patch vulnerability
5. **Recovery** — Disable maintenance mode, monitor for recurrence
6. **Post-incident** — Document timeline, root cause, and preventive measures

## Missing Incident Response Infrastructure

| Capability | Status |
|-----------|--------|
| Automated alerting (PagerDuty, SMS) | ❌ Not implemented |
| Incident ticketing system | ❌ Not implemented |
| Security information and event management (SIEM) | ❌ Not implemented |
| Automated session revocation for compromised accounts | ❌ Manual only |
| Rollback capability for bad deployments | ❌ No deployment pipeline |
