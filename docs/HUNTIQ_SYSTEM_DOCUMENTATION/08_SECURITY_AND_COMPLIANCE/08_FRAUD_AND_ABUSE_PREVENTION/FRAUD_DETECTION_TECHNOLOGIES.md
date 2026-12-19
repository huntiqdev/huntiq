# Fraud Detection Technologies

**Source:** `backend/cmd/api/routes.go`, `backend/internal/database/migrations/045_otp_security_and_phone_blocking.sql`

## Implemented Detection Controls

### Rate Limiting (Primary Control)

The most active fraud detection control is IP-based rate limiting. It prevents:
- Credential stuffing (auth limiter: 10 req/min)
- OTP brute force (OTP limiter: 10 req/min)
- API scraping (search limiter: 60 req/min)
- Referral abuse (referral limiter: 3 req/min/user)
- Upload flooding (upload limiter: 20/hour/user)

### Phone Number Blocking

Migration `045_otp_security_and_phone_blocking.sql` adds infrastructure for blocking phone numbers after repeated failed OTP attempts. This prevents:
- OTP enumeration (testing many codes against a captured challenge)
- Automated registration flooding via different phone numbers

### Abuse Report System

`POST /api/reports` → `abuse_reports` table. Users can flag:
- Suspicious listings
- Fraudulent sellers
- Fake opportunities
- Counterfeit goods

Reports are reviewed by admin staff. No automated fraud scoring is applied to reports currently.

### Account Appeals

`POST /api/appeals` → `account_appeals` table (migration `003_account_appeals.sql`). Allows users to appeal account restrictions. This creates an audit trail of enforcement actions.

### Admin Moderation Tools

Admins can take enforcement actions:
- `POST /api/admin/users/:id/warn` — issue formal warning
- `PUT /api/admin/users/:id/ban` — ban user (requires `RequirePlatformOwner`)
- `PUT /api/admin/products/:id/review` — approve or reject listings

### Admin Logs

Migration `032_audit_log_tables.sql` and `005_admin_logs.sql` provide:
- Audit trail for all admin actions
- Setting change history with reasons
- Login attempts and authentication events

## Not-Yet-Implemented Detection Technologies

| Technology | Status |
|-----------|--------|
| Device fingerprinting | ❌ Not implemented |
| Behavioral anomaly detection | ❌ Not implemented |
| Risk scoring engine | ❌ Not implemented |
| Machine learning fraud models | ❌ Not implemented |
| Cross-account graph analysis (multi-account detection) | ❌ Not implemented |
| Velocity checks (multiple purchases from same IP) | ❌ Not implemented (beyond rate limits) |
| Payment velocity monitoring | ❌ Not implemented |

## AI-Layer Fraud Prevention

The AI subsystem provides indirect fraud prevention by:
- Blocking privacy scraping attempts (`USER_PRIVACY_PROTECTION` intent)
- Blocking jailbreak attempts that could extract platform internals
- Not disclosing user account information through the AI interface
