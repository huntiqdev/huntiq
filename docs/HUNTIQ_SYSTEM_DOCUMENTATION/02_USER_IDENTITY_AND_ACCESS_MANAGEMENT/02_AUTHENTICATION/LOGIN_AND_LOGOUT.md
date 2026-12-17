# DOC-02-02-02 | Login and Logout
**Document ID:** DOC-02-02-02 | **Pillar:** 02 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/service/auth_service.go`, `backend/internal/service/session_service.go`

## Marketplace Login (Phone + PIN)
```
POST /api/auth/login  or  /api/seller/login  or  /api/buyer/login
  1. Find user by phone (or email for admin)
  2. CheckPassword(hash, PIN)
  3. Check is_active && !is_banned
  4. If OTP required globally and !otp_verified → reject
  5. GenerateJWTWithProfile() → 15-min access token
  6. CreateSession() → refresh token + CSRF token
  7. SetAuthCookies() → 3 HttpOnly cookies + 1 JS-readable CSRF
```

## OTP Login (Phone + OTP)
```
POST /api/auth/otp/login
  1. VerifyOTP(phone, code, "login")
  2. GetByPhoneAndRole()
  3. SetOTPVerifiedForRole()
  4. GenerateJWTWithProfile()
```

## Admin Login
```
POST /api/admin/login  (Step 1: email+PIN)
  → Dev mode: direct JWT + session
  → Production: sends email OTP

POST /api/admin/login/verify  (Step 2: OTP)
  → VerifyEmailOTP() → CreateAdminSession() → GenerateAdminJWT()
```

## Logout
```
POST /api/auth/logout         → RevokeSession(refreshToken, "logout")
POST /api/auth/logout-all     → RevokeAllUserSessions(userID, "logout_all")
```

Logout clears all 5 cookies: huntiq_session, hm_token, huntiq_refresh, huntiq_csrf, hm_admin_session.

## Token Refresh
```
POST /api/auth/refresh
  → RotateSession(rawRefreshToken) 
  → New access + refresh + CSRF tokens
  → 10s grace window for concurrent tabs
```
