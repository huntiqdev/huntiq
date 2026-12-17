# DOC-08-06-02 | Encryption Architecture

**Document ID:** DOC-08-06-02 | **Pillar:** 08 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/security/otp_crypto.go`, `backend/internal/security/jwt.go`, `backend/internal/security/password.go`

---

## Cryptographic Primitives in Use

| Data | Algorithm | Key Source | Notes |
|------|-----------|-----------|-------|
| OTP codes | AES-256-GCM | `OTP_ENCRYPT_KEY` env → 32 bytes | Nonce: 12 bytes/crypto/rand |
| OTP HMAC | HMAC-SHA256 | Same `OTP_ENCRYPT_KEY` | For identity hashing |
| JWT signing | HS256 (HMAC-SHA256) | `JWT_SECRET` env | Min 32 chars enforced at startup |
| Passwords | bcrypt cost 12 | — | Adaptive hash, includes embedded salt |
| Refresh tokens | SHA-256 | — | Hash stored, raw never persisted |
| Admin session tokens | SHA-256 | — | Same as refresh tokens |
| Reauth tokens | SHA-256 | — | Single-use, 15-min expiry |
| National IDs | HMAC-SHA256 | `OTP_ENCRYPT_KEY` | `HashIdentifier(namespace, value)` |
| Referral tokens | `crypto/rand` hex | — | 48-byte random token |

## AES-256-GCM OTP Detail
- Key: base64-decoded `OTP_ENCRYPT_KEY`, first 32 bytes  
- Nonce: `io.ReadFull(rand.Reader, nonce)` — 12 bytes, prepended to ciphertext  
- Output format: `hex(nonce || ciphertext || 16-byte GCM authentication tag)`  
- Decryption failure returns: "OTP decryption failed — tampered or wrong key" (no key/IV leakage)

## Missing Encryption Controls
| Gap | Priority |
|-----|---------|
| Database column-level encryption for PII | P2 |
| Backup encryption | P1 |
| Key rotation mechanism | P1 |
| Secrets vault (HashiCorp Vault / AWS KMS) | P1 |
