# HUNTIQ Security Architecture
> Every security control implemented in the codebase. Source-verified. 2026-12-10.

---

## 1. JWT (JSON Web Tokens)

**File:** `backend/internal/security/jwt.go`  
**Library:** `github.com/golang-jwt/jwt/v5`

### Token Configuration
| Parameter | Value | Source |
|-----------|-------|--------|
| Algorithm | HS256 (HMAC-SHA256) | `jwt.SigningMethodHS256` |
| Marketplace token expiry | 15 minutes | `now.Add(15 * time.Minute)` |
| Admin token expiry | 12 hours | `now.Add(12 * time.Hour)` |
| Secret minimum length | 32 characters | `config.go` Load() validation |
| Secret env var | `JWT_SECRET` | Required, fatal if missing |

### JWT Claims Structure (`security.Claims`)
```go
UserID           int      // User database ID
Name             string   // Display name
Phone            string   // E.164 phone number
Role             string   // "seller" | "admin"
AdminRole        string   // 30-role admin sub-role
BuyerTier        string   // "normal" | "gold" | "premium" | "ultra"
MembershipTier   string   // unified tier
DisplayName      string
SellerPreference string   // "sale" | "rent" | "both"
Capabilities     []string // ["buyer","seller","landlord",...]
SessionID        int      // admin_sessions.id
SessionToken     string   // bound admin session
```

### Token Generation Functions
| Function | Use Case |
|----------|---------|
| `GenerateJWT()` | Basic marketplace token |
| `GenerateJWTWithTier()` | Includes buyer tier |
| `GenerateJWTFull()` | Includes all profile fields |
| `GenerateJWTWithCapabilities()` | Explicit capability list |
| `GenerateJWTWithProfile()` | Full profile + capabilities |
| `GenerateAdminJWT()` | Admin-bound to server session |
| `ParseJWT()` | Verify and decode any token |

### Capability Resolution
- If `Capabilities` array present in token → authoritative (no fallback)
- Legacy fallback (tokens without capabilities): role-based inference
- `buyer` is always injected for all non-admin accounts

---

## 2. OTP (One-Time Password)

**Files:** `backend/internal/security/otp_crypto.go`, `backend/internal/service/otp_dual_service.go`

### OTP Storage — Two Modes
| Mode | Storage | Use Case |
|------|---------|---------|
| AES-256-GCM encrypted | `otp_codes` table | Standard SMS OTP |
| HMAC-SHA256 hashed | `otp_codes` table | National ID OTP |

### AES-256-GCM Encryption (`EncryptOTP`)
```
Key:         OTP_ENCRYPT_KEY (env) → base64 decoded → 32 bytes → AES-256
Nonce:       12 bytes from crypto/rand
Output:      hex(nonce || ciphertext || 16-byte GCM tag)
Storage:     hex string in otp_codes.otp_hash
```

### HMAC-SHA256 Hashing (`HashOTP`)
```
Input:    HMAC-SHA256(key, category|identifier|purpose|plainCode)
Output:   hex string
Verify:   constant-time comparison (crypto/subtle)
```

### Identity Hashing (`HashIdentifier`)
```
Input:    HMAC-SHA256(key, namespace:value)
Use:      Hash National ID numbers for storage without reversibility
```

### OTP Dual Service — Two Partitioned Services
| Service | Purpose | Table partition |
|---------|---------|----------------|
| `NormalSMSOTPService` | Phone login/registration OTP | Normal SMS partition |
| `NationalIDOTPService` | Fayda/NIDP upgrade OTP | National ID partition |

### OTP Security Rules
- **Phone validation first** — bogus/sequential numbers rejected before OTP sent
- **Rate limiting** — via `pkg/validations/otp_limiter.go`
- **Phone blocking** — after excessive failures, phone goes to `blocked_phones` table
- **Dev mode logging** — OTP printed to console when `APP_ENV=development`
- **Dev endpoints** — `/api/dev/otp`, `/api/dev/otp/decrypt` gated by devMode flag

---

## 3. Password Security

**File:** `backend/internal/security/password.go`

### Hashing
```go
bcrypt.GenerateFromPassword([]byte(plain), 12) // cost=12 (above recommended 10)
bcrypt.CompareHashAndPassword(hash, plain)
```
- bcrypt cost 12 is used (financial application hardening above default cost 10)

