# Data Lifecycle and Retention

**Pillar:** 09 — Data and Database Architecture  
**Status:** PARTIALLY_IMPLEMENTED — selected worker cleanup/expiry jobs exist; no complete platform retention policy is established.  
**Sources:** `backend/internal/worker/expiry_job.go`, `cleanup_job.go`, `otp_cleanup_job.go`, `commission_confirm_job.go`, session repositories

## Listings and enquiries

Listings use review statuses `pending`, `approved`, `rejected`, `expired`, and `sold`; availability is a separate field. The expiry job runs on startup and hourly, expires eligible approved listings with a past non-null expiry, and notifies sellers. Order requests are enquiries; they do not prove a completed sale or payment. See the broker domain for enquiry status behavior.

## Scheduled cleanup

OTP cleanup starts 10 minutes after startup and then runs daily. It deletes verified/expired or past-expiry OTP rows older than seven days, and locked OTP rows older than 24 hours. It also deletes `user_activity` audit rows older than 90 days. Unverified-user cleanup calls the database cleanup function on its own schedule.

These are source-level schedules; successful production execution is unverified. Other data retention periods are not established by these jobs.

## Sessions, transactions, and AI

Marketplace refresh authority is stored in `user_refresh_tokens`; admin sessions use separate server-side records. Rotation/revocation changes their state; this review found no general session-row purge schedule. Seller-reported transactions are separate from provider payment records and are not proof of settlement.

The Go AI path does not persist chat transcripts. Clients supply history on requests; frontend and external provider retention are outside this finding. No full account-erasure workflow or comprehensive data-retention schedule was found.
