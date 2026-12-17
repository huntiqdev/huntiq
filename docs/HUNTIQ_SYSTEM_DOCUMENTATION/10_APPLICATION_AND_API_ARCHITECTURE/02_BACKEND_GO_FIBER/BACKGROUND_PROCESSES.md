# Background Processes

**Source:** `backend/internal/worker/` (`expiry_job.go`, `cleanup_job.go`, `otp_cleanup_job.go`, `commission_confirm_job.go`, `job_logger.go`), `backend/cmd/api/main.go` (worker startup block), `backend/internal/database/migrations/019_job_execution_log.sql`

## Background Process Inventory

HUNTIQ runs two categories of background processes: the supervised Python AI engine, and a package of four recurring Go jobs started at boot.

### Python AI Supervisor (Long-running)

The Python AI subprocess is a long-running background process managed by `PythonSupervisor`. It starts on application startup and runs until the Go process shuts down.

- Started in: `main.go` during initialization
- Monitored via: `/api/ai/health` endpoint
- No automatic restart on crash

### Goroutine-Based Async Work

Some operations use Go goroutines for fire-and-forget work:
- Reading Python process stdout (port discovery) runs in a goroutine
- Notification delivery may use goroutines for non-blocking operation

## Recurring Worker Jobs (`internal/worker/`)

All four jobs are launched from `cmd/api/main.go` behind a shared wait group and a cancellation-scoped context, so shutdown stops them cleanly. Each run opens with a `job_execution_log` record via the shared job logger and closes it as completed or failed with the processed-row count.

```mermaid
flowchart LR
  subgraph BOOT["cmd/api main.go startup"]
    W1["StartExpiryJob"]
    W2["StartUnverifiedUserCleanup"]
    W3["StartOTPCleanup"]
    W4["StartCommissionConfirmJob"]
  end
  JL["job_logger → job_execution_log<br/>(start / success / failed)"]
  PG[("PostgreSQL")]
  W1 --> JL
  W2 --> JL
  W3 --> JL
  W4 --> JL
  JL --> PG
```

| Job (file) | Schedule | Effect |
|-------------|----------|--------|
| Expiry job (`expiry_job.go`) | Immediate startup catch-up run, then 1-hour ticker | Marks products `status='expired'` and notifies sellers to re-list; resets expired buyer tiers and seller tiers back to `normal` and notifies affected users |
| Unverified-user cleanup (`cleanup_job.go`) | First run 5 minutes after startup, then 6-hour ticker | Calls the PL/pgSQL function `cleanup_unverified_users()` to remove unverified ghost accounts |
| OTP cleanup (`otp_cleanup_job.go`) | 24-hour ticker | Deletes `otp_codes` rows that are verified/expired or past expiry and older than 7 days; deletes `audit_logs` rows for domain `user_activity` older than 90 days |
| Commission confirmation (`commission_confirm_job.go`) | Immediate startup catch-up run, then 1-hour ticker | Atomically confirms pending `referral_events` commissions whose `pending_until` has passed (`status='confirmed'`, `confirmed_at=NOW()`) |

Every job wraps each tick in a 30-second timeout context and logs row counts on success (`[expiry-job] expired N products`, `[otp-cleanup] deleted N stale OTP rows`, and similar messages) or records the failure string via `logJobFailed`.

## Job Execution Log

Migration `019_job_execution_log.sql` creates the `job_execution_log` table (job name, status, start/end time, error message, processed-row count). The worker package's job logger writes to it on every run — the table is live production state, not a reserved-for-future artifact.

## Scheduled Jobs Still Not Implemented

| Job | Purpose | Table Affected |
|-----|---------|---------------|
| Session cleanup | Delete orphaned expired sessions | `user_refresh_tokens`, `admin_sessions` |
| Search analytics aggregation | Aggregate raw search events into summaries | `search_analytics` |
| Notification delivery | Send push/SMS notifications for unread notifications | `notifications` |

These can be implemented in the same `internal/worker/` pattern (goroutine + `time.Ticker` + job logger) or as an external scheduler.

## Air Live Reload (Development Only)

`.air.toml` configures Air for hot-reload during development. Air watches Go source files and rebuilds/restarts the backend on changes. This is a development-only tool — not used in production.
