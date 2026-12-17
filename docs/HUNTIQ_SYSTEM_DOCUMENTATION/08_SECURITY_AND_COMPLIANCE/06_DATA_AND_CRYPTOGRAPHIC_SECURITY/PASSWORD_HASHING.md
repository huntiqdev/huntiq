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

## OTP Encryption (Different from Password Hashing)

OTP codes are **encrypted** (not hashed) using AES-256-GCM. This is a deliberate design choice: OTP codes need to be verified against the user's submission, but unlike passwords, they also need to support inspection in development mode.

- Encryption key: `OTP_ENCRYPT_KEY` environment variable (base64-encoded, minimum 32 bytes)
- Algorithm: AES-256-GCM (authenticated encryption)
- OTP codes stored in `otp_codes` table (migration `023_otp_codes.sql`)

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

Password reset uses OTP verification rather than a time-limited email link. The flow:
1. User requests reset → OTP sent to registered phone number
2. User submits OTP → server verifies AES-decrypted OTP
3. User sets new password → bcrypt hashed and stored

This design means email is not required for password recovery.
