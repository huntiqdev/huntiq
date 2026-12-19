# Background Processes

**Pillar:** 10 — Application and API Architecture  
**Status:** PARTIALLY_IMPLEMENTED — four in-process Go schedulers start with the API; deployment execution and Python availability depend on the runtime image.  
**Sources:** `backend/internal/worker/`, `backend/cmd/api/main.go`, `backend/internal/ai/python_process.go`, migrations `019_job_execution_log.sql`, `047_enterprise_performance_indexes_and_documentation.sql`

## Scheduled Go Jobs

`cmd/api/main.go` starts these goroutine-based schedulers with a shared cancellation context and wait group:

| Job | First run and interval | Effect |
|---|---|---|
| Product and tier expiry | Immediately, then hourly | Expires eligible listings and resets expired buyer/seller tiers; sends associated in-app notices where the job path does so. |
| Unverified-user cleanup | 5 minutes after startup, then every 6 hours | Calls the database `cleanup_unverified_users()` function. |
| OTP/audit cleanup | 10 minutes after startup, then every 24 hours | Deletes eligible OTP rows older than the configured age (locked rows have a 24-hour cutoff) and `audit_logs` rows in the `user_activity` domain older than 90 days. |
| Referral commission confirmation | Immediately, then hourly | Marks eligible pending `referral_events` commission rows confirmed when `pending_until` has passed. |

Each job operation uses a 30-second database context and writes start/success/failure records through `job_execution_log` when log inserts succeed. Logging is best-effort: failure to insert the start row does not stop the task. The scheduler code observes shutdown between runs; `main.go` waits up to five seconds for workers, so graceful completion of a longer in-flight operation is not guaranteed by that wait alone.

```mermaid
flowchart LR
  API["API startup"] --> EXP["Expiry and tier job<br/>immediate, hourly"]
  API --> COMM["Commission job<br/>immediate, hourly"]
  API --> CLEAN["Unverified-user cleanup<br/>after 5m, every 6h"]
  API --> OTP["OTP and activity-audit cleanup<br/>after 10m, every 24h"]
  EXP --> DB[("PostgreSQL")]
  COMM --> DB
  CLEAN --> DB
  OTP --> DB
```

## Python AI Process

The API attempts to start a local Python AI subprocess. Startup failure is logged as a warning and the Go API continues. The checked-in final backend image includes the Go binary but not the Python runtime, `backend/ai/script.py`, or policy file, so this AI process is unavailable in that image unless deployment supplies those dependencies. There is no verified automatic restart loop after a later process failure.

## Other Work

No general notification-delivery, session-cleanup, or search-analytics aggregation scheduler was found in `backend/internal/worker/`. Individual request handlers and services may perform asynchronous work; inspect the specific call path rather than treating every goroutine as a durable background queue. These in-process jobs do not provide distributed scheduling or durable retries across process restarts.
