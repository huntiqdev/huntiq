# DOC-02-000 | User Identity and Access Management — Domain Index
**Document ID:** DOC-02-000 | **Pillar:** 02 | **Status:** ACTIVE | **Reviewed:** 2026-12-10

## Pillar Purpose
Complete specification of how users register, authenticate, verify identity, manage sessions, and organize into companies.

## Domain Structure
- `01_USER_REGISTRATION/` — Registration workflows, OTP, validation
- `02_AUTHENTICATION/` — Login, tokens, recovery
- `03_AUTHORIZATION/` — Roles, permissions, RBAC (→ see also Pillar 08)
- `04_IDENTITY_VERIFICATION/` — Fayda/NIDP KYC
- `05_ACCOUNT_MANAGEMENT/` — Profile, upgrade, suspension
- `06_SESSION_AND_DEVICE_MANAGEMENT/` — Session lifecycle
- `07_ORGANIZATION_AND_PROFESSIONAL_ACCOUNTS/` — Company accounts

## Key Facts
- One phone number = one HUNTIQ master account
- Capabilities are additive (buyer + seller + landlord on same account)
- Admin accounts use WebAuthn passkeys, not phone OTP
- Fayda KYC built but `nidp_provider_mode=unavailable`
