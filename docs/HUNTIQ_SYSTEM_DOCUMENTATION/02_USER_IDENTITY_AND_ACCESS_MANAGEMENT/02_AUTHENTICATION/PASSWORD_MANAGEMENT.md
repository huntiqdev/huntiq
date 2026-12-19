# Password and PIN Management

**Document ID:** DOC-02-02-03  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; password hashing, change, and reset paths exist. Validation differs between endpoints and should be treated as a known policy inconsistency.

## Stored Credentials

`security.HashPassword` hashes credentials with bcrypt cost 12; plaintext credentials are not returned by the user model. Marketplace registration and authenticated password change use `ValidateAccountPassword`, which requires a six-digit numeric PIN and checks it against the account phone.

## Change and Recovery Paths

Authenticated change-password handlers verify the current credential, apply the account-PIN validator with the user's phone, hash the new PIN, and call the configured atomic password-update/session-revocation operation. Password reset uses OTP or a short-lived reset authorization token, then updates the credential and requests session revocation.

## Validation Inconsistency

The general `ValidatePassword` helper accepts either (a) a six-digit numeric value passing the PIN pattern checks without a phone argument, or (b) a password of at least eight characters with uppercase, lowercase, and a digit. Admin provisioning/reset and some unified reset handlers call this helper. Consequently, those paths can accept a six-digit numeric PIN without checking it against the account phone. Role-specific marketplace change/reset paths use the stricter phone-aware validator.

Do not describe all administrator credentials as requiring eight characters until this shared-validator behavior is resolved. `ValidateAccountPassword`/`ValidatePassword` enforce format rules; this page does not claim the six-digit PIN space is brute-force infeasible.

## Source Anchors

- bcrypt hashing: `backend/internal/security/password.go`
- PIN and general password validation: `backend/pkg/validations/password.go`
- Change/reset operations and session revocation: `backend/internal/service/auth_service.go`
- Password endpoints: `backend/cmd/api/routes.go`, `backend/internal/handler/auth_handler.go`, `backend/internal/handler/admin_handler.go`, `backend/internal/handler/admin_governance_handler.go`
- Atomic password/session repository operation: `backend/internal/repository/session_repo.go`
