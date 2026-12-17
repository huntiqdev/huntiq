# Data Lifecycle and Retention

**Source:** `backend/internal/database/migrations/`, `backend/ai/policy.json`

## Data Lifecycle Stages

### Product Listings

| Stage | Status Value | Trigger |
|-------|-------------|---------|
| Created | `pending` | Seller submits listing |
| Approved | `approved` | Admin approves |
| Rejected | `rejected` | Admin rejects |
| Expired | `expired` | Expiry period elapsed (not automatically set — requires background job) |
| Sold | `sold` | Seller marks as sold |

**Limitation:** There is no background job that automatically transitions listings from `approved` to `expired`. Expiry must be handled manually or by a future cron job.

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

Expired and used OTP codes remain in the database indefinitely (no cleanup job implemented).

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

## Retention Policy (Planned, Not Implemented)

| Data Type | Recommended Retention | Current State |
|-----------|----------------------|---------------|
| Active listings | Indefinite | ✅ Retained |
| Expired listings | 1 year | ❌ No expiry, indefinite |
| Used OTP codes | 24 hours | ❌ Indefinite |
| Orphaned sessions | 90 days | ❌ Indefinite |
| Admin logs | 3 years | ✅ Retained |
| Financial records | 7 years | ✅ Retained |
| AI chat history | None | ✅ Not stored |
