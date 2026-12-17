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

> **All 350 markdown files were empty.** This documentation was built from scratch against actual source code.  
> See `00_EXISTING_DOCUMENTATION_RECONNAISSANCE.md` for the full audit.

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
| 01 | [Business and Product Architecture](#pillar-01) | 14 | 🔄 In Progress |
| 02 | [User Identity and Access Management](#pillar-02) | 28+ | 🔄 In Progress |
| 03 | [Core Platform and Discovery](#pillar-03) | 35 | 🔄 In Progress |
| 04 | [Central Broker and Opportunity System](#pillar-04) | 19 | 🔄 In Progress |
| 05 | [Financial and Payment System](#pillar-05) | 22 | 🔄 In Progress |
| 06 | [Communication and External Integrations](#pillar-06) | 16 | 🔄 In Progress |
| 07 | [AI and Intelligence](#pillar-07) | 18 | 🔄 In Progress |
| 08 | [Security and Compliance](#pillar-08) | 44 | 🔄 In Progress |
| 09 | [Data and Database Architecture](#pillar-09) | 19 | 🔄 In Progress |
| 10 | [Application and API Architecture](#pillar-10) | 36 | 🔄 In Progress |
| 11 | [Infrastructure and Operations](#pillar-11) | 21 | 🔄 In Progress |
| 12 | [Quality, Testing and Governance](#pillar-12) | 25+ | 🔄 In Progress |

---

## Quick Reference — Key Numbers

| Metric | Value | Source |
|--------|-------|--------|
| DB tables | 61 | `information_schema.tables` |
| DB views | 22 | `information_schema.views` |
| DB triggers | 20 | `information_schema.triggers` |
| DB functions (business) | ~15 | migrations |
| Migrations | 65 | `backend/internal/database/migrations/` |
| Backend handlers | 33 | `backend/internal/handler/` |
| Backend services | 30 | `backend/internal/service/` |
| Repositories | 42 | `backend/internal/repository/` |
| API routes | ~394 | `backend/cmd/api/routes.go` |
| Frontend pages | 78 | `frontend/src/app/` |
| Frontend components | 67 | `frontend/src/components/` |
| Classification systems | 7 | `SYS_PROD/SRV/EMP/GIG/MED/OPP/PRM` |
| Canonical categories | 20,528 | `seed.go` → `expectedMasterCategoryCount` |
| Location nodes | 417 | `seed.go` → `expectedMasterLocationCount` |
| Admin sub-roles | 32 | `internal/models/passkey.go` |
| Platform setting keys | 35 | `platform_settings` table |
| Background workers | 5 | `internal/worker/` |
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
**Find a security control:** `08_SECURITY_AND_COMPLIANCE/09_SECURITY_CONTROL_REGISTER.md` *(in master registers)*  
**Find a contradiction:** `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/11_DOCUMENTATION_VALIDATION/CONTRADICTION_REGISTER.md`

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
