# OTP Authentication

**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED  
**Last reviewed:** 2026-12-19  
**Sources:** `backend/internal/service/auth_service.go`, `backend/internal/service/otp_dual_service.go`, `backend/internal/repository/otp_dual_repo.go`, `backend/internal/repository/recovery_repo.go`, `backend/cmd/api/routes.go`

## Current OTP paths

| Path | Current behavior | Storage and limits |
|------|------------------|--------------------|
| Normal account SMS OTP | Used for supported registration, login, phone change, and account security flows | The API injects `DualOTPRepo`; normal SMS OTPs are purpose-bound and hash-backed. The repository enforces expiry and verification-attempt limits. |
| National ID verification OTP | Bound to an identity-provider session and its returned phone | Stored as a separate National ID OTP session. Normal account purposes cannot use this channel. The official provider is unavailable until configured and authorized. |
| Password recovery | Separate phone recovery workflow | `verification_sessions` with `session_kind='password_recovery'`; a rolling 3-hour request cooldown, 5-minute OTP window, and bounded verification attempts. A successful OTP produces a short-lived single-use reset token. |
| Admin email OTP | Used by admin authentication and recovery paths | Uses the legacy email OTP repository path. Do not assume its storage or delivery implementation is identical to normal SMS OTP. |

The application still contains legacy OTP code alongside the newer paths. Claims that every OTP uses one repository, one delivery provider, or one storage format are inaccurate.

## Normal account flow

1. The client requests an OTP through the relevant authentication route.
2. The service validates the phone and purpose, creates a challenge through `DualOTPRepo`, and sends it through the configured SMS manager when available.
3. The client submits the code and the same purpose; verification enforces expiry, single-use state, and attempt limits.
4. National ID purposes are rejected by the normal SMS path and handled by the provider-bound identity flow.

SMS delivery configuration does not establish successful carrier delivery. Current integration evidence does not support an end-to-end delivery guarantee.

## Development OTP console

The former public `/api/dev/otp`, `/api/dev/otp/decrypt`, and `/api/dev/otp/unblock` interfaces are not current routes. The current console is registered only when both `APP_ENV=development` and `DEV_OTP_CONSOLE_ENABLED=true` are set. It is under authenticated admin routes and requires `development.otp.generate`.

The service also requires an allowlisted development test account and verifies that the database is isolated for development. Generated test codes are held in process memory, use the hash-backed OTP repository for verification, expire after five minutes, and are omitted from history records. This facility is for isolated development use only.

## Source of truth

- Normal and National ID service boundaries: `backend/internal/service/otp_dual_service.go`
- Normal challenge persistence and verification: `backend/internal/repository/otp_dual_repo.go`
- Recovery cooldown, OTP, and reset-token flow: `backend/internal/repository/recovery_repo.go`
- Development console gating: `backend/internal/config/config.go`, `backend/cmd/api/routes.go`, and `backend/internal/service/development_otp_service.go`
- Admin email OTP: `backend/internal/repository/user_repo.go` and `backend/internal/service/auth_service.go`

The legacy `UserRepo.generateOTP` path can add a phone to `blocked_phones` after five lifetime OTP requests. The newer normal SMS repository rejects already-blocked phones and separately locks a challenge for 30 minutes after five failed verifications. These are distinct limits; the legacy path is not the sole OTP implementation.
