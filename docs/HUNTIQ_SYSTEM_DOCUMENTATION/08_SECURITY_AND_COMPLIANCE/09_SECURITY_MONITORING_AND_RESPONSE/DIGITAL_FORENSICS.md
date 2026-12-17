# Digital Forensics

**Source:** `backend/internal/database/migrations/032_audit_log_tables.sql`, `backend/internal/database/migrations/006_admin_logs.sql`

## Forensic Evidence Available

If a security incident occurs, the following evidence is available from HUNTIQ's current systems:

### Database Records

| Table | Evidence Type | Useful For |
|-------|--------------|------------|
| `admin_logs` | Admin action history | Admin account compromise investigation |
| `audit_log_tables` | Financial and operational events | Transaction fraud investigation |
| `admin_auth_attempts` | Login attempt history | Brute force and credential stuffing evidence |
| `admin_sessions` | Session records | Timeline reconstruction for admin access |
| `user_sessions` | User session records | User account compromise timeline |
| `otp_codes` | OTP request history | Account takeover timeline |
| `abuse_reports` | User-reported incidents | Community reporting evidence |
| `account_appeals` | Appeal submissions | Enforcement action history |
| `transactions` | Financial transaction records | Financial fraud evidence |
| `order_requests` | Order history | Delivery fraud evidence |
| `refund_requests` | Refund history | Chargeback fraud evidence |

### Application Logs

Container runtime logs (stdout/stderr from the Go process) may contain:
- Startup and shutdown events
- Python AI process lifecycle events
- Rate limit events (if logged — currently not logged to stdout)
- Fatal error messages

**Limitation:** Application logs are not structured and not persisted beyond the container's log retention policy.

## Forensic Gaps

| Gap | Impact |
|-----|--------|
| No IP address logging in user sessions table | Cannot trace session to source IP |
| No structured application logs | Cannot correlate events by request ID |
| No request ID tracing | Cannot trace a single request through the full stack |
| Container log retention not configured | Logs may be lost after container restart |
| No PCAP capability | Cannot reconstruct network traffic |

## Recommended Forensic Improvements

1. **Log structured events with request ID** — Add a middleware that assigns a UUID to each request and includes it in all log lines.
2. **Log IP addresses in session tables** — Add `created_from_ip` to `user_sessions` and `admin_sessions` tables.
3. **Persist application logs to object storage** — Prevents log loss on container restart.
4. **Database WAL archiving** — Enables point-in-time database reconstruction for investigation.
