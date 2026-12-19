# Registration Workflows

**Document ID:** DOC-02-01-01  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; unified registration and legacy buyer/seller registration routes are present. OTP delivery and deployed settings are not verified.

## Marketplace Registration

The primary route is `POST /api/auth/register`, handled by `UnifiedRegister`. It validates phone and the six-digit account PIN, rejects National ID/legal-name fields in normal registration, defaults display name to name, and accepts an account role selection. It creates a Normal-tier account with marketplace capabilities and an optional email (a placeholder is generated when omitted). If OTP is required by the platform setting, registration sends a registration OTP and waits for verification; otherwise it marks the account verified and establishes a session.

Legacy routes `POST /api/seller/register` and `POST /api/buyer/register` also exist and create role-specific accounts. Application registration checks for an existing non-admin account by phone and updates an unverified pending row on retry. The database unique constraint is phone-plus-role, so it does not independently enforce the application-level one-phone rule across concurrent cross-role requests.

## OTP and Session Outcome

When registration requires OTP, the API returns an OTP-required/pending response rather than an authenticated session. `POST /api/auth/otp/verify` verifies and marks the phone; the user then logs in, or can use the dedicated OTP-login route. When OTP is disabled, the unified registration handler creates a session and sets authentication cookies immediately.

OTP policy is stored in a platform setting and read with an in-process cache. Source defaults fail closed to OTP-required when the setting cannot be read, but the deployed value and actual delivery provider are not verified.

## Referral and Administrator Accounts

Registration accepts an optional referral code and records attribution through the referral service. It does not establish that a reward is immediately credited or paid; referral eligibility and later reward processing are documented in Pillar 05.

Marketplace registration does not create admin users. Admin provisioning uses protected administrative routes and service checks described in [administrative access](../03_AUTHORIZATION/ADMINISTRATIVE_ACCESS.md). Live administrator identities are not documented here.

## Source Anchors

- Routes: `backend/cmd/api/routes.go`
- Registration handlers: `backend/internal/handler/auth_handler.go`
- Validation, phone conflict, OTP setting, and referral attribution: `backend/internal/service/auth_service.go`
- Account PIN rules: `backend/pkg/validations/password.go`
- Unverified-row cleanup: `backend/internal/worker/cleanup_job.go`, migration `047_enterprise_performance_indexes_and_documentation.sql`
