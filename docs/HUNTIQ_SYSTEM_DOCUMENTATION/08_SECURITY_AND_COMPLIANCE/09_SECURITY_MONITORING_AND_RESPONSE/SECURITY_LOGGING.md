# Security Logging

**Source:** `backend/internal/database/migrations/005_admin_logs.sql`, `backend/internal/database/migrations/032_audit_log_tables.sql`

## Logging Architecture

HUNTIQ's security logging uses two layers:

1. **Application logs** — Go's `log` package writes to stderr; captured by the container runtime
2. **Database audit tables** — Structured audit records stored in PostgreSQL

## Application Log Events

The Go application logs the following security-relevant events (to stderr/stdout):

| Event | Log Location |
|-------|-------------|
| `[FATAL]` startup failures (missing secrets) | `config.go` |
| `[WARN] APP_ENV=development` | `config.go` |
| Python AI process started (port, PID) | `python_process.go` |
| AI health check warning | `python_process.go` |
| AI process killed | `python_process.go` |
| Rate limit exceeded | Fiber limiter middleware |

Application logs are unstructured plain text. There is no structured JSON logging or log aggregation pipeline in the current codebase.

## Database Audit Tables

### admin_logs (migration `005_admin_logs.sql`)

Stores admin action history:
- Admin user ID
- Action type and description
- Target entity (product, user, etc.)
- Timestamp
- IP address (if captured)

Accessible via admin analytics and audit review interfaces.

### Admin Auth Attempts (migration `004_admin_auth_tables.sql`)

Records authentication events for the admin portal:
- Successful and failed login attempts
- Passkey authentication events
- Reauth events

### Audit Log Tables (migration `032_audit_log_tables.sql`)

General-purpose audit log for significant platform events:
- Financial transactions
- Setting changes (also tracked in settings change log)
- Product status changes

### Admin Notifications (migration `006_admin_notifications.sql`)

Internal notification system for admins. Used for:
- New abuse reports
- Pending listing reviews
- System health alerts

## Settings Change Log

`GET /api/admin/settings/log` returns a history of platform setting changes with:
- Changed setting key
- Old value
- New value
- Admin who made the change
- Timestamp and reason (via `PUT /api/admin/settings/with-reason`)

## Missing Security Logging

| Missing Log | Impact |
|-------------|--------|
| Failed API authentication attempts | Cannot detect credential stuffing |
| Rate limit trigger events | Cannot detect IP-based attacks |
| AI prompt rejection events | Cannot monitor for attack patterns |
| File upload events | No audit trail for uploaded content |
| Database query errors | Cannot detect SQL error-based probing |
| Structured log format (JSON) | Cannot use log aggregation tools (ELK, Datadog) |
