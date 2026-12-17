# Threat Detection and Alerting

**Source:** `backend/cmd/api/routes.go`, `backend/internal/database/migrations/007_admin_notifications.sql`

## Current Detection Capabilities

### Rate Limit Triggers (Passive)

When a rate limiter fires (HTTP 429 returned), the event is not logged to any monitoring system. The Go Fiber rate limiter middleware only returns the error response — no metrics counter is incremented, no alert is sent.

**Implication:** An attacker can probe up to the rate limit without triggering any detection.

### Admin Notifications System

The `admin_notifications` table (migration `007_admin_notifications.sql`) and routes:
- `GET /api/admin/notifications`
- `POST /api/admin/notifications`

This provides a notification channel for admins, but notifications are created manually or by specific business events. There is no automated threat-detection-to-notification pipeline.

### Admin System Health

```
GET /api/admin/system/health
Requires: RequireAnyPermission("operations", "settings")
```

Returns current system health status. This is a point-in-time check, not continuous monitoring.

## Missing Alerting Infrastructure

| Alert Type | Trigger | Status |
|-----------|---------|--------|
| Auth failure spike | >50 failed logins/min from one IP | ❌ Not implemented |
| OTP failure spike | >20 OTP failures for one phone in 5 min | ❌ Not implemented |
| AI abuse pattern | >100 out-of-domain rejections/hour | ❌ Not implemented |
| Payment anomaly | Unexpected payment webhook volume | ❌ Not implemented |
| AI engine down | Python subprocess crash | ❌ Not alerted (only 500 errors returned) |
| Database connectivity loss | pgx connection errors | ❌ Not alerted |
| Disk space for uploads | `UPLOAD_DIR` filling up | ❌ Not monitored |

## Recommended Monitoring Stack (Not Implemented)

For production, the following monitoring stack is recommended:

1. **Prometheus** — scrape Go application metrics (custom metrics middleware)
2. **Grafana** — dashboards for rate limit triggers, auth failures, AI latency
3. **Alertmanager** — PagerDuty or Telegram notifications on critical thresholds
4. **Loki or Elasticsearch** — structured log aggregation for security event search

The Go application would need a `/metrics` endpoint (Prometheus format) or a metrics middleware to support this stack. This is not currently implemented.
