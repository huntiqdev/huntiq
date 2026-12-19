# Fayda / National ID Provider Integration

**Document ID:** 02/04/FAYDA_INTEGRATION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; PROVIDER OPERATION UNVERIFIED

## Current implementation

The authenticated `POST /api/identity/verify` endpoint accepts a 12-digit FIN and explicit consent. It rejects a manually supplied legal name. The current NIDP path creates a short-lived verification session and calls an `OfficialEthiopianNIDPAdapter`; absent configuration, it records an unavailable session without approving the user.

The adapter reads `NIDP_ENABLED`, `NIDP_ENDPOINT`, `NIDP_CLIENT_ID`, `NIDP_CLIENT_SECRET`, `NIDP_WEBHOOK_SECRET`, and `NIDP_TIMEOUT_SEC`. When enabled and configured, its code posts an initiation request to the endpoint's `/verify/initiate` path. A provider callback is accepted at `POST /api/identity/callback` only with a valid HMAC signature. A verified provider result must then prove the provider-registered phone by OTP; a mismatch starts the two-phone reconciliation flow described in [Phone Identity Matching](PHONE_IDENTITY_MATCHING.md).

## Limits of the evidence

The repository contains an adapter and callback workflow, but source code alone does not establish that HUNTIQ has authorized production credentials, provider network access, a verified provider contract, or a successful live Fayda transaction. The adapter's external request and response shape is implementation code, not evidence of production approval. Treat provider availability and production operation as **UNVERIFIED** until deployment configuration and an authorized end-to-end transaction are confirmed.

A legacy `IdentityService` Fayda provider also exists, but its default provider returns an unavailable/pending error rather than completing a real verification. Do not use the legacy design as proof that the current NIDP route is live.

## Verification evidence in source

- Routes: `backend/cmd/api/routes.go`
- Handler: `backend/internal/handler/identity_handler.go`
- NIDP adapter, session and callback workflow: `backend/internal/service/nidp_service.go`
- Legacy Fayda provider: `backend/internal/service/fayda_service.go`
- Runtime variable names and defaults: `backend/internal/config/config.go`
- Identity and phone reconciliation persistence: migrations `053_master_account_membership_national_id_and_ultra.sql` and `060_solid_polymorphic_schema_consolidation.sql`

No `FAYDA_API_URL`, `FAYDA_API_KEY`, or `FAYDA_ENABLED` variables are defined by the inspected configuration. Runtime deployment values and provider connectivity have not been checked.
