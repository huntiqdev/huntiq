# Password Hashing

**Source:** `backend/go.mod` (golang.org/x/crypto v0.58.0), `backend/internal/service/auth_service.go`

## Hashing Algorithm

HUNTIQ uses **bcrypt** for all password hashing, provided by `golang.org/x/crypto/bcrypt`.

bcrypt is the appropriate choice for password storage because:
- It is designed to be slow (adaptive cost factor)
- It incorporates a random salt automatically
- It is resistant to GPU-based parallel attacks
- It is resistant to rainbow table attacks (per-hash salt)

## Applies To

Bcrypt hashing is used for:
- Seller account passwords
- Buyer account passwords
- Admin account passwords

## Cost Factor

The bcrypt cost factor is set in `auth_service.go`. The Go `bcrypt` default is cost 10. The actual cost used by HUNTIQ is defined in the auth service code (not in `config.go` — it is hardcoded in the service layer).

A higher cost factor (e.g., 12) provides stronger protection at the cost of slightly higher CPU usage on login.

## OTP Storage

OTP handling is path-specific. Current normal SMS challenges created through `DualOTPRepo` store purpose-bound HMAC-SHA256 hashes and verify them with constant-time comparison. Legacy OTP repository paths use AES-256-GCM. Password recovery stores its own challenge in `verification_sessions`; National ID OTP is also a separate provider-bound session. The development OTP console is explicitly gated and holds its displayed test code in process memory; this is not a reason to decrypt production OTPs.

`OTP_ENCRYPT_KEY` is base64-decoded and must provide at least 32 bytes because legacy encryption and keyed hash operations still use `OTPCrypto`. It does not mean every OTP is encrypted.

The key validation at startup:
```go
otpKey := os.Getenv("OTP_ENCRYPT_KEY")
if len(otpKey) < 32 {
    log.Fatal("[FATAL] OTP_ENCRYPT_KEY environment variable is required and must be at least 32 characters long")
}
if _, err := base64.StdEncoding.DecodeString(otpKey); err != nil {
    log.Fatal("[FATAL] OTP_ENCRYPT_KEY must be a valid base64-encoded string")
}
```

## JWT Secret

The JWT signing secret is validated at startup:
```go
secret := os.Getenv("JWT_SECRET")
if secret == "" {
    log.Fatal("[FATAL] JWT_SECRET environment variable is required")
}
if len(secret) < 32 {
    log.Fatal("[FATAL] JWT_SECRET must be at least 32 characters long")
}
```

The JWT is signed using HS256 (HMAC-SHA256) with this secret. HS256 is a symmetric signature algorithm — the same key is used for signing and verification.

## Password Reset

The current phone recovery flow is separate from generic OTP verification. It stores a password-recovery session, enforces a rolling 3-hour request cooldown and 5-minute OTP window, limits verification attempts, then issues a short-lived single-use reset token. Password reset consumes that token and revokes active sessions. Admin recovery is a separate flow. Marketplace email verification is not part of this process.
