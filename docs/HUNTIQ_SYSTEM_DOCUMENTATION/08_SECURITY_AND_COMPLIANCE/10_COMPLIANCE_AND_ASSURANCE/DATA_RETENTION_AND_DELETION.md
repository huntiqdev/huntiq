# Data Retention and Deletion

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — selected cleanup jobs exist; no complete platform retention schedule or self-service account-erasure flow was found.  
**Sources:** `backend/internal/worker/otp_cleanup_job.go`, `cleanup_job.go`, `backend/internal/repository/otp_dual_repo.go`, session repositories

## Implemented cleanup

The OTP cleanup worker waits 10 minutes after startup, then runs daily. It deletes verified/expired or expired-by-time OTP rows older than seven days, and locked rows older than 24 hours. It also deletes `user_activity` audit-log rows older than 90 days. These are code-level schedules; successful production execution is unverified.

The unverified-user cleanup worker also exists. Its eligibility and deletion behavior are defined by the database function and worker; this should not be generalized as complete account deletion.

## Other data

No complete retention schedule for marketplace listings, abuse reports, financial records, identity records, or administrator audit records was found. The AI Go path does not persist conversation transcripts, but the client supplies request history and frontend/provider retention is outside this finding.

The self-service account-erasure flow was not found in the reviewed routes/services. Do not infer that records are retained indefinitely or that an admin direct-database procedure is an approved deletion process.
