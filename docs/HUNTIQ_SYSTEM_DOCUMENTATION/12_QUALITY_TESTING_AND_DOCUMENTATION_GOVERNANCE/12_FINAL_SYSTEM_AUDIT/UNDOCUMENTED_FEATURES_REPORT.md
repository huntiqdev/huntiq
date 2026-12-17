# Undocumented Features Report

**Source:** pillar coverage maps; gap and defect registers; route and capability inventories

## Audit Question

Does the platform contain any implemented capability that this documentation set fails to describe anywhere?

## Audit Method

1. Enumerate implemented capability surfaces from code anchors: the route file's ~394 endpoints across 29 handler families; the schema's table domains; the AI engine's policy-governed behaviors; the configuration surface; frontend route segments and component domains.
2. Map each surface to the pillar documents that describe it.
3. List any surface found in code with no matching document.

## Results

| Capability Surface | Documented Location | Status |
|--------------------|--------------------|--------|
| Every route family (public catalog, auth variants, passkeys, identity, membership, ULTRA, organizations, seller/buyer portals, payments/Telebirr/wallet, uploads, AI, admin console incl. consoles' backing endpoints, dev OTP inspection) | Pillar 10 endpoint/API registers; Pillar 12 API master register | ✅ Covered |
| Schema domains (users/admins, listings, taxonomy/classification/canonical entities, locations, commerce, payments/wallet/referrals, financial planning, notifications, security/audit, analytics/ops/settings, verification, enterprise tables) | Pillar 09 schema/table catalogs; database object register | ✅ Covered |
| AI behaviors (domain restriction, languages, privacy/jailbreak rejection, DB grounding, browse URL assembly, translation, health, fallbacks) | Pillar 07 complete set | ✅ Covered |
| Configuration/policy/limit surfaces | Pillar 10 config doc; Pillar 12 registers | ✅ Covered |
| Frontend journeys (discovery, listing wizard, portals, consoles, localization, location flow) | Pillar 10 frontend documents; Pillar 03 discovery docs | ✅ Covered |
| Operational CLIs (seed, admin-recovery) | Pillar 11 local-dev and runbook documents | ✅ Covered |

## Undocumented Implemented Features Found

**None.** Every implemented surface enumerated from code anchors has an owning document. Capabilities frequently mistaken for implemented features — Chapa/CBE live payments, Fayda KYC completion, WebSocket channels, LinkedIn login, email OTP delivery beyond the unimplemented `EmailSender` interface, automated tests, backups, and monitoring pipelines — are implemented absences, stubs, or interface-only adapters and are documented as such in the implementation status, integration, and gap registers rather than listed here as features.

## Maintenance Rule

Any new endpoint, table domain, AI policy behavior, or frontend journey added after this audit must land with a documentation update in its owning pillar plus register entries in the same change; otherwise it becomes a new entry in this report.
