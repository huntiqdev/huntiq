# Data Retention and Deletion

**Source:** `backend/internal/database/migrations/`, `backend/ai/policy.json`

## Current Retention State

No formal data retention policy is implemented in the codebase. Data is retained indefinitely in the PostgreSQL database unless manually deleted by an admin. There are no automated cleanup jobs, TTL settings, or scheduled deletion tasks documented in the repository.

## Data That Is Not Persisted

| Data | Policy |
|------|--------|
| AI chat messages | Never stored. In-memory only during the HTTP request lifecycle. `retain_permanent_chat_transcripts: false` |
| Conversation history | Stored client-side only (browser session memory). Lost on page close. |
| AI search results | Not cached in DB. Each AI request queries the database fresh. |

## OTP Code Lifecycle

OTP codes are:
1. Generated and AES-256-GCM encrypted
2. Stored in `otp_codes` table with an expiry timestamp
3. Marked as used after verification
4. Expired codes should be cleaned up — no automated cleanup job is currently implemented

**Risk:** OTP codes accumulate in the `otp_codes` table indefinitely. A cleanup job should run nightly to delete expired codes.

## Session Lifecycle

User sessions (`user_sessions` table) and admin sessions (`admin_sessions` table):
- Created on login
- Deleted on logout (`POST /api/auth/logout`)
- All sessions deleted on logout-all (`POST /api/auth/logout-all`)
- No automatic expiry cleanup for sessions that were never explicitly logged out

**Risk:** Orphaned sessions accumulate for users who close their browser without logging out.

## Recommended Retention Schedules

| Data Type | Recommended Retention |
|-----------|----------------------|
| OTP codes (expired/used) | Delete after 24 hours |
| User sessions (expired) | Delete after 90 days |
| Abuse reports (resolved) | Retain 2 years for legal purposes |
| Admin logs | Retain 3 years |
| Financial records | Retain 7 years (accounting requirement) |
| Product listings (deleted) | Retain 1 year (dispute resolution) |
| Verification documents | Retain 5 years (KYC requirement) |

These are recommendations only. No automated retention implementation exists.

## Right to Deletion

There is no implemented "delete my account" API endpoint. If a user requests deletion of their data, it must be performed manually by an admin via direct database operations. This is a gap for GDPR-equivalent compliance requirements.
