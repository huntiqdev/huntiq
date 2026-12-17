# DOC-08-04-03 | OTP and Verification Security

**Document ID:** DOC-08-04-03  
**Pillar:** 08 — Security and Compliance  
**Domain:** Identity and Access Security  
**Implementation Status:** IMPLEMENTED  
**Version:** 1.0  
**Last Reviewed:** 2026-12-10  
**Source:** `backend/internal/security/otp_crypto.go`, `backend/pkg/validations/otp_limiter.go`, `backend/internal/service/otp_dual_service.go`

---

## 1. OTP Storage Architecture

Two strictly separated OTP channels:

| Channel | Purpose | Storage |
|---------|---------|---------|
| Normal SMS OTP | register, login, reset_password, phone_change, account_security | AES-256-GCM encrypted OR HMAC-SHA256 |
| National ID OTP | KYC verification only | Separate DB partition (dual_otp_repo) |

**Cross-channel use rejected with:** `OTP_SYSTEM_MISMATCH` error — prevents category confusion attacks.

---

## 2. OTP Cryptography

**File:** `backend/internal/security/otp_crypto.go`

### AES-256-GCM Encryption
```
Key:      OTP_ENCRYPT_KEY (env) → base64 decode → 32 bytes
Nonce:    12 bytes from crypto/rand
Output:   hex(nonce || ciphertext || 16-byte GCM tag)
Storage:  hex string in otp_codes.otp_hash
```

```go
func (o *OTPCrypto) EncryptOTP(plainCode string) (string, error)
func (o *OTPCrypto) DecryptOTP(hexCipher string) (string, error)
// Decryption failure: "OTP decryption failed — tampered or wrong key"
```

### HMAC-SHA256 Hashing
```go
func (o *OTPCrypto) HashOTP(category, identifier, purpose, plainCode string) string
// HMAC-SHA256(key, category|identifier|purpose|plainCode) → hex
// Verification uses crypto/subtle.ConstantTimeCompare — timing-safe
```

### Identity Hashing
```go
func (o *OTPCrypto) HashIdentifier(namespace, value string) string
// HMAC-SHA256(key, namespace:value) → hex
// Use: hash National IDs for indexing without reversibility
```

---

## 3. OTP Rate Limiting and Blocking

**File:** `backend/pkg/validations/otp_limiter.go`

### Rate Limit Check
```go
CheckOTPLimit(ctx, db, phone string) (*OTPLimitStatus, error)
```
Counts recent OTP attempts per phone. Returns status indicating whether limit reached.

### Attempt Recording
```go
RecordOTPAttempt(ctx, db, phone string, success bool) error
```

### Phone Blocking
After excessive failures:
- Phone added to `blocked_phones` table
- All future OTP requests rejected immediately with reason
- **Unblock (dev only):** `GET /api/dev/otp/unblock`
- **Admin unblock:** `UnblockPhone(ctx, db, phone string) error`

### OTP Purposes — Validation
| Purpose | Channel | Allowed |
|---------|---------|---------|
| register | Normal SMS | ✅ |
| login | Normal SMS | ✅ |
| reset_password | Normal SMS | ✅ |
| phone_change | Normal SMS | ✅ |
| account_security | Normal SMS | ✅ |
| nid_* | National ID | National ID channel only |

---

## 4. OTP Delivery Security

Delivery gateway controlled by DB setting `otp_gateway`:

| Value | Behavior |
|-------|---------|
| `log` (default) | Code logged to server stdout (dev only visible) |
| `sms` | Dispatched via SMSManager |
| `email` | Sent to user's email via EmailSender |

**Dev mode:** Always logs `code=******` to stdout (actual code masked in log, visible via `/api/dev/otp`)

**Production concern:** If `gateway=log` or no EmailSender configured, admin OTP code is only visible in server logs — admin could be locked out without direct server access. **Recommendation: Inject SMSManager or EmailSender in production.**

---

## 5. Dev-Mode OTP Inspection Endpoints

Available only when `APP_ENV=development`:
- `GET /api/dev/otp?phone=...` — view latest OTP code for a phone
- `GET /api/dev/otp/decrypt?phone=...` — decrypt stored OTP
- `GET /api/dev/otp/unblock?phone=...` — unblock a blocked phone

These endpoints are **not compiled out** but gated by `cfg.DevMode` check in route registration:
```go
if d.Config != nil && d.Config.DevMode {
    api.Get("/dev/otp", ...)
    api.Get("/dev/otp/unblock", ...)
    api.Get("/dev/otp/decrypt", ...)
}
```

---

## 6. Known Limitations

| Limitation | Severity |
|-----------|---------|
| No OTP delivery SLA or retry logic | Medium |
| SMS delivery confirmation not fully traced | Medium |
| OTP code length is 6 digits — relatively short | Low |
| No OTP delivery audit with phone-masked logs | Low |
