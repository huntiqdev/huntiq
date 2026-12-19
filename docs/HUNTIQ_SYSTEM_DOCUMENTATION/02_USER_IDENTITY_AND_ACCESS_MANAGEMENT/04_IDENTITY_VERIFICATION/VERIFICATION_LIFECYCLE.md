# Identity Verification Lifecycle

**Document ID:** 02/04/VERIFICATION_LIFECYCLE  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; PROVIDER OPERATION UNVERIFIED

## Keep phone and identity evidence separate

HUNTIQ stores ordinary registration OTP completion as `users.otp_verified`. That records completion of the phone OTP flow; it is not a Fayda result, a legal-name check, or proof of SIM ownership.

National ID verification is represented separately by `users.identity_verification_status` and `identity_verified`, plus verification-session records in `verification_sessions`. The status constraint includes `unverified`, `pending`, `awaiting_provider_otp`, `verified`, `rejected`, `unavailable`, `expired`, and `reconciliation_required`. Session payloads also track provider and phone-match steps.

## National ID flow

1. An authenticated user submits a 12-digit FIN and explicit consent to `POST /api/identity/verify`. A manually supplied legal name is rejected.
2. HUNTIQ creates a 30-minute verification session and attempts provider initiation. With provider settings absent or disabled, the session is recorded as unavailable and no identity approval is created.
3. A signed provider callback can return verified identity data. HUNTIQ compares the provider phone to the account phone.
4. If they match, the user must complete an OTP sent to the provider phone. If they differ, the two-number reconciliation flow must complete.
5. On successful completion, the user identity state and provider reference are updated. Rejected, unavailable, expired, or reconciliation-required states remain distinct.

The callback and OTP steps depend on an authorized, operational provider integration. Configuration fields and adapter code do not prove deployment readiness or successful production verification.

## Status and inspection endpoints

- `GET /api/identity/status` returns the user's identity record and, when available, the latest NIDP session and phone reconciliation session.
- `POST /api/identity/otp/verify` completes the same-phone National ID OTP.
- `POST /api/identity/reconciliation/verify` records the existing-phone and provider-phone proofs.
- `GET /api/admin/membership/identity-sessions` lists identity sessions for authorized admin permissions.

These routes are registered in `backend/cmd/api/routes.go`; session transitions are implemented in `backend/internal/service/nidp_service.go` and persisted through `backend/internal/repository/nidp_repo.go`.

## Source-of-truth limits

Do not model verification as `PHONE_PENDING`, `PHONE_BLOCKED`, `ID_VERIFIED`, or a `none/phone/id` enum: those were not the states used by the current schema and flow. Do not infer a badge or access benefit from a status name; entitlement rules are defined separately. Runtime provider availability and live account status were not queried during this audit.
