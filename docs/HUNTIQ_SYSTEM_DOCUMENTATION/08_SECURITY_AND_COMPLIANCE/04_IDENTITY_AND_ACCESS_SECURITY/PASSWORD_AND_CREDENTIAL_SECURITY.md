# DOC-08-04-02 | Password and Credential Security

**Document ID:** DOC-08-04-02  
**Pillar:** 08 — Security and Compliance  
**Domain:** Identity and Access Security  
**Implementation Status:** IMPLEMENTED  
**Version:** 1.0  
**Last Reviewed:** 2026-12-10  
**Source:** `backend/internal/security/password.go`, `backend/pkg/validations/password.go`

---

## 1. Password Hashing

**File:** `backend/internal/security/password.go`  
**Algorithm:** bcrypt  
**Cost:** 12 (above recommended default of 10 — financial application hardening)

```go
func HashPassword(plain string) (string, error) {
    b, err := bcrypt.GenerateFromPassword([]byte(plain), 12)
    return string(b), err
}
func CheckPassword(hash, plain string) bool {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
```

### Security Properties
- bcrypt is adaptive — cost can be increased without invalidating existing hashes
- Cost 12 ≈ 400ms per hash on modern hardware — brute force infeasible
- Output includes algorithm, cost, and salt in one string — no separate salt storage needed

### Random Password Generation
```go
func RandomPassword() string {
    b := make([]byte, 16)
    if _, err := rand.Read(b); err != nil {
        panic("crypto/rand unavailable — cannot generate secure password")
    }
    return hex.EncodeToString(b)
}
```
- Uses `crypto/rand` — cryptographically secure
- Panics on entropy failure — intentional, prevents generation of weak fallback passwords (CWE-338)
- Returns 32-character hex string

---

## 2. Marketplace PIN Policy (6-Digit Numeric)

**File:** `backend/pkg/validations/password.go` → `ValidateAccountPassword(password, phone string)`

### Rules (All Enforced)
1. **Exactly 6 digits:** `len(password) == 6` and all characters `[0-9]`
2. **No phone substring:** Cannot contain any 6-digit substring of user's phone (forward or reversed)
3. **No consecutive ascending:** Rejects 123456, 234567, 345678, 456789, 567890, 012345
4. **No consecutive descending:** Rejects 654321, 543210, 987654, 876543, 765432
5. **No digit repeated >2 times:** E.g. 111234 rejected, 112233 allowed
6. **At least 3 distinct digits:** E.g. 112211 rejected

### Error Keys (i18n-compatible)
| Key | Meaning |
|-----|---------|
| `account_password_must_be_6_digits` | Not exactly 6 digits or non-numeric |
| `account_password_phone_substring` | Matches phone number |
| `account_password_consecutive` | Consecutive sequence |
| `account_password_repeat_limit` | Digit repeated >2 times |
| `account_password_min_distinct` | Fewer than 3 unique digits |

### Dispatcher Logic
```go
func ValidatePassword(password string) (bool, string) {
    if len(password) == 6 && isAllDigits(password) {
        return ValidateAccountPassword(password, "")  // PIN path
    }
    // Admin path: min 8 chars, uppercase, lowercase, digit
}
```

---

## 3. Admin Password Policy (8+ Character)

For admin accounts (8+ character passwords):
- Minimum length: 8 characters
- Must contain: at least 1 uppercase, 1 lowercase, 1 digit
- Error keys: `password_needs_upper`, `password_needs_lower`, `password_needs_digit`

---

## 4. Credential Storage

| Credential | Storage Method | Table/Field |
|-----------|---------------|-------------|
| User PIN | bcrypt hash (cost 12) | `users.password_hash` |
| Admin password | bcrypt hash (cost 12) | `users.password_hash` |
| OTP code | AES-256-GCM encrypted OR HMAC-SHA256 | `otp_codes.otp_hash` |
| Refresh token | SHA-256 hash | `user_refresh_tokens.token_hash` |
| Admin session token | SHA-256 hash | `admin_sessions.session_token_hash` |
| Reauth token | SHA-256 hash | `admin_reauth_tokens.token_hash` |
| National ID | HMAC-SHA256 keyed hash | `identity_verifications` |
| API keys (Ultra) | Prefix stored; full key returned once only | `ultra_resources` |

---

## 5. Secret Management

| Secret | Env Var | Minimum | Validation |
|--------|---------|---------|-----------|
| JWT signing secret | `JWT_SECRET` | 32 chars | Fatal startup if missing/short |
| OTP encryption key | `OTP_ENCRYPT_KEY` | Valid base64 → 32 bytes | Fatal startup if invalid |
| Gemini API key | `GEMINI_API_KEY` | — | Optional — AI disabled if missing |
| Telebirr app key | `TELEBIRR_APP_KEY` | — | Optional configuration only; the current Telebirr adapter fails closed and does not support live payment |
| NIDP client secret | `NIDP_CLIENT_SECRET` | — | Optional — Fayda unavailable |

**Current risk:** Secrets stored in `.env` file in development. No secrets vault or rotation mechanism exists.

**Recommendation (P1):** Implement secrets vault (HashiCorp Vault or AWS Secrets Manager) before production deployment.

---

## 6. Known Limitations

| Limitation | Severity | Recommendation |
|-----------|---------|----------------|
| No password history tracking | Low | Prevent reuse of last N passwords (P3) |
| No forced PIN rotation | Low | Configurable expiry policy (P3) |
| No secrets vault | Medium | Pre-production requirement (P1) |
| No credential exposure monitoring | Medium | Integrate HIBP or equivalent (P2) |
