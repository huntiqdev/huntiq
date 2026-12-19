# Risk Scoring and Anomaly Detection

**Source:** `backend/internal/database/migrations/`, `backend/cmd/api/routes.go`

## Current State

**Risk scoring and automated anomaly detection are not implemented in the current codebase.**

HUNTIQ's current fraud prevention relies on:
- Structural controls (rate limiting, authentication, permissions)
- Manual admin review (listing moderation, fee verification, account management)
- Database constraints (unique phone numbers, FK constraints, NOT NULL)

No risk scores are calculated. No anomaly detection algorithms run. No machine learning models are deployed for fraud detection.

## Existing Data Available for Future Risk Scoring

The database schema contains data that could support a future risk scoring system:

| Data Source | Table | Signal |
|-------------|-------|--------|
| OTP failure count | `otp_codes` | Account compromise attempts |
| Admin warning history | `admin_logs` | Prior enforcement actions |
| Transaction frequency | `transactions` | Velocity anomalies |
| Search patterns | `search_analytics` | Coordinated search manipulation |
| Login attempts | `admin_auth_attempts` | Brute force patterns |
| Abuse reports received | `abuse_reports` | Community reputation signal |
| Account appeal history | `account_appeals` | Prior enforcement history |
| Listing fee rejection rate | `payment_tables` | Fraudulent fee submissions |

## Anomaly Signals (Manual Review Required)

The following signals are available to admins through existing endpoints but require human interpretation:

| Signal | Admin Endpoint |
|--------|---------------|
| Unusual transaction volume | `GET /api/admin/transactions` |
| Heatmap of listing activity | `GET /api/admin/analytics/heatmap` |
| Revenue anomalies | `GET /api/admin/profit/weekly` |
| Login pattern anomalies | Admin logs (migration `005_admin_logs.sql`) |

## Architecture for Future Implementation

If risk scoring is implemented in the future, the recommended architecture:

1. **Score calculation** — Computed nightly via a background job (cron), stored in a `risk_scores` table
2. **Input signals** — Aggregate counts from existing tables (OTP failures, reports, velocity)
3. **Threshold enforcement** — Flag accounts above a threshold for manual review
4. **Action triggers** — Accounts above a critical threshold automatically restricted pending review

This would not require changes to the API layer — only a new background job and a new admin dashboard view.
