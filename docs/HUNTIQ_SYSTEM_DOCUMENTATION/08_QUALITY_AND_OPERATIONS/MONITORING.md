# Monitoring and Operations
> Source-verified. 2026-12-10.

---

## Health Endpoints

| Endpoint | Auth | Purpose |
|----------|------|---------|
| `GET /api/health` | None | Backend alive check |
| `GET /api/ai/health` | None | AI Python subprocess alive |
| `GET /admin/system/health` | operations | Full system health metrics |
| `GET /admin/operations/health` | operations (platform portal) | Background job health |

---

## Background Workers

All workers start automatically in goroutines on server boot. Each has panic recovery and graceful shutdown via context cancellation.

### expiry_job (`worker/expiry_job.go`)
- Runs immediately on startup, then every 1 hour
- Marks products with `expires_at < NOW()` as `expired`
- Covers listings that expired while server was down

### commission_confirm_job (`worker/commission_confirm_job.go`)
- Runs immediately on startup, then every 1 hour
- Confirms referral commissions after holding period
- Changes status from `pending` → `confirmed` for eligible commissions

### cleanup_job (`worker/cleanup_job.go`)
- 5-minute delay after startup, then periodic
- Deletes unverified user accounts (registered but OTP not confirmed)

### otp_cleanup_job (`worker/otp_cleanup_job.go`)
- Periodic
- Removes expired OTP rows from `otp_codes` table

### job_logger (`worker/job_logger.go`)
- Triggered on job events
- Writes execution records to `job_execution_log` table

---

## Job Execution Log

**Table:** `job_execution_log`

| Field | Type | Purpose |
|-------|------|---------|
| `job_name` | varchar | Worker identifier |
| `status` | varchar | success / failed / running |
| `started_at` | timestamptz | Job start time |
| `completed_at` | timestamptz | Completion (null if running) |
| `duration_ms` | int | Execution time |
| `records_processed` | int | Items affected |
| `error_message` | text | Error detail if failed |

**Admin access:** `GET /admin/operations/jobs` → `JobStatusSummary` per job type  
`GET /admin/operations/failed-jobs` → recent failures with error messages

---

## System Health Metrics (`OperationsHealth`)

**File:** `internal/models/operations.go`

| Metric | Description |
|--------|-------------|
| `total_jobs_24h` | Jobs run in last 24 hours |
| `failed_jobs_24h` | Failed jobs in 24 hours |
| `stuck_jobs` | Jobs stuck in `running` state |
| `inactive_users` | Accounts inactive > threshold |
| `stale_pending_products` | Products pending review > threshold |
| `expired_otps` | OTP codes not yet cleaned |
| `stale_upgrade_requests` | Upgrade requests pending > threshold |
| `database_size` | Total PostgreSQL DB size |
| `products_table_size` | Products table size |
| `users_table_size` | Users table size |

---

## Request Logging

Every HTTP request logged with:
- Method, path, status code, latency, client IP
- `X-Request-ID` correlation ID attached to every request

---

## Performance Indexes

**Migration 047:** `enterprise_performance_indexes_and_documentation.sql`

Key indexes for query performance:
- Partial indexes on `is_active = true`
- Composite indexes on common filter combinations (region + status, tier + created_at)
- GIN indexes for full-text and trigram search
- BRIN indexes on time-series columns

---

## Admin Operations Console

Frontend at `/operations-console` provides:
- Real-time system health metrics
- Background job status table (success/fail rates, avg duration)
- Failed job list with error messages
- 30-second auto-refresh

**Permission:** `operations` (requires platform portal session)
