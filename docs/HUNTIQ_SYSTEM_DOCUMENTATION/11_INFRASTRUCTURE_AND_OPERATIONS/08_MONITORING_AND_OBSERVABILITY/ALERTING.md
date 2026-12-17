# Alerting

**Source:** `backend/cmd/api/routes.go`, admin notification tables (migrations 007)

## Implemented Notification Channels (Internal, Not Operational Alerts)

| Channel | Mechanism |
|---------|-----------|
| Admin notifications | `admin_notifications` table + `/api/admin/notifications` list/create/mark-read endpoints; populated by business events and manual creation |
| User notifications | `notifications` table + seller/buyer list/mark-read endpoints |

These are product features delivering in-app notices — not infrastructure alerting on system conditions.

## Operational Alerting Status

| Alert Condition | Status |
|-----------------|--------|
| Process/API down | ❌ No automated detection; only manual discovery or proxy-level failure |
| AI engine crash | ❌ No restart loop, no alert; surfaced only as chat endpoint failures |
| DB connectivity loss | ❌ Not alerted |
| Rate-limit/abuse spikes | ❌ Not counted or alerted |
| Gemini quota/key failure growth (fallback_used rate) | ❌ Not aggregated |
| Disk usage for `UPLOAD_DIR` | ❌ Not monitored |
| Backup failures | ❌ Platform-dependent, not verified |

## Alert Design (Future Work)

A workable alert path consistent with the architecture:

1. Instrument the recommended metrics (see `METRICS_AND_DASHBOARDS.md`).
2. Evaluate thresholds in Prometheus Alertmanager (or platform alarms).
3. Route critical alerts (API down, DB down, AI engine down > 5 min, error rate > 5%) to on-call (PagerDuty/Telegram), and informational spikes (limiter rejections, fallback rate) to a low-priority channel.

Until instrumentation exists, operational awareness depends on manual checks of `/api/ai/health` and platform dashboards.
