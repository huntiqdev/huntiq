# Account Recovery

**Document ID:** DOC-02-02-06  
**Pillar:** 02 — User Identity and Access Management  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Marketplace password recovery

The current recovery routes are registered in `backend/cmd/api/routes.go`:

1. `POST /api/auth/forgot-password` requests a phone OTP.
2. `POST /api/auth/verify-recovery-otp` verifies the challenge and issues a short-lived, single-use reset authorization token.
3. `POST /api/auth/reset-password` consumes that token, updates the password hash, and revokes existing user sessions.

`RecoveryRepo` stores recovery challenges in `verification_sessions` with `session_kind='password_recovery'`. The current source enforces a three-hour request cooldown, five-minute OTP validity, and a maximum of five attempts; successful OTP verification creates a hashed reset token with a 15-minute expiry. These are source-level rules; full delivery and production behavior are not verified here.

## Authenticated password change

Authenticated buyer and seller password-change routes require the current credential, validate the replacement, update the password hash, and revoke user sessions. See the auth handler/service for current error and revocation behavior.

## Administrator emergency recovery

The `backend/cmd/admin-recovery` utility supports a `generate-recovery-token` action for an existing administrator. It stores a hashed, time-limited challenge in `admin_credentials` and writes an audit record. This is an operational CLI path, not the marketplace user's password-recovery table or workflow. Use the current recovery runbook and do not place generated tokens in documentation or source control.

## Source and limitations

Source anchors: `backend/internal/handler/auth_handler.go`, `backend/internal/service/auth_service.go`, `backend/internal/repository/recovery_repo.go`, `backend/cmd/admin-recovery/main.go`, and `backend/cmd/api/routes.go`. Email-based recovery delivery and end-to-end OTP delivery are not established. See [OTP security](../../08_SECURITY_AND_COMPLIANCE/04_IDENTITY_AND_ACCESS_SECURITY/OTP_AND_VERIFICATION_SECURITY.md) and the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
