# DOC-02-01-03 | Phone and Email Verification
**Document ID:** DOC-02-01-03 | **Pillar:** 02 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/service/auth_service.go` → `SendOTP()`, `VerifyOTP()`

## Phone Verification via OTP
1. OTP auto-sent on registration (unless OTP globally disabled)
2. `POST /api/auth/otp/send` — resend if needed
3. `POST /api/auth/otp/verify` — verify code
4. On success: `users.otp_verified = true`, `users.phone_verified_at = now()`
5. OTP stored encrypted (AES-256-GCM) in `otp_codes` table
6. Valid purposes: register, login, reset_password, phone_change, account_security
7. After 5 failures: phone added to `blocked_phones`

## Email Verification
Email is **optional** for marketplace users. No email verification flow for them.  
If email omitted: placeholder `{role}_{4randhex}@noemail.local` generated.  
Admin accounts require email (used for 2FA OTP delivery).

## OTP Delivery Gateway
Configured via DB setting `otp_gateway`:
- `log` (default): OTP code visible in server logs only
- `sms`: delivered via SMSManager
- `email`: delivered via EmailSender (if configured)

## Dev Mode
`GET /api/dev/otp?phone=...` — view latest OTP for a phone number (dev only)
