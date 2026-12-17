# DOC-02-02-06 | Account Recovery
**Document ID:** DOC-02-02-06 | **Pillar:** 02 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/service/auth_service.go`, `backend/cmd/admin-recovery/main.go`

## Marketplace User Password Reset
```
POST /api/auth/forgot-password  → SendOTP(phone, "reset_password")
POST /api/auth/verify-recovery-otp  → VerifyOTP(phone, code, "reset_password")
POST /api/auth/reset-password  → HashPassword(newPIN), save, RevokeAllUserSessions
```

3-hour rolling cooldown enforced via `recovery_requests` table.

## Admin Recovery
```bash
# Generate emergency recovery token (valid 15 minutes)
go run ./cmd/admin-recovery --action=generate-recovery-token --user-id=ID
# → Use at: /executive-console/login?recovery=TOKEN
```

This creates a challenge token in `admin_credentials` table with 15-minute expiry.

## Password Change (Logged-in User)
```
PUT /api/seller/password  or  PUT /api/buyer/password
  Current password verified → new PIN validated → bcrypt → RevokeAllUserSessions
```
