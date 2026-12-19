# Account and Identity Fraud

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — phone OTP and selected verification/moderation flows exist; provider and identity assurance are limited.  
**Sources:** `backend/internal/service/auth_service.go`, `backend/internal/service/identity_service.go`, `backend/internal/database/migrations/036_users.sql`, `backend/cmd/api/routes.go`

Phone is required for normal account OTP flows and is normalized for Ethiopian number formats. Migration 036 defines uniqueness on `(phone, role)`; this does not establish one global phone row regardless of role. OTP rate/attempt controls and blocked-phone checks are implemented. See identity documentation for normal OTP versus national-ID OTP purpose separation.

The NIDP adapter is controlled by runtime `NIDP_*` environment settings and is disabled by default. Adapter code and identity routes do not prove access to Fayda, successful production verification, or biometric checks. See [Fayda Integration](../../02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/04_IDENTITY_VERIFICATION/FAYDA_INTEGRATION.md).

Seller verification documents and organization review routes exist. Their existence does not establish that uploaded evidence is externally validated or that identity fraud is comprehensively detected. No marketplace-user device fingerprint or cross-account graph detection was found in the reviewed paths.