### Random Password Generation
- `crypto/rand` → 16 random bytes → hex encoded → 32-char password
- Panics if `crypto/rand` unavailable (intentional — no weak fallback)

### Password Validation Rules (`pkg/validations/password.go`)

**Marketplace users (6-digit PIN):**
1. Exactly 6 numeric digits
2. Cannot match any 6-digit substring of user's phone (forward or reversed)
3. No consecutive increasing sequence (123456)
4. No consecutive decreasing sequence (654321)
5. No digit repeated more than 2 times
6. At least 3 distinct digits
7. **Error keys returned** (not plain text — localized by frontend)

**Admin/staff passwords (8+ characters):**
1. Minimum 8 characters
2. At least 1 uppercase letter
3. At least 1 lowercase letter
4. At least 1 digit

---

## 4. WebAuthn / FIDO2 Passkeys

**Files:** `backend/internal/security/webauthn.go`, `frontend/src/lib/webauthn.ts`  
**Library:** `github.com/go-webauthn/webauthn v0.18.2`  
**Used for:** Admin accounts only (not marketplace users)

### Configuration
```go
RPDisplayName:          "HUNTIQ Platform Governance"
RPID:                   derived from FRONTEND_URL hostname
RPOrigins:              [FRONTEND_URL, ALLOW_ORIGIN]
AttestationPreference:  PreferNoAttestation
UserVerification:       VerificationRequired  // Enterprise strict
```

### Supported Authenticators
- Platform: Touch ID, Face ID, Windows Hello, Android Biometrics
- Roaming: YubiKey, Titan security keys
- Biometric data never leaves the device — only public key assertion transmitted

### WebAuthn Ceremonies
| Ceremony | Backend Endpoint | Purpose |
|----------|-----------------|---------|
| Registration Begin | `POST /api/admin/passkeys/register/begin` | Generate challenge |
| Registration Finish | `POST /api/admin/passkeys/register/finish` | Verify + persist passkey |
| Login Begin | `POST /api/admin/passkeys/login/begin` | Generate assertion challenge |
| Login Finish | `POST /api/admin/passkeys/login/finish` | Verify + create session |

### Admin Auth Throttling
- Tracks failed attempts in `admin_credentials` table
- `CountRecentFailedAttempts(5 minutes window)` checked before every ceremony
- Failed attempts recorded with IP, portal, timestamp

---

## 5. Admin Session Management

**File:** `backend/internal/service/admin_auth_service.go`  
**Table:** `admin_sessions`

| Portal | Idle Timeout | Absolute Timeout |
|--------|-------------|-----------------|
| Executive | 15 minutes | 4 hours |
| All others | 30 minutes | 12 hours |

### Session Binding
- Admin JWT contains `session_id` and `session_token`
- Server validates session against `admin_sessions` table on each request
- Session revocable: `POST /api/admin/auth/session/revoke`
- Device-bound: `admin_workstations` tracks authorized computers

### Re-authentication (`RequireReauth`)
- High-risk admin operations require fresh `X-Reauth-Token` header
- Token issued via `POST /api/admin/reauth/begin` + `finish`
- Stored in `admin_reauth_tokens` with action scope and 15-min expiry

---

## 6. CSRF Protection

**File:** `backend/internal/middleware/middleware.go`  
**Function:** `CSRFProtect(CSRFConfig{...})`

### Configuration
```go
CookieName:      "huntiq_csrf"
HeaderName:      "X-CSRF-Token"
Secure:          !DevMode  // HTTPS-only in production
IsOriginAllowed: config.IsAllowedOrigin
ExemptPaths:     [webhooks, callbacks, AI endpoints]
```

### Exempt paths (CSRF not required)
- `/api/chapa/webhook`
- `/api/telebirr/webhook`
- `/api/cbe/webhook`
- `/api/webhooks`
- `/api/payments/webhook`
- `/api/identity/callback`
- `/api/ai/chat`
- `/api/ai/translate`
- `/api/ai/health`

---

## 7. Ethiopia GeoBlock

**File:** `backend/internal/middleware/geoblock.go`  
**Toggle:** `ENABLE_ETHIOPIA_GEOBLOCK` env var (default: `false`)

