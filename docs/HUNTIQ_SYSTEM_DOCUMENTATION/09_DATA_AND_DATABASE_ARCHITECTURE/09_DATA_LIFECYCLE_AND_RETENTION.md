# Data Lifecycle and Retention

**Source:** `backend/internal/database/migrations/`, `backend/ai/policy.json`

## Data Lifecycle Stages

### Product Listings

| Stage | Status Value | Trigger |
|-------|-------------|---------|
| Created | `pending` | Seller submits listing |
| Approved | `approved` | Admin approves |
| Rejected | `rejected` | Admin rejects |
| Expired | `expired` | Expiry job (`backend/internal/worker/expiry_job.go`) transitions approved listings past their expiry window; runs at startup and hourly, and notifies sellers to re-list |
| Sold | `sold` | Seller marks as sold |

**Note:** Listing expiry is automated by the worker package's expiry job; it is not a manual or future capability.

### Order Lifecycle

| Stage | Status | Trigger |
|-------|--------|---------|
| Created | `pending` | Buyer places order |
| Accepted | `accepted` | Seller accepts |
| Declined | `declined` | Seller declines |
| Completed | `completed` | Transaction recorded |
| Cancelled | `cancelled` | Either party cancels |

### Transaction Lifecycle

| Stage | Status | Trigger |
|-------|--------|---------|
| Created | `pending` | Seller records transaction |
| Completed | `completed` | Admin verifies |
| Cancelled | `cancelled` | Admin or system cancels |

### OTP Code Lifecycle

| Stage | Description |
|-------|------------|
| Created | Generated and AES-256 encrypted |
| Active | Within expiry window |
| Used | Marked `used = true` after verification |
| Expired | Past `expires_at` timestamp |
| Purged | OTP cleanup job (`backend/internal/worker/otp_cleanup_job.go`, 24-hour ticker) deletes verified/expired or past-expiry rows older than 7 days, and prunes `user_activity` audit rows older than 90 days |

Used and expired OTP codes are therefore retained for a bounded window (7 days) before automatic deletion.

### Session Lifecycle

Sessions are created on login and deleted on:
- Explicit logout (`POST /api/auth/logout`)
- Logout-all (`POST /api/auth/logout-all`)

No automatic session expiry cleanup is implemented for sessions that were never explicitly logged out.

## AI Chat Data (No Lifecycle)

Chat messages are never persisted. They exist only in:
1. The HTTP request body (Go process memory, milliseconds)
2. The browser session's in-memory history array

There is no database lifecycle for AI chat data.

## Tier Expiry Automation (Worker)

Buyer and seller tier expiry is automated: the expiry job (`backend/internal/worker/expiry_job.go`) resets expired buyer tiers and seller tiers back to `normal`, notifies affected users, and runs at startup plus hourly. Referral commissions move from pending to confirmed automatically via the commission confirmation job (`commission_confirm_job.go`, startup plus hourly, confirming `referral_events` rows past `pending_until`).

## Retention Policy

| Data Type | Recommended Retention | Current State |
|-----------|----------------------|---------------|
| Active listings | Indefinite | ✅ Retained |
| Expired listings | 1 year | ⚠️ Auto-expired to `expired` status by worker; row deletion not automated |
| Used OTP codes | 24 hours | ⚠️ Purged after 7 days by OTP cleanup job |
| User activity audit rows | 90 days | ✅ Enforced by OTP cleanup job's audit prune |
| Orphaned sessions | 90 days | ❌ No cleanup job — retained indefinitely |
| Admin logs | 3 years | ✅ Retained |
| Financial records | 7 years | ✅ Retained |
| AI chat history | None | ✅ Not stored |
