# Implementation Status Register

**Source:** Pillar-level status tables across this documentation set

## Status Vocabulary

✅ Implemented and evidence-cited · ⚠️ Partial/stub/defect-documented · ❌ Absent (documented as gap)

## Register

### Platform Core

| Capability | Status | Anchor |
|-----------|--------|--------|
| Product catalog, browse/search/detail | ✅ | Pillar 03 |
| Category taxonomy with i18n names, aliases, redirects, canonical entities | ✅ | Pillar 03 / DB register |
| Location hierarchy incl. ET tree, hierarchy search, reverse geocode | ✅ | Pillar 03 |
| Product attributes (definition/category/product levels) | ✅ | Pillar 03 |
| Classification engine (schemes/placements/concepts/crosswalks) | ✅ | Pillar 03 |
| Listing moderation queue (pending→approved/rejected) | ✅ | Business rules BR-01 |
| Listing fee gate with admin verification | ✅ | BR-02 |
| Sell/rent listing types with rental duration units | ✅ | Schema enums |

### Identity, Access, Membership

| Capability | Status | Anchor |
|-----------|--------|--------|
| Unified auth (login/register/refresh/logout-all), OTP auth, password recovery | ✅ | Pillar 02 |
| JWT sessions with server-side refresh revocation | ✅ | Pillar 02 |
| Admin passkeys (WebAuthn), devices, reauth, session revoke | ✅ | Pillar 08 |
| 30 enterprise admin roles across 6 departments, permission-gated routes | ✅ (with role-asymmetry defects recorded) | Pillar 02 |
| Seller/buyer tier upgrades with paid verification | ✅ | Pillar 05 |
| Organizations (business/government) | ✅ | Pillar 02 |
| ULTRA enterprise workspaces (domains/staff/keys/webhooks/CRM/automations/audit) | ✅ | Pillar 02/04 |
| Fayda/NIDP national ID verification | ⚠️ adapter only, provider unavailable | Pillar 02/08 |

### Commerce and Finance

| Capability | Status | Anchor |
|-----------|--------|--------|
| Orders, transactions, refunds with state machines | ✅ | Pillar 04/05 |
| Broker commission accounting with integrity constraints | ✅ | Pillar 05 (migration 065) |
| Wallet ledger, referral commissions/withdrawals | ✅ | Pillar 05 |
| Telebirr payments | ✅ demo mode | Pillar 05 |
| Chapa / CBE payments | ⚠️ stubs only | Pillar 05 |
| Financial planning (scenarios/assumptions/actuals/tax rules/audit) | ✅ | Pillar 05 |

### AI Intelligence

| Capability | Status | Anchor |
|-----------|--------|--------|
| Domain-restricted Gemini assistant (28 domains, local classifier) | ✅ | Pillar 07 |
| Four-language detection and localized replies/browse labels | ✅ | Pillar 07 |
| DB-grounded listing cards + trend injection; hallucination policy | ✅ | Pillar 07 |
| Translation endpoint | ✅ | Pillar 07 |
| AI health endpoint | ✅ | Pillar 07 |
| Python engine auto-restart; AI metrics aggregation | ❌ gaps | Pillar 07/11 |

### Infrastructure and Quality

| Capability | Status | Anchor |
|-----------|--------|--------|
| Migration runner (65 files, recorded state) | ✅ | Pillar 09 |
| Fail-secure config startup | ✅ | Pillar 08/10 |
| Rate limiting across all families | ✅ | Pillar 10 |
| CSRF/CORS/geo-block/maintenance middleware | ✅ | Pillar 08 |
| Backups, metrics/tracing/alerting, CD pipelines, load tests | ❌ gaps | Pillar 11 |
| Automated test suites | ❌ deleted during cleanup | Pillar 12 |

### Known Defects (Documented, Not Fixed)

| Defect | Register Entry |
|--------|---------------|
| Five admin pages without page-level guards | BR-22 |
| Backend/frontend role asymmetry (hr_director, finance_director, vip_account_director) | BR-21 |
| `/admin/dashboard` placeholder data for non-analytics roles | BR-23 |
