# DOC-08-06-02 | Encryption Architecture

**Document ID:** DOC-08-06-02 | **Pillar:** 08 | **Status:** PARTIALLY_IMPLEMENTED | **Reviewed:** 2026-12-19  
**Source:** `backend/internal/security/otp_crypto.go`, `backend/internal/security/jwt.go`, `backend/internal/security/password.go`

---

## Cryptographic Primitives in Use

| Data | Algorithm | Key Source | Notes |
|------|-----------|-----------|-------|
| Normal SMS OTPs | HMAC-SHA256 | `OTP_ENCRYPT_KEY` via `OTPCrypto` | Current `DualOTPRepo` stores purpose-bound hashes; raw codes are not stored |
| Legacy OTP rows | AES-256-GCM | `OTP_ENCRYPT_KEY` env → 32 bytes | Legacy repository paths can encrypt codes; do not generalize this to all OTP flows |
| OTP and identity digests | HMAC-SHA256 | Same `OTP_ENCRYPT_KEY` | `HashOTP` binds category, identifier, and purpose; `HashIdentifier` provides keyed identity hashing |
| JWT signing | HS256 (HMAC-SHA256) | `JWT_SECRET` env | Min 32 chars enforced at startup |
| Passwords | bcrypt cost 12 | — | Adaptive hash, includes embedded salt |
| Refresh tokens | SHA-256 | — | Hash stored, raw never persisted |
| Admin session tokens | SHA-256 | — | Same as refresh tokens |
| Reauth tokens | SHA-256 | — | Single-use, 15-min expiry |
| National IDs | HMAC-SHA256 | `OTP_ENCRYPT_KEY` | `HashIdentifier(namespace, value)` |
| Referral tokens | `crypto/rand` hex | — | 48-byte random token |

## Legacy AES-256-GCM OTP Detail
- Key: base64-decoded `OTP_ENCRYPT_KEY`, first 32 bytes  
- Nonce: `io.ReadFull(rand.Reader, nonce)` — 12 bytes, prepended to ciphertext  
- Output format: `hex(nonce || ciphertext || 16-byte GCM authentication tag)`  
- Decryption failure returns: "OTP decryption failed — tampered or wrong key" (no key/IV leakage)

Normal SMS OTPs created by the active `DualOTPRepo` are HMAC-hash-backed and verified with constant-time comparison. Password recovery and National ID verification also use distinct session flows. The codebase therefore has more than one OTP storage path; `OTP_ENCRYPT_KEY` is not evidence that every OTP is encrypted.

## Missing Encryption Controls
| Gap | Priority |
|-----|---------|
| Database column-level encryption for PII | P2 |
| Backup encryption | P1 |
| Key rotation mechanism | P1 |
| Secrets vault (HashiCorp Vault / AWS KMS) | P1 |
