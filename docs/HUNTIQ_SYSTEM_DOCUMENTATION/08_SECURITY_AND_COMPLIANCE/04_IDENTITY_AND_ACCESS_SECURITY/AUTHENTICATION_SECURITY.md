# DOC-08-04-01 | Authentication Security

**Document ID:** DOC-08-04-01  
**Pillar:** 08 — Security and Compliance  
**Domain:** Identity and Access Security  
**Implementation Status:** IMPLEMENTED  
**Version:** 1.0  
**Last Reviewed:** 2026-12-10  
**Source:** `backend/internal/service/auth_service.go`, `backend/internal/service/session_service.go`, `backend/internal/security/jwt.go`

---

## 1. Purpose

Specification of every authentication mechanism in HUNTIQ, the security properties of each, known weaknesses, and future requirements.

---

## 2. Authentication Methods Summary

| Method | Used By | Implementation Status |
|--------|---------|----------------------|
| Phone + PIN (bcrypt) | Marketplace users | ✅ IMPLEMENTED |
| OTP (phone SMS) | Phone verification, password reset | ✅ IMPLEMENTED |
| Email + Password (bcrypt) | Admin step 1 | ✅ IMPLEMENTED |
| Email OTP (2FA) | Admin step 2 (production) | ✅ IMPLEMENTED |
| WebAuthn/FIDO2 Passkey | Admin only (after enrollment) | ✅ IMPLEMENTED |
| Refresh token rotation | Marketplace session continuity | ✅ IMPLEMENTED |
| Admin server session | Admin session continuity | ✅ IMPLEMENTED |
| LinkedIn OAuth | — | 🚫 NOT_IMPLEMENTED |

---

## 3. JWT Architecture

**Algorithm:** HS256 (HMAC-SHA256)  
**Secret:** `JWT_SECRET` env var — minimum 32 characters enforced at startup  
**Library:** `github.com/golang-jwt/jwt/v5`

### Token Lifetimes
| Token Type | Lifetime | Note |
|-----------|---------|------|
| Marketplace access token | 15 minutes | Renewed via refresh token rotation |
| Admin access token | 12 hours | Server-validated against `admin_sessions` on every request |

### JWT Claims Structure
```go
type Claims struct {
    UserID           int
    Name             string
    Phone            string
    Role             string   // "seller" or "admin"
    AdminRole        string   // 30+ sub-roles
    BuyerTier        string   // normal/gold/premium/ultra
    MembershipTier   string
    DisplayName      string
    SellerPreference string
    Capabilities     []string // buyer, seller, landlord, renter, ...
    SessionID        int      // admin only — references admin_sessions.id
    SessionToken     string   // admin only
    jwt.RegisteredClaims      // ExpiresAt, IssuedAt, NotBefore
}
```

### Security Properties
- Capability array in token is **authoritative** — legacy role fallback only for tokens without capabilities
- For admin tokens: `SessionID` and `SessionToken` enable server-side validation
- Admin role used in token is **overridden by live DB value** in `RequireAuth` middleware — stale role cannot persist after DB change
- `buyer` capability always injected for all non-admin accounts at token generation time

### Weakness
- HS256 is a symmetric algorithm — the secret must be tightly guarded; compromise allows token forgery
- No key rotation mechanism currently implemented — **future requirement**

---

## 4. Admin Authentication (Two-Factor)

**Files:** `auth_service.go` → `AdminLoginStep1`, `AdminLoginStep2`

### Step 1 — Email + Password
1. `repo.GetAdminByEmail(ctx, req.Email)` — email must resolve to `role="admin"`
2. `security.CheckPassword(u.PasswordHash, req.Password)` — bcrypt
3. Portal validation if `req.Portal` specified
4. **Dev mode:** direct JWT + session issued (no MFA)
5. **Production:** `SendEmailOTP(ctx, email, "login")` dispatched; email returned for step 2

### Step 2 — Email OTP verification
1. `repo.VerifyEmailOTP(ctx, email, code, "login")`
2. Portal auto-assigned from admin role
3. Session created via `sessionCreator(ctx, userID, portal, ip, ua, "")`
4. `security.GenerateAdminJWT(userID, adminRole, sessionID, sessionToken, secret)` — 12h lifetime
5. Returns JWT + raw session token (cookie set by handler)

### Session Revocation on Login
- Admin login does NOT automatically revoke previous sessions
- Explicit revocation: `POST /api/admin/auth/session/revoke`
- Global revocation: `RevokeAllSessions(userID, reason)` — called on password change, suspension

