# DOC-02-01-04 | Registration State Management
**Document ID:** DOC-02-01-04 | **Pillar:** 02 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Pending State
After registration but before OTP verification:
- `users.otp_verified = false`
- User cannot log in if OTP is globally required
- Returns `"otp_pending: phone not verified"` on login attempt

## Re-registration on Same Phone
If phone exists and `otp_verified = false`:
- Updates the pending row with new credentials (password, name, email)
- Returns `"otp_pending: ... — resend OTP"` error
- Does NOT create a duplicate row

If phone exists and `otp_verified = true`:
- Returns `"phone number already registered — please sign in"`

## Unverified User Cleanup
Background worker `StartUnverifiedUserCleanup` deletes accounts that:
- Were registered but never completed OTP verification
- After a configured inactivity period
- Schedule: 5-minute startup delay, then periodic
