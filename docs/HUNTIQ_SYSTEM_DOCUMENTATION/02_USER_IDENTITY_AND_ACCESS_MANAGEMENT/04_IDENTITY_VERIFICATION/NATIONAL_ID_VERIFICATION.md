# National ID Verification

**Document ID:** 02/04/NATIONAL_ID_VERIFICATION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; request/session and callback workflows exist, but official provider access and successful end-to-end verification are not established.

## Current Workflow

An authenticated user can submit a national identity credential (FIN), credential type, target tier, and explicit consent through POST /api/identity/verify. The handler rejects a manually supplied legal name. It calls the configured NIDP service, which creates a time-limited identity session and returns provider status; when the provider is unavailable, the session remains unavailable/pending and is not marked verified.

The identity status endpoint returns the user's verification state. A provider callback route is present and the NIDP service validates a signed callback before processing provider-returned identity information. A follow-up OTP or phone-reconciliation step may be required before verification is complete. Separate authenticated endpoints handle National ID OTP and phone reconciliation; administrative pending/exception routes also exist.

## Data and Provider Boundary

The NIDP service stores a masked credential ID, a hash, and an encrypted value in its identity-session workflow. Consent, provider references, callback state, phone-match state, and verification outcomes are represented in the identity records. This is not equivalent to verified identity: the default provider mode is unavailable, and the official provider requires enabled configuration and credentials.

The repository contains an official-provider adapter boundary, but no production credentials, provider network authorization, successful live callback, or real identity verification was demonstrated in this source audit. The disabled development mock does not approve identities.

## Entitlements and Claims

Identity status can feed upgrade/KYC requirements and membership entitlements. A planned trust badge or commission discount is not implied by the existence of identity fields or endpoints; no current business rule is asserted here for a commission reduction or public-profile badge.

## Source Anchors

- Route registration: backend/cmd/api/routes.go
- Request/status handlers: backend/internal/handler/identity_handler.go
- NIDP adapter and workflow: backend/internal/service/nidp_service.go
- Legacy fail-closed adapter: backend/internal/service/fayda_service.go
- Identity schema and provider-mode default: migrations 053 and subsequent identity migrations