### Logic
```
1. DevMode → bypass (always allow)
2. EnabledCheck() == false → bypass
3. Static exemptions: /, /health, /api/health, webhooks
4. Admin routes /api/admin/* → bypass (protected by MFA, not IP)
5. Read CF-IPCountry || X-Country-Code || X-Geo-Country header
6. If header present AND != "ET" → 403 with support contact
7. Private/loopback IPs → allow
```

### Headers Respected
- `CF-IPCountry` (Cloudflare)
- `X-Country-Code` (generic reverse proxy)
- `X-Geo-Country` (custom WAF)

---

## 8. Phone Validation

**File:** `backend/pkg/validations/phone.go`

### Rules
1. Accepts: `09XXXXXXXX`, `+2519XXXXXXXX`, `2519XXXXXXXX`, `002519XXXXXXXX`, `9XXXXXXXX`
2. Rejects: Safaricom `07...` numbers (intentional platform decision)
3. Rejects: foreign country codes (non-+251)
4. Normalizes to: `+2519XXXXXXXX` format
5. Bogus detection (IsBogusEthiopianPhone):
   - All identical suffix digits (900000000, 911111111)
   - Fewer than 3 unique digits
   - Any digit appears 6+ times
   - Two digits each appear 4+ times
   - 4+ consecutive identical digits
   - Ascending/descending sequence of 6+
   - Repetitive block patterns (12121212)
   - **Exempt:** seeded test phones (911000000, 911223344)

---

## 9. Rate Limiting

**File:** `backend/cmd/api/routes.go`  
**Library:** `github.com/gofiber/fiber/v2/middleware/limiter`

| Limiter | Routes | Limit |
|---------|--------|-------|
| `aiLimiter` | `/api/ai/chat`, `/api/ai/translate` | 30 req/min per IP |
| `authLimiter` | Login, register, password reset | Configurable |
| `otpLimiter` | OTP send/verify | Configurable |
| `publicLimiter` | Contact, general public | Configurable |

---

## 10. Request Logging and Tracing

**File:** `backend/internal/middleware/middleware.go`

| Middleware | Function | Output |
|-----------|---------|--------|
| `RequestLogger` | Log method, path, status, latency, IP | Structured log |
| `CorrelationID` | Attach X-Request-ID | UUID on every request |

---

## 11. SSRF Protection

**File:** `backend/internal/handler/upload_ssrf_test.go` (deleted), `upload_handler.go`  
**Function:** `sanitizeExternalURL()` in `product_service.go`

- External URLs in listings validated and sanitized
- Private IPs rejected in image URL allowlist (`isAllowedImageURL`)
- Upload directory restricted to `UPLOAD_DIR` config path

---

## 12. Admin Security Zones

**Tables:** `admin_security_zones`, `admin_security_zone_assignments`  
**Endpoints:** `GET /admin/security/zones`, `POST /admin/security/zones/assign`  
**Guard:** `RequirePortal("security")` on all zone management endpoints

---

## 13. Audit Logging

**Table:** `audit_logs`  
**All admin actions** are logged with:
- `actor_user_id`, `action` (from `admin_action` enum), `target_user_id`, `product_id`
- `details` (jsonb), `ip_address`, `created_at`
- Immutable — no DELETE endpoint exists on audit_logs

### Admin Action Enum Values
`approve` · `reject` · `flag` · `edit` · `delete` · `note` · `activate` · `deactivate` · `tier_change` · `permission_change` · `create` · `setting_change` · `invitation`

---

## 14. Known Security Issues

> See `ADMIN_ISSUES.md` for full details with ISSUE-01 through ISSUE-12.

| Issue | Severity | Pages |
|-------|----------|-------|
| 5 admin pages have no page-level auth guard — URL bypass possible | 🔴 Critical | trust-safety, verification, appeals, refunds, operations |
| `hr_director` and `finance_director` blocked by frontend but allowed by backend | 🟡 Medium | /executive-console |
| `vip_account_director` blocked by frontend but allowed by backend | 🟡 Medium | /platform-console |
| `/admin/dashboard` shows hardcoded fake data for all roles | 🟡 Medium | /admin/dashboard |
| Maintenance mode: no active implementation found in routes | ❓ Unverified | — |
