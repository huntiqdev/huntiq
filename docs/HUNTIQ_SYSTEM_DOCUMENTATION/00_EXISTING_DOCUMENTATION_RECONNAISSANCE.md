# DOC-RECON-001 | Existing Documentation Reconnaissance Report

**Document ID:** DOC-RECON-001  
**Stage:** 1 — Reconnaissance  
**Date:** 2026-12-10  
**Status:** COMPLETE  

---

> **Historical snapshot — 2026-12-10.** Counts and implementation claims below describe the repository at the time of reconnaissance. They are not current system facts. Use the master index, implementation status register, and final audit report for the 2026-12-19 status.

## 1. Filesystem Truth

| Metric | Reported Baseline | Independently Verified |
|--------|------------------|----------------------|
| Directories | 58 | **57** |
| Total files | 351 | **351** |
| Markdown files | 350 | **350** |
| Python files | 1 | **1** |
| Other files | 0 | **0** |
| Pillars (numbered) | 12 | **12** |
| **Empty markdown files** | — | **350 (100%)** |
| Non-empty markdown files | — | **0** |

**Critical finding:** Every single markdown file in the documentation tree is empty. The existing structure is a file skeleton only. There is no documentation content to preserve, reuse or contradict. This simplifies Stage 2 — the entire content layer must be built from repository evidence.

The only file with content is:
- `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/11_DOCUMENTATION_VALIDATION/validate_docs.py` — Python validation script

---

## 2. Repository Actual Inventory

### Backend (Go)
| Metric | Count |
|--------|-------|
| Go source files | 204 |
| Handlers | 33 files |
| Services | 30 files |
| Repositories | 42 files |
| Middleware | 2 files |
| Security package | 4 files |
| Worker package | 5 files |
| Validation package | 7 files |
| Total API routes | ~394 |
| Background DB functions | ~15 (business logic) |
| DB triggers | 20 |
| DB views | 22 |
| DB tables | 61 |
| DB columns (total) | ~770 |
| Migrations | 65 |

### Frontend (Next.js)
| Metric | Count |
|--------|-------|
| TS/TSX source files | 206 |
| App Router pages | 78 |
| Components | 67 |
| API client files | 14 |
| Context providers | 3 |
| Custom hooks | 7 |
| Lib utility files | 9 |
| Language JSON files | 4 (en, am, or, ti) |

---

## 3. Feature Inventory (Discovered from Source)

### Features confirmed ACTIVE (implemented and deployed):

**Authentication & Identity**
- Phone-based OTP registration and login
- 6-digit numeric PIN with strict validation rules
- bcrypt password hashing (cost 12)
- JWT HS256 with 15-minute marketplace tokens
- Admin JWT with 12-hour lifetime bound to server session
- WebAuthn/FIDO2 passkey authentication (admin only)
- Refresh token rotation with family-based invalidation
- Fayda/NIDP KYC integration (built, unavailable mode)
- National ID OTP verification (separate partition)
- Admin session tracking with device binding
- Re-authentication tokens for high-risk operations
- Phone blocking on OTP abuse
- Settings cache with singleflight (DOS prevention)
- Async activity logger (non-blocking, 1000-entry buffer)

**Core Platform**
- Product/listing creation, editing, deletion
- Three listing types: sale, rent, announce
- 20,528 canonical categories across 7 classification systems
- Category taxonomy admin (full CRUD)
- Classification schemes with canonical entities and cross-category discovery
- Full-text search via tsvector + GIN index
- Trigram fuzzy search (pg_trgm)
- 417 location nodes (Ethiopia), GPS reverse geocoding (local DB bboxes)
- Product attributes per category
- Image upload with SSRF protection, mime detection
- URL import with SSRF validation

**Financial**
- Telebirr payment provider (fully implemented, demo mode)
- Payment provider interface (pluggable: Telebirr, demo_mock, extensible)
- Listing fee calculation (startup % + weekly increment)
- Broker commission (2% default)
- Referral commission with holding period
- Wallet accounts with available/pending/reserved balances
- Ledger with full entry type audit
- FP&A financial planning module
- Tax rules table

**Ultra Enterprise Tier**
- Workspace management (white-label)
- Custom domain verification (DNS TXT + CNAME, live DNS check)
- Staff management per workspace
- Scoped API keys with configurable scopes
- Webhooks (HTTPS only)
- Payment requests per workspace
- Delivery integrations
- CRM customers
- Automation rules
- Workspace audit logs

**AI**
- Gemini client integration in the Python subprocess; provider operation was not runtime-verified. Earlier wording that called a model “live” was unsupported.
- Out-of-domain rejection without calling Gemini
- 4-language AI (en, am, or, ti)
- Product translation endpoint
- AI policy file (15 sections, 28 allowed domains)
- Context-bound chat history (max 4 turns)

**Admin Enterprise**
- 6 dedicated portals (executive, security, platform, operations, moderation, support)
- 30 enterprise admin sub-roles + 2 legacy
- DB-authoritative permission system
- Admin hierarchy with geographic scope
- Security zones and workstation binding
- 13 audit log systems

