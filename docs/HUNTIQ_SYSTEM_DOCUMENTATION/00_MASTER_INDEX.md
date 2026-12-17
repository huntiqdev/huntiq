# DOC-000 | HUNTIQ System Documentation — Master Index

**Document ID:** DOC-000  
**Version:** 2.0  
**Created:** 2026-12-10  
**Status:** ACTIVE  
**Coverage:** Evidence-based. Every claim traceable to actual source code, DB schema, or verified configuration.

---

## What is HUNTIQ?

HUNTIQ is an **Ethiopian multi-purpose central broker marketplace** connecting buyers, sellers, landlords, renters, service providers, employers, and opportunity seekers across all Ethiopian regions. It is not a transaction guarantor — it creates and facilitates connections between parties. The platform supports:

- **Sell** — physical and digital goods
- **Rent** — properties, vehicles, equipment
- **Announce** — services, jobs, gigs, tenders, health, opportunities

**Technology stack:** Go 1.26 / Fiber v2 · Next.js 16.4.6 · PostgreSQL · Gemini AI · Telebirr

---

## Stage 1 Reconnaissance Finding

> **Historical record:** at documentation start, all 350 markdown files were empty; this documentation was built from scratch against actual source code. See `00_EXISTING_DOCUMENTATION_RECONNAISSANCE.md` for the original audit. **As of the completion and visual-upgrade passes, all 351 documents carry substantive content and the tree-wide validator passes.**

---

## Documentation Structure

### Root Files
| File | Purpose |
|------|---------|
| `00_MASTER_INDEX.md` | This file — navigation hub |
| `00_DOCUMENTATION_README.md` | How to use, update, and validate this documentation |
| `00_SYSTEM_GLOSSARY.md` | Canonical terms and definitions |
| `00_EXISTING_DOCUMENTATION_RECONNAISSANCE.md` | Stage 1 audit findings |

### 12 System Pillars

| # | Pillar | Files | Status |
|---|--------|-------|--------|
| 01 | [Business and Product Architecture](01_BUSINESS_AND_PRODUCT_ARCHITECTURE/00_DOMAIN_INDEX.md) | 14 | ✅ Complete |
| 02 | [User Identity and Access Management](02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/00_DOMAIN_INDEX.md) | 28 | ✅ Complete |
| 03 | [Core Platform and Discovery](03_CORE_PLATFORM_AND_DISCOVERY/00_DOMAIN_INDEX.md) | 35 | ✅ Complete |
| 04 | [Central Broker and Opportunity System](04_CENTRAL_BROKER_AND_OPPORTUNITY_SYSTEM/00_DOMAIN_INDEX.md) | 19 | ✅ Complete |
| 05 | [Financial and Payment System](05_FINANCIAL_AND_PAYMENT_SYSTEM/00_DOMAIN_INDEX.md) | 22 | ✅ Complete |
| 06 | [Communication and External Integrations](06_COMMUNICATION_AND_EXTERNAL_INTEGRATIONS/00_DOMAIN_INDEX.md) | 20 | ✅ Complete |
| 07 | [AI and Intelligence](07_AI_AND_INTELLIGENCE/00_DOMAIN_INDEX.md) | 20 | ✅ Complete |
| 08 | [Security and Compliance](08_SECURITY_AND_COMPLIANCE/00_DOMAIN_INDEX.md) | 44 | ✅ Complete |
| 09 | [Data and Database Architecture](09_DATA_AND_DATABASE_ARCHITECTURE/00_DOMAIN_INDEX.md) | 18 | ✅ Complete |
| 10 | [Application and API Architecture](10_APPLICATION_AND_API_ARCHITECTURE/00_DOMAIN_INDEX.md) | 36 | ✅ Complete |
| 11 | [Infrastructure and Operations](11_INFRASTRUCTURE_AND_OPERATIONS/00_DOMAIN_INDEX.md) | 21 | ✅ Complete |
| 12 | [Quality, Testing and Governance](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/00_DOMAIN_INDEX.md) | 58 | ✅ Complete |

---

## Quick Reference — Key Numbers

| Metric | Value | Source |
|--------|-------|--------|
| DB tables | 61 | `information_schema.tables` |
| DB views | 22 | `information_schema.views` |
| DB triggers | 20 | `information_schema.triggers` |
| DB functions (business) | ~15 | migrations |
| Migrations | 65 | `backend/internal/database/migrations/` |
| Backend handler files | 34 (28 handler structs) | `backend/internal/handler/` |
| Backend services | 33 | `backend/internal/service/` |
| Repositories | 43 | `backend/internal/repository/` |
| API routes | ~394 | `backend/cmd/api/routes.go` |
| Frontend pages | 78 | `frontend/src/app/` |
| Frontend components | 67 | `frontend/src/components/` |
| Classification systems | 7 | `SYS_PROD/SRV/EMP/GIG/MED/OPP/PRM` |
| Canonical categories | 20,528 | `seed.go` → `expectedMasterCategoryCount` |
| Location nodes | 417 | `seed.go` → `expectedMasterLocationCount` |
| Admin enterprise roles | 30 (6 departments; + `moderator` alias and legacy `super`/`normal` constants) | `backend/internal/models/passkey.go` |
| Platform setting keys | 35 | `platform_settings` table |
| Background workers | 4 jobs + shared job logger (expiry, unverified-user cleanup, OTP cleanup, commission confirmation; tickers 1h/6h) | `backend/internal/worker/`, started in `cmd/api/main.go` |
| Go dependencies | 9 direct | `backend/go.mod` |
| Supported languages | 4 | en, am, or, ti |

