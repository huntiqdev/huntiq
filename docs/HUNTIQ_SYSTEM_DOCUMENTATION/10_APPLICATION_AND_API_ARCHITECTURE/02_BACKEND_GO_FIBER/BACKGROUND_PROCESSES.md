# Background Processes

**Source:** `backend/internal/database/migrations/019_job_execution_log.sql`, `backend/cmd/api/main.go`

## Background Process Inventory

HUNTIQ has a minimal set of explicitly implemented background processes.

### Python AI Supervisor (Long-running)

The Python AI subprocess is a long-running background process managed by `PythonSupervisor`. It starts on application startup and runs until the Go process shuts down.

- Started in: `main.go` during initialization
- Monitored via: `/api/ai/health` endpoint
- No automatic restart on crash

### Goroutine-Based Async Work

Some operations use Go goroutines for fire-and-forget work:
- Reading Python process stdout (port discovery) runs in a goroutine
- Notification delivery may use goroutines for non-blocking operation

## Job Execution Log

Migration `019_job_execution_log.sql` creates the `job_execution_log` table with columns for:
- Job name
- Status (running, completed, failed)
- Start and end time
- Error message

This table is designed for a future background job framework. No jobs currently write to it via scheduled execution.

## Scheduled Jobs (Not Implemented)

The following background jobs are architecturally needed but not yet implemented:

| Job | Purpose | Table Affected |
|-----|---------|---------------|
| OTP cleanup | Delete expired/used OTP codes | `otp_codes` |
| Session cleanup | Delete orphaned expired sessions | `user_refresh_tokens`, `admin_sessions` |
| Listing expiry | Transition approved listings to expired | `products` |
| Search analytics aggregation | Aggregate raw search events into summaries | `search_analytics` |
| Notification delivery | Send push/SMS notifications for unread notifications | `notifications` |
| Referral commission settlement | Settle pending commissions | `referral_commissions` |

These can be implemented as:
- Go goroutines with `time.Ticker` (simple cron-like)
- Separate `cmd/jobs/main.go` process
- External scheduler (Kubernetes CronJob, platform cron)

## Air Live Reload (Development Only)

`.air.toml` configures Air for hot-reload during development. Air watches Go source files and rebuilds/restarts the backend on changes. This is a development-only tool — not used in production.
