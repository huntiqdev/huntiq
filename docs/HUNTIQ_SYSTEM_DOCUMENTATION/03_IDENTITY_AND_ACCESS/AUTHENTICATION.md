# Authentication System
> All authentication mechanisms. Source-verified. 2026-12-10.

---

## Authentication Methods Summary

| Method | Used By | File |
|--------|---------|------|
| JWT (HS256) | All users | `internal/security/jwt.go` |
| OTP via SMS | Marketplace users | `internal/service/otp_dual_service.go` |
| Password + OTP | Admin bootstrap / password login | `internal/service/auth_service.go` |
| WebAuthn (FIDO2 passkey) | Admin accounts only | `internal/security/webauthn.go` |
| Refresh token rotation | Marketplace sessions | `user_refresh_tokens` table |
| Admin server session | Admin sessions | `admin_sessions` table |

---

## JWT Details

**Algorithm:** HS256  
**Secret:** `JWT_SECRET` env var (min 32 chars)  
**Marketplace token:** 15 minutes  
**Admin token:** 12 hours  

Claims include: UserID, Role, AdminRole, BuyerTier, MembershipTier, Capabilities[], SessionID (admin), SessionToken (admin).

The `buyer` capability is **always injected** for all non-admin registered users.

---

## OTP Flow (Marketplace Users)

```
1. POST /api/auth/register OR /api/auth/otp/send
   → ValidateEthiopianPhone() → reject bogus/Safaricom
   → Generate 6-digit code via crypto/rand
   → AES-256-GCM encrypt → store in otp_codes
   → SMS delivery via SMSManager
2. POST /api/auth/otp/verify
   → Decrypt stored code → constant-time compare
   → Mark user otp_verified=true
3. POST /api/auth/otp/login
   → Same verify → issue JWT
```

**OTP partitioning:** Normal SMS OTPs and National ID OTPs stored in separate DB partitions (`NormalSMSOTPService` vs `NationalIDOTPService`).

---

## Registration Flow

```
POST /api/auth/register
  Fields: name, display_name, phone, business_name, email, password,
          role, referral_code, seller_preference, national_id, fin,
          legal_name, buyer_tier, payment_method
  
  1. ValidateEthiopianPhone()
  2. ValidatePassword() (6-digit PIN rules)
  3. CheckExistingPhone() — handle pending OTP registrations
  4. HashPassword (bcrypt cost 12)
  5. Insert into users table
  6. Auto-send OTP (unless OTP disabled in platform_settings)
  7. Link referral if referral_code present
  Return: user object (JWT issued after OTP verification)
```

---

## Password Login Flow

```
POST /api/auth/login
  1. Find user by phone
  2. bcrypt.CompareHashAndPassword
  3. Check is_active && !is_banned
  4. Issue JWT
```

---

## Refresh Token Rotation

**Table:** `user_refresh_tokens`  
**Security model:** Family-based rotation — if a revoked token is reused, the entire family is invalidated (stolen token detection).

Fields: `user_id`, `family_id` (uuid), `token_hash`, `parent_token_hash`, `is_revoked`, `revocation_reason`, `expires_at`

---

## Admin Authentication (WebAuthn)

```
Bootstrap (first time):
  go run ./cmd/admin-recovery --action=bootstrap-owner
  → Creates admin with random bcrypt-hashed password
  → Must enroll passkey immediately after first login

Normal login:
  POST /api/admin/passkeys/login/begin  → assertion challenge
  POST /api/admin/passkeys/login/finish → verify → create admin_sessions entry → issue admin JWT

Re-auth (sensitive operations):
  POST /api/admin/reauth/begin
  POST /api/admin/reauth/finish → X-Reauth-Token issued → 15 min validity
```

---

## Session Validation Middleware (`RequireAuth`)

Order of validation:
1. Extract Bearer token from `Authorization` header
2. Parse JWT → validate signature + expiry
3. Check `is_active` on user record
4. For admin tokens: validate `admin_sessions` record
5. Set locals: `userID`, `role`, `adminRole`, `portal`, `claims`

`OptionalAuth`: same as RequireAuth but does not reject on failure — sets anonymous context.

---

## Maintenance Mode

The `RequireNoMaintenance` middleware checks platform_settings for active maintenance. Exempt paths bypass this check.

---

## HttpOnly Cookie Session (Frontend BFF)

The frontend uses an API proxy (`/api/*` → backend via `next.config.js` rewrite). Session is stored as HttpOnly cookie — the JWT is never accessible to JavaScript. This protects against XSS token theft.

The `auth/session` Next.js route handler establishes the cookie after login.