---

## Implementation Status Legend

| Symbol | Meaning |
|--------|---------|
| ✅ ACTIVE | Fully implemented, source-verified |
| ⚠️ PARTIAL | Partially implemented — gaps documented |
| 🔵 PLANNED | Defined in architecture, not yet built |
| 🔴 DEPRECATED | Was implemented, now abandoned |
| ❓ UNVERIFIED | Cannot confirm from available source |
| 🚫 NOT FOUND | Specifically searched, not found |

---

## How to Navigate

**Find a parameter:** `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/MASTER_PARAMETER_REGISTER.md`  
**Find a technology:** `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/TECHNOLOGY_MASTER_REGISTER.md`  
**Find an API endpoint:** `10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/ENDPOINT_REGISTER.md`  
**Find a DB table:** `09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/TABLE_CATALOG.md`  
**Find a security control:** `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/SECURITY_CONTROL_REGISTER.md`  
**Find a contradiction:** `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/11_DOCUMENTATION_VALIDATION/CONTRADICTION_REGISTER.md`

---

## Architecture Atlas — Key Diagrams

Entry points into the most important visualizations maintained inside existing documents (Mermaid, rendered by any GitHub/GitLab-style Markdown viewer):

| Subject | Diagram | Document |
|---------|---------|----------|
| End-to-end system topology | Flowchart (users → CDN → frontend/backend → datastores/AI/Gemini) | [P10 System Architecture](10_APPLICATION_AND_API_ARCHITECTURE/01_SYSTEM_ARCHITECTURE.md) |
| Request/middleware pipeline | Flowchart (global middleware chain + route gates) | [P10 Middleware Architecture](10_APPLICATION_AND_API_ARCHITECTURE/02_BACKEND_GO_FIBER/MIDDLEWARE_ARCHITECTURE.md) |
| Backend layering | Flowchart (handler → service → repository → PostgreSQL) | [P10 Backend Overview](10_APPLICATION_AND_API_ARCHITECTURE/02_BACKEND_GO_FIBER/BACKEND_OVERVIEW.md) |
| OTP login flow | Sequence diagram (client → API → OTP store → JWT/session) | [P02 OTP Authentication](02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/02_AUTHENTICATION/OTP_AUTHENTICATION.md) |
| Session lifecycle | State diagram (token states through refresh/rotation/revocation) | [P02 Session Lifecycle](02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/06_SESSION_AND_DEVICE_MANAGEMENT/SESSION_LIFECYCLE.md) |
| AI request pipeline | Sequence diagram (classify → DB grounding → Gemini → response assembly) | [P07 AI Architecture](07_AI_AND_INTELLIGENCE/01_AI_ARCHITECTURE.md) |
| AI classification decision path | Flowchart (fast paths → domain gates → parameter extraction) | [P07 Intelligent Classification](07_AI_AND_INTELLIGENCE/05_INTELLIGENT_CLASSIFICATION.md) |
| Core entity relationships | ER diagram (users/products/category/location/orders/transactions) | [P09 ERD and Data Flows](09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/ERD_AND_DATA_FLOWS.md) |
| Listing / order / transaction lifecycles | State diagrams | [P09 ERD and Data Flows](09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/ERD_AND_DATA_FLOWS.md) |
| Payment lifecycle | State diagram (order/payment/verification states incl. demo posture) | [P05 Payment Lifecycle](05_FINANCIAL_AND_PAYMENT_SYSTEM/02_PAYMENT_PROCESSING/PAYMENT_LIFECYCLE.md) |
| Security trust boundaries | Flowchart with trust-boundary zones | [P08 Threat Model](08_SECURITY_AND_COMPLIANCE/03_THREAT_MODEL_AND_RISK_REGISTER.md) |
| Deployment topology | Flowchart (proxy → Go API + Next.js → PostgreSQL/Redis/AI-engine/Gemini) | [P11 Infrastructure Overview](11_INFRASTRUCTURE_AND_OPERATIONS/01_INFRASTRUCTURE_OVERVIEW.md) |

---

## Known Issues Cross-Reference

> Documentation of discovered application defects. These are records, not repairs.

| Issue | Severity | Location |
|-------|----------|---------|
| 5 admin pages have no page-level auth guard | Critical | `ADMIN_ISSUES.md` (repo root) |
| `hr_director` and `finance_director` blocked by frontend, allowed by backend | Medium | Pillar 02 / Pillar 08 |
| `vip_account_director` blocked by frontend, allowed by backend | Medium | Pillar 02 / Pillar 08 |
| `/admin/dashboard` shows hardcoded fake data for all roles | Medium | Pillar 10 / Pillar 08 |
| 90 location zones have no GPS bounding box | Low | Pillar 03 |
| AI component has hardcoded i18n error messages (not in JSON) | Low | Pillar 07 |
| `ValidatePortalAccess()` split between service and middleware | Low | Pillar 02 / Pillar 08 |
