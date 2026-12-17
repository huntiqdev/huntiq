# DOC-06-04-04 | Fayda Provider Integration
**Pillar:** 06 | **Status:** PARTIALLY_IMPLEMENTED (unavailable) | **Reviewed:** 2026-12-10

## Canonical Specification
See `02_USER_IDENTITY.../04_IDENTITY_VERIFICATION/FAYDA_INTEGRATION.md` for the full technical specification.

## Integration Summary
- Provider: Ethiopian NIDP (National Identity Program) — MOSIP-based eKYC
- Status: `platform_settings.nidp_provider_mode = unavailable`
- Adapter: `OfficialEthiopianNIDPAdapter` in `backend/internal/service/nidp_service.go`
- Webhook: `POST /api/identity/callback`

## Configuration Required for Activation
`NIDP_ENABLED=true`, `NIDP_ENDPOINT`, `NIDP_CLIENT_ID`, `NIDP_CLIENT_SECRET`, `NIDP_WEBHOOK_SECRET`

## Failure Mode
When unavailable: `InitiateVerification()` returns `{Status: "unavailable"}`.
KYC upgrade flow gracefully handles this — users cannot upgrade to Gold/Premium without KYC when required.
