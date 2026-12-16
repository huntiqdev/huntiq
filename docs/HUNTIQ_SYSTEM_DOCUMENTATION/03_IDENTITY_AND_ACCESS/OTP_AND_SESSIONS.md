# OTP and Session Management
> Source-verified. 2026-12-10.

---

## OTP Lifecycle

### Generation
```
crypto/rand → 6 numeric digits
AES-256-GCM encrypt → hex string stored in otp_codes.otp_hash
Nonce: 12 bytes random, prepended to ciphertext
Key: OTP_ENCRYPT_KEY (env) → base64 decode → 32 bytes
```

### Storage (otp_codes table)
Fields: `phone/identifier`, `hashed_code` (AES-GCM cipher), `purpose`, `expires_at`, `used_at`, `attempt_count`

### Purposes
| Purpose | Trigger |
|---------|---------|
| `registration` | User registers |
| `login` | OTP-based login |
| `password_reset` | Password recovery |
| `upgrade` | Tier upgrade (normal SMS) |
| `nid_upgrade` | National ID OTP (separate partition) |

### Verification
```
1. Load otp_codes row by phone + purpose
2. OTPCrypto.DecryptOTP(stored cipher) → plain code
3. constant-time compare (crypto/subtle)
4. Mark used_at
5. Return success or error (otp_expired / otp_invalid / otp_locked)
```

### Cleanup
Worker `otp_cleanup_job` runs periodically to delete expired OTP rows.

---

## Session Management — Marketplace Users

**Table:** `user_refresh_tokens`

| Field | Purpose |
|-------|---------|
| `family_id` | UUID grouping all tokens in a rotation chain |
| `token_hash` | SHA-256 of the actual token |
| `parent_token_hash` | Previous token (for reuse detection) |
| `is_revoked` | Soft delete flag |
| `revocation_reason` | Audit trail |
| `expires_at` | Absolute expiry |
| `last_used_at` | Activity tracking |

**Security:** If a revoked token is reused → entire family invalidated (stolen token detection pattern).

---

## Session Management — Admin Users

**Table:** `admin_sessions`

| Field | Purpose |
|-------|---------|
| `session_token_hash` | HMAC of the session token |
| `portal` | Which console this session is scoped to |
| `role` | Admin role at session creation time |
| `device_id` | Authorized workstation ID |
| `ip_address` | Client IP at login |
| `idle_timeout_seconds` | 900 (executive) / 1800 (others) |
| `absolute_expires_at` | 4h (executive) / 12h (others) |
| `revoked_at` | Session revocation timestamp |
| `revocation_reason` | Why session was revoked |

**Admin JWT contains:** `session_id` + `session_token` — middleware validates both against DB on each request.

---

## Re-authentication Tokens

**Table:** `admin_reauth_tokens`

| Field | Purpose |
|-------|---------|
| `token_hash` | HMAC of one-time reauth token |
| `action_scope` | What operation this token authorizes |
| `expires_at` | 15 minutes |
| `used_at` | Single-use |

**Flow:** Admin requests sensitive action → system returns 428 Precondition Required → admin POSTs to `/api/admin/reauth/begin` + `/finish` → receives `X-Reauth-Token` → includes header → action proceeds.

---

## OTP Blocking

**Table:** `blocked_phones`

When a phone accumulates too many OTP failures within a window, it is added to `blocked_phones`. Future OTP requests return `phone_blocked` error immediately.

**Dev unblock:** `GET /api/dev/otp/unblock` (development mode only)

---

## Authentication Challenges (WebAuthn)

**Table:** `admin_credentials` (also stores challenges)

| Field | Purpose |
|-------|---------|
| `challenge` | WebAuthn server-side challenge |
| `ceremony_type` | registration / authentication / reauth |
| `session_data` | Serialized WebAuthn session JSON |
| `expires_at` | Challenge expiry |
| `used_at` | Single-use |
| `portal` | Which portal initiated the ceremony |
