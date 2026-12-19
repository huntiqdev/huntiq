# DOC-02-000 | User Identity and Access Management — Domain Index
**Document ID:** DOC-02-000 | **Pillar:** 02 | **Status:** ACTIVE | **Reviewed:** 2026-12-19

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

## Current implementation notes
- The unified registration service checks for an existing non-admin account using the submitted phone; the database uniqueness constraint is scoped to phone and role, so this application check should not be described as a database-enforced global phone invariant.
- Marketplace capabilities are additive on the shared user account model.
- Admins use passkeys for normal admin authentication; first-time passkey enrollment can use an email OTP bootstrap flow.
- NIDP/Fayda verification has session, adapter, callback, and phone reconciliation code. Provider authorization, live credentials, connectivity, and production operation remain unverified; see `04_IDENTITY_VERIFICATION/FAYDA_INTEGRATION.md`.
- Marketplace sessions use refresh-token rotation and one account-wide active-session authority. Administrator workstation registration is a separate device workflow.
