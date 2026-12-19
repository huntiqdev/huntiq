# DOC-06-04-04 | Fayda Provider Integration
**Document ID:** DOC-06-04-04 | **Pillar:** 06 | **Status:** PARTIALLY_IMPLEMENTED; PROVIDER OPERATION UNVERIFIED | **Reviewed:** 2026-12-19

## Canonical specification

See [Identity Verification: Fayda / National ID Provider Integration](../../02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/04_IDENTITY_VERIFICATION/FAYDA_INTEGRATION.md) for the full current-state flow and limitations.

## Implementation summary

- Runtime adapter: `OfficialEthiopianNIDPAdapter` in `backend/internal/service/nidp_service.go`.
- Authenticated initiation: `POST /api/identity/verify`.
- Signed callback: `POST /api/identity/callback`.
- Configuration: `NIDP_ENABLED`, `NIDP_ENDPOINT`, `NIDP_CLIENT_ID`, `NIDP_CLIENT_SECRET`, `NIDP_WEBHOOK_SECRET`, and `NIDP_TIMEOUT_SEC`; the enable flag defaults to false in `backend/internal/config/config.go`.
- When disabled or missing required settings, initiation records an unavailable identity session and does not approve it.

Migration `053_master_account_membership_national_id_and_ultra.sql` seeds `platform_settings.nidp_provider_mode` with `unavailable`, but the adapter's runtime configuration is read from environment-backed config. The seed value alone does not establish active provider mode or deployed connectivity.

Provider authorization, live credentials, endpoint compatibility, and end-to-end production operation have not been verified. A configured adapter is not evidence of a successful provider integration.
