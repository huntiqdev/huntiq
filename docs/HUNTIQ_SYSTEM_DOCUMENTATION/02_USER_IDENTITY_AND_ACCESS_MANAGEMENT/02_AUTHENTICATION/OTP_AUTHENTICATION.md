# DOC-02-02-04 | OTP Authentication
**Document ID:** DOC-02-02-04 | **Pillar:** 02 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## OTP Purposes

| Purpose | Channel | Trigger |
|---------|---------|---------|
| register | Normal SMS | Auto-sent on registration |
| login | Normal SMS | POST /api/auth/otp/send |
| reset_password | Normal SMS | POST /api/auth/forgot-password |
| phone_change | Normal SMS | Account security flow |
| account_security | Normal SMS | Security-sensitive operations |
| nid_* | National ID | Fayda KYC upgrade flow |

## Strict Channel Separation
Normal SMS OTP cannot be used for National ID purposes and vice versa.  
Error returned: `OTP_SYSTEM_MISMATCH`.

## OTP Lifecycle

```mermaid
sequenceDiagram
    participant C as Client
    participant A as AuthHandler/AuthService
    participant D as otp_codes (AES-256)
    participant G as Gateway (otp_gateway: log/sms/email)
    C->>A: POST /api/auth/otp/send (phone, purpose)
    A->>A: CheckOTPLimit(phone) → blocked_phones gate
    A->>D: store encrypted 6-digit code + expiry
    A->>G: deliver code
    C->>A: POST /api/auth/otp/verify (code)
    A->>D: decrypt → constant-time compare → mark used
    A-->>C: otp_verified=true → JWT/session issued
    Note over D: OTP cleanup worker purges verified/expired rows older than 7 days
```

1. Generated: `crypto/rand` → 6 digits
2. Stored: AES-256-GCM encrypted (or HMAC-SHA256 for NID)
3. Delivered: via gateway (log/sms/email from `otp_gateway` DB setting)
4. Verified: decrypt → constant-time compare
5. Used: marked as used, `otp_verified=true` on user
6. Cleanup: expired OTPs removed by background worker

## Rate Limiting
`CheckOTPLimit()` per phone. After threshold: `blocked_phones` table.  
Concurrency-safe via DB-level atomic operations.

## Dev Tools
- `GET /api/dev/otp?phone=...` — view latest OTP
- `GET /api/dev/otp/decrypt?phone=...` — decrypt stored code
- `GET /api/dev/otp/unblock?phone=...` — remove phone block
All gated by `cfg.DevMode`.
