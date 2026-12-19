# Phone and Email Verification

**Document ID:** DOC-02-01-03 | **Pillar:** 02 | **Status:** PARTIALLY_IMPLEMENTED | **Reviewed:** 2026-12-19  
**Source:** `backend/internal/service/auth_service.go`, `backend/internal/service/otp_dual_service.go`, `backend/internal/repository/otp_dual_repo.go`

## Phone Verification via OTP
1. The client starts or resends verification through the authentication flow.
2. Normal SMS OTP challenges use the injected `DualOTPRepo` in the API process, with purpose-bound hash verification and expiry/attempt limits.
3. Registration state is updated after successful verification.
4. National ID OTPs use a separate provider-bound session and cannot be substituted for normal account OTPs.

## Email Verification
Email is optional for marketplace users; the current account flow does not provide a marketplace email verification process. Admin email OTP uses a separate legacy repository path.

## Delivery status

Normal SMS delivery is attempted through the configured SMS manager. The integration does not provide verified end-to-end carrier delivery evidence. Admin email OTP is a separate flow; do not infer its delivery behavior from the normal SMS implementation.

## Development OTP console

The former public `/api/dev/otp` routes are removed. The current console is available only in development when `DEV_OTP_CONSOLE_ENABLED=true`, through authenticated admin routes, with the `development.otp.generate` permission, an allowlisted test account, and an isolated development database.
