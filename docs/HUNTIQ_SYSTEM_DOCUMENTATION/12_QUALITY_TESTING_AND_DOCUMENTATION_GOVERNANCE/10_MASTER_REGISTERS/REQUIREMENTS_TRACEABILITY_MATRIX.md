# Requirements Traceability Matrix

**Source:** pillar documents and master registers in this documentation set

## Matrix Purpose

HUNTIQ was built incrementally through sprint work rather than from a formal requirements specification. This matrix therefore traces each documented platform requirement (capability claim) to its implementing evidence and its verification record, so any statement in this documentation can be followed to code and to the quality pillar's verification posture.

## Traceability Matrix

| Requirement (Capability) | Implementation Evidence | Verification Record |
|--------------------------|------------------------|---------------------|
| Users register/authenticate via phone OTP and passwords | Auth endpoints in API register; `otp_codes` schema; auth services | Route review + browser smoke (login journeys) — Pillar 12 |
| Sessions revocable (single/all; admin targeted) | Logout endpoints; session tables | Route review — Pillar 02/08 |
| Admin portal secured by WebAuthn passkeys + permission gates | Passkey routes; admin permission middleware; passkey tables | Route review; portal inventory (incl. dead `/admin/security-login`) — Pillar 02/08 |
| Sellers create listings; admin approves before publication | Product routes; moderation endpoints; product status enum | Business rule BR-01; browser smoke of wizard — Pillar 03/12 |
| Listings require fee payment verified by admin | Fee endpoints + fee-payment admin routes | BR-02 — Pillar 05 |
| Catalog supports sale and rent with rental units | Listing enums + rental duration enum | Schema register — Pillar 09 |
| Category taxonomy: multilingual names, aliases, redirects, canonical cross-category entities | Category tables + migrations 012/014/015/055 | Taxonomy restructure reconciliation counts — Pillar 03 |
| Location discovery via GPS and hierarchy search | Location routes incl. search-hierarchy and reverse-geocode | GPS defect found and fixed (`cc6d14b`) — Pillar 03/12 |
| Buyers place orders; sellers accept/decline; transactions recorded and admin-verified | Order/transaction routes + status enums | State-machine contract in endpoint register — Pillar 04 |
| Tier upgrades are paid and tracked (NORMAL→GOLD→PREMIUM); ULTRA as workspace enterprise tier | Membership/payment/ULTRA routes + tables | BR-03/BR-11; Pillar 05 |
| Payments via Telebirr (demo posture) with fail-closed credentials | Telebirr/payment routes and config | BR-08 — Pillar 05 |
| Wallet and referral commissions with withdrawal requests | Wallet/referral routes + tables | BR-06 — Pillar 05 |
| Financial planning (scenarios, assumptions, actuals, tax rules, audit) | FPA routes + financial tables | Pillar 05 finance docs |
| AI assistant restricted to marketplace domains in four languages, grounded by DB listings | AI routes; policy.json; engine classifier | Prompt-level behavioral checks — Pillar 07/12 |
| AI protects user privacy and blocks jailbreaks | Privacy/jailbreak regex + intent paths | Pillar 07 governance docs |
| Platform maintenance mode preserves webhook paths | Maintenance middleware exemptions | BR-18 — Pillar 08/11 |
| Rate limiting on all sensitive request families | Limiter definitions | Manual flooding checks — Pillar 08 |
| Config fails securely on missing secrets | config.Load fatal validations | Startup behavior observation — Pillar 08/10 |
| Schema evolves via recorded sequential migrations | Migration runner + manifest | 79→65 consolidation reconciliation — Pillar 09 |

## Coverage of Verification Types

Build/type gates cover every row structurally; automated behavioral verification for all rows is absent until test restoration (see `01_QUALITY_ASSURANCE_STRATEGY.md`), which is why the verification column cites route review, reconciliation counts, and recorded smoke checks as the present evidence class.
