# Registration State Management

**Document ID:** DOC-02-01-04  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; OTP state, retry handling, and unverified-account cleanup exist in source. The worker's production execution is unverified.

## OTP-Pending Accounts

When the `otp_required` platform setting is enabled, registration creates an account with `otp_verified = false` and requests a registration OTP. Password login returns an OTP-pending response until verification; the OTP-login route can verify the login-purpose OTP and create a session.

If registration is retried for an existing non-admin phone with an unverified account, the service attempts to update the pending account's password hash, display name, and email, then returns an OTP-pending response. A verified non-admin phone is rejected by the registration conflict check. The database itself has a phone-plus-role uniqueness constraint, so concurrent cross-role attempts are not guaranteed to be serialized by that constraint alone.

## Cleanup

The worker waits five minutes after process startup and then runs the cleanup job every six hours. The database function removes unverified users older than 24 hours and excludes the administrator/staff role values listed in migration 047. Migration application and worker execution in a live environment have not been verified.

## Source Anchors

- Registration retry and OTP setting: `backend/internal/service/auth_service.go`
- OTP verification and login handlers: `backend/internal/handler/auth_handler.go`
- Cleanup schedule: `backend/internal/worker/cleanup_job.go`
- Cleanup age and role exclusions: `backend/internal/database/migrations/047_enterprise_performance_indexes_and_documentation.sql`
