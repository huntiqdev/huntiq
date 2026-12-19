# OTP and Verification Security

**Document ID:** DOC-08-04-03  
**Pillar:** 08 — Security and Compliance  
**Domain:** Identity and Access Security  
**Implementation status:** PARTIALLY_IMPLEMENTED  
**Last reviewed:** 2026-12-19  
**Sources:** `backend/internal/service/otp_dual_service.go`, `backend/internal/repository/otp_dual_repo.go`, `backend/internal/repository/recovery_repo.go`, `backend/internal/service/development_otp_service.go`, `backend/cmd/api/routes.go`

## OTP channel boundaries

| Flow | Boundary and implementation |
|------|-----------------------------|
| Normal SMS OTP | Purpose-bound challenge created and verified by `DualOTPRepo`; this path uses stored hashes. |
| National ID OTP | Separate provider-bound OTP session. It cannot be used for normal account purposes. The official identity provider is unavailable pending integration access and configuration. |
| Password recovery | Separate `verification_sessions` flow with a 3-hour request cooldown, 5-minute OTP window, limited attempts, and a short-lived single-use reset token. |
| Admin email OTP | Legacy repository path; its storage and delivery are distinct from the newer normal SMS path. |

The repository contains multiple OTP implementations. Security statements must be scoped to the path being discussed; there is no single store, cryptographic format, or delivery guarantee for every OTP flow.

## Verification controls

- Normal SMS OTP purposes are validated and checked against the requested channel.
- The normal repository enforces expiry, single use, and a maximum of five verification attempts before a 30-minute lock.
- The normal repository rejects phones already present in `blocked_phones`; a legacy `UserRepo.generateOTP` path can add a phone there after five lifetime OTP requests. That global block and the newer per-challenge lock are separate controls.
- National ID sessions are bound to the user, identity session, provider-returned phone, and purpose.
- Password recovery enforces a rolling 3-hour cooldown; codes are valid for 5 minutes and verification attempts are bounded.
- Password reset consumes a short-lived single-use token and revokes active user sessions.
- Normal SMS delivery is attempted through the configured SMS manager. A provider acceptance or application log does not prove carrier delivery.

## Development OTP console

The old public `/api/dev/otp` peek, decrypt, and unblock routes are not registered. The current development console routes are under the authenticated `/api/admin/development/otp` group and are registered only when both `APP_ENV=development` and `DEV_OTP_CONSOLE_ENABLED=true` are set. They require `development.otp.generate`.

The service additionally requires a configured allowlist of test account IDs and confirms the database is isolated for development. Test OTP values are held in process memory, expire after five minutes, and are not included in history records. This console is separate from production OTP delivery and is not a production recovery mechanism.

## Scope and remaining gaps

The SMS provider integration does not provide verified end-to-end delivery evidence. Legacy OTP paths remain in the codebase, so migration to one consistent challenge and delivery model is incomplete. The current implementation does not substantiate claims that all stored OTPs are encrypted, that phone blocking uses one universal policy, that admins can unblock phones through a current public route, or that delivery is guaranteed.

## Source of truth

- Normal and National ID services: `backend/internal/service/otp_dual_service.go`
- Normal and National ID repositories: `backend/internal/repository/otp_dual_repo.go`
- Recovery policy: `backend/internal/repository/recovery_repo.go`
- Development console controls: `backend/internal/config/config.go`, `backend/cmd/api/routes.go`, `backend/internal/service/development_otp_service.go`
- Legacy email OTP implementation: `backend/internal/service/auth_service.go`, `backend/internal/repository/user_repo.go`