### Features confirmed PARTIAL:
- Fayda/NIDP KYC: built, configured as `unavailable`
- CBE payment: webhook exempt path exists, no service implementation
- Chapa payment: webhook exempt path exists, no service implementation
- LinkedIn: routes/models not found, mentioned in AI governance as integration target
- Push notifications: table exists, delivery mechanism not traced

### Features confirmed PLANNED/STUB only:
- LinkedIn OAuth login
- LinkedIn professional matching
- CBE payment processing
- Chapa payment processing
- Real-time WebSocket messaging

### Features NOT found:
- Real-time chat/messaging between users
- Email notifications (email sender interface exists in auth but no email service wired)
- Automated risk scoring / ML fraud detection
- User-submitted reviews
- GDPR consent management
- Data deletion endpoint

---

## 4. Documentation Gap Assessment

| Pillar | Gap Severity | Evidence Available |
|--------|-------------|-------------------|
| 01 Business Architecture | HIGH — 14 empty files | Full business logic in source |
| 02 User Identity | HIGH — 28 empty files | Complete auth/session code exists |
| 03 Core Platform | HIGH — 35 empty files | Full handler/service/repo code |
| 04 Broker System | HIGH — 19 empty files | Order request system implemented |
| 05 Financial | HIGH — 22 empty files | Complete payment + fee code |
| 06 Communication | HIGH — 16 empty files | SMS implemented, messaging absent |
| 07 AI | HIGH — 18 empty files | Full AI service code + policy |
| 08 Security | HIGH — 44 empty files | Full security controls in code |
| 09 Database | HIGH — 19 empty files | 61 tables, 22 views, 20 triggers confirmed |
| 10 Application/API | HIGH — 36 empty files | 394 routes, all source available |
| 11 Infrastructure | HIGH — 21 empty files | Config, workers, deployment all present |
| 12 Quality/Governance | HIGH — 25 empty files + 1 py | Validator script is content |

---

## 5. Duplicate Ownership Risks Identified

| Subject | Risk |
|---------|------|
| Fayda/NIDP integration | Referenced in Pillars 02, 06, 08 — needs single canonical owner |
| Payment provider configuration | Referenced in Pillars 05, 06, 11 — needs canonical spec |
| Fee calculation formula | Pillar 01 (business) + Pillar 05 (financial) — business view vs technical view |
| JWT token claims | Pillar 02 (auth) + Pillar 10 (API auth) — auth owns, API cross-references |
| Platform settings | Pillar 01 (business policy) + Pillar 09 (data) + Pillar 11 (config) |
| Search indexing | Pillar 03 (discovery) + Pillar 09 (database) |
| Ultra workspace | Pillar 01 (business) + Pillar 05 (financial) + Pillar 10 (API) |

---

## 6. Unexpected Discoveries

| Discovery | Impact |
|-----------|--------|
| `SettingsCache` with singleflight — prevents cache stampede DOS | Must document in security pillar |
| `AsyncActivityLogger` with 1000-entry buffer — non-blocking | Affects reliability guarantees |
| `search_config.json` — synonym/keyword groups loaded at startup from JSON, not hardcoded | Affects search documentation |
| Ultra enterprise tier has full CRM, delivery integrations, automation rules — richer than documented | Pillar 01 and 10 must cover |
| 22 DB views and 20 triggers perform real business logic (commissions, tier tracking, search vector updates) | Must document in Pillar 09 |
| `ValidatePortalAccess()` is standalone function in admin_auth_service.go — not in middleware | Portal access split between service and middleware |
| `canAccessUltra` exposed in AuthContext — specific Ultra tier check in frontend | Missing from role documentation |
| AI component has hardcoded i18n error messages in component (not JSON) | Contradicts i18n documentation |
| GitHub Actions CI workflow found (`.github/workflows/webpack.yml`) — builds and lints frontend | Infrastructure documentation needed |
| Redis `go-redis/v9` is a direct dependency — SettingsCache confirms usage | Partially used technology |

---

## 7. Stage 1 Conclusion

**All 350 markdown files are empty.** No content needs migration or preservation.

**Documentation must be built from scratch**, sourced entirely from:
- 204 Go source files
- 206 TypeScript/TSX source files
- 65 SQL migrations
- 61 live database tables + schema
- 4 language JSON files
- Configuration files
- GitHub Actions workflow

**Recommended Stage 2 action:** Proceed directly to Architecture Optimization, then produce content pillar by pillar working from the confirmed feature inventory above.

**Recommended priority order based on gap severity and business criticality:**
1. Pillar 08 (Security) — highest risk if undocumented
2. Pillar 02 (Identity) — authentication is prerequisite to everything
3. Pillar 05 (Financial) — money movement requires precision
4. Pillar 09 (Database) — schema is ground truth
5. Pillar 01 (Business) — context for all other pillars
6. Pillars 03, 04, 07, 10, 11, 06, 12 in order