---

## 5. WebAuthn / FIDO2 Passkey

**File:** `backend/internal/security/webauthn.go`  
**Library:** `github.com/go-webauthn/webauthn v0.18.2`  
**Used by:** Admin accounts only

### Configuration
```go
RPDisplayName:          "HUNTIQ Platform Governance"
RPID:                   derived from FRONTEND_URL hostname (DeriveRPID)
RPOrigins:              [FRONTEND_URL, AppBaseURL, http://localhost:3000, http://localhost:8080]
AttestationPreference:  PreferNoAttestation
UserVerification:       VerificationRequired  // Enterprise strict
```

### Supported Authenticators
- Platform: Touch ID, Face ID, Windows Hello, Android Biometrics
- Hardware: YubiKey, Titan security keys
- **Biometric data never transmitted** — only cryptographic assertion leaves device

### Passkey Registration Flow
```
POST /api/admin/passkeys/register/begin  → BeginPasskeyRegistration() → challenge stored in admin_credentials
POST /api/admin/passkeys/register/finish → FinishPasskeyRegistration() → passkey stored in admin_passkeys
```

### Passkey Login Flow
```
POST /api/admin/passkeys/login/begin  → BeginPasskeyLogin() → assertion challenge
POST /api/admin/passkeys/login/finish → FinishPasskeyLogin() → verify → create admin_sessions → issue JWT
```

### Throttling
`CheckThrottling(ctx, identifier, ip)` — counts recent failed attempts in 5-minute window  
Failed attempt recorded: `RecordAuthResult(ctx, identifier, ip, portal, false, reason)`

---

## 6. Refresh Token Security

**File:** `backend/internal/service/session_service.go`

### Key Properties
| Property | Value | Purpose |
|----------|-------|---------|
| Token generation | `crypto/rand` → 32 bytes → hex | Cryptographically random |
| Storage | SHA-256 hash in `user_refresh_tokens` | Raw token never persisted |
| Family ID | UUID assigned at session creation | Tracks rotation lineage |
| Lifetime | 7 days | Configurable in `SessionService` |
| Reuse detection | Consuming revoked token → revoke entire family | Stolen token detection |
| Concurrent grace | 10 seconds | Allows two tabs to rotate simultaneously |

### Rotation Algorithm
1. Hash input token; look up in DB
2. If `IsRevoked`:
   - Within 10s and reason=`"rotated"` → issue new access token, return same refresh token
   - Otherwise → `RevokeFamily(familyID, "reuse_detected")` + error `ErrRefreshTokenReused`
3. If expired → `ErrRefreshTokenExpired`
4. If user inactive → `ErrUserInactive`
5. Atomic rotation: `RotateRefreshToken(oldID, newRecord)` — marks old as revoked=`"rotated"`, inserts new

### CSRF Integration
- Anti-CSRF token generated alongside access + refresh tokens
- Cookie `huntiq_csrf` set with `HttpOnly=false` — intentionally JS-readable
- JavaScript reads cookie value, includes in `X-CSRF-Token` request header
- Middleware validates header matches cookie
- Protects against cross-site form submission attacks

---

## 7. Cookie Security Configuration

| Cookie | HttpOnly | Secure (prod) | SameSite | Max-Age |
|--------|---------|----------------|---------|---------|
| `huntiq_session` | ✅ Yes | ✅ Yes | Lax | 15 min |
| `hm_token` | ✅ Yes | ✅ Yes | Lax | 15 min |
| `huntiq_refresh` | ✅ Yes | ✅ Yes | Lax | 7 days |
| `huntiq_csrf` | ❌ No (intentional) | ✅ Yes | Lax | 7 days |
| `hm_admin_session` | ✅ Yes | ✅ Yes | Lax | (admin session) |

**Dev mode:** Secure=false (HTTP allowed on localhost)

---

## 8. Known Limitations

| Limitation | Impact | Recommendation |
|-----------|--------|----------------|
| No JWT key rotation | Secret compromise = all tokens invalid | Implement key versioning (P2) |
| Email OTP via log-only in missing email config | Admin could be locked out | Inject real EmailSender in production (P0) |
| Admin login does not revoke previous sessions | Multiple concurrent admin sessions possible | Add session limit per admin (P2) |
| No MFA for marketplace users | Lower security for marketplace accounts | OTP on login = 2FA (already OTP-based) |
| No biometric for marketplace users | — | Mobile app + biometric future (P3) |
