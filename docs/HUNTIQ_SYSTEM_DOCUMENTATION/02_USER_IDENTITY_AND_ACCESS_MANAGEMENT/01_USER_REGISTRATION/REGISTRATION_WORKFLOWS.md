# DOC-02-01-01 | Registration Workflows
**Document ID:** DOC-02-01-01 | **Pillar:** 02 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/service/auth_service.go` → `Register()`

## Marketplace Registration Flow
```
POST /api/auth/register (or /api/seller/register, /api/buyer/register)
  Fields: name, display_name, phone, email, password, role, referral_code, seller_preference
  
  1. ValidateEthiopianPhone() → reject Safaricom, bogus, foreign numbers
  2. IsPhoneBlocked() → reject if blocked
  3. ValidateAccountPassword(password, phone) → 6-digit PIN rules
  4. Role defaults to "seller"; buyers get role="seller" with capability=buyer
  5. HashPassword(bcrypt cost 12)
  6. Email: optional → auto-generate placeholder if missing
  7. checkExistingPhoneOnRegister() → prevent duplicate, handle pending
  8. Create user record
  9. Auto-send OTP immediately (or mark verified if OTP disabled globally)
  10. Link referral code if provided
  
  Return: user object (JWT issued after OTP verification)
```

## Admin Registration
Admin accounts cannot be created via `/api/auth/register`.  
Created via: `go run ./cmd/admin-recovery --action=bootstrap-owner` (first admin)  
Subsequent admins: `POST /api/admin/admins` (platform_owner only)

## Referral Integration
If `referral_code` present: async attribution via `ReferralTokenService.ProcessRegistrationReferral()`.  
On OTP verification completion: `LedgerService.CreditRegistrationReward()` to inviter.
