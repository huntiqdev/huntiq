# HUNTIQ System Documentation — Master Index
> **Version:** 1.0 | **Created:** 2026-12-10 | **Status:** Verified against source code  
> **Coverage:** Evidence-based. All claims traceable to actual source files, database schema, or configuration.

---

## What is HUNTIQ?

HUNTIQ is an **Ethiopian multi-purpose marketplace and platform services platform** built on:
- **Backend:** Go 1.26 / Fiber v2 (`github.com/your-org/used-tools-marketplace`)
- **Frontend:** Next.js 16.4.6 / TypeScript / Tailwind CSS
- **Database:** PostgreSQL (61 tables, 65 migrations)
- **AI:** Google Gemini via Python subprocess (`gemini-3.5-flash`)
- **Payment:** Telebirr (Ethiopian mobile money)
- **Identity:** NIDP/Fayda (Ethiopian National ID Provider)

HUNTIQ supports **Buy, Sell, Rent, Services, Jobs, Properties, and Opportunities** in one platform. It is location-first, multilingual (English, Amharic, Afaan Oromoo, Tigrinya), and operates a central broker commission model with tiered membership.

---

## Documentation Map

| Section | File | Contents |
|---------|------|----------|
| **This index** | `00_MASTER_INDEX.md` | Navigation, what, where, how |
| Executive Overview | `01_EXECUTIVE_SYSTEM_OVERVIEW.md` | Platform identity, architecture summary |
| Documentation Standards | `02_DOCUMENTATION_STANDARDS.md` | Naming, IDs, status codes, terminology |
| Parameter Master Register | `03_PARAMETER_MASTER_REGISTER.md` | Every parameter with unique ID |
| Parameter Classification | `04_PARAMETER_CLASSIFICATION.md` | Hierarchy map across all 51 pillars |
| System Architecture | `05_SYSTEM_ARCHITECTURE.md` | Full-stack architecture diagram and layers |

### Section 01: Business Architecture
| File | Contents |
|------|----------|
| `01_BUSINESS_ARCHITECTURE/BUSINESS_MODEL.md` | Revenue model, broker fees, fee formula |
| `01_BUSINESS_ARCHITECTURE/USER_ROLES.md` | 6 account roles, 34 admin sub-roles, capabilities |
| `01_BUSINESS_ARCHITECTURE/ACCOUNT_LIFECYCLE.md` | Registration, verification, upgrade, banning |
| `01_BUSINESS_ARCHITECTURE/MEMBERSHIP_AND_POLICIES.md` | 4-tier system, pricing, entitlements |

### Section 02: Core Functionality
| File | Contents |
|------|----------|
| `02_CORE_FUNCTIONALITY/LISTING_AND_ANNOUNCEMENTS.md` | Product/listing lifecycle, 7 classification systems |
| `02_CORE_FUNCTIONALITY/CATEGORY_AND_TAXONOMY.md` | 20,528 categories, 7 systems, hierarchy |
| `02_CORE_FUNCTIONALITY/SEARCH_AND_DISCOVERY.md` | Full-text, trigram, AI-assisted search |
| `02_CORE_FUNCTIONALITY/LOCATION_MANAGEMENT.md` | 417 locations, GPS reverse geocode, hierarchy |
| `02_CORE_FUNCTIONALITY/SELL_AND_RENT.md` | Listing types, rental fields, broker model |

### Section 03: Identity and Access
| File | Contents |
|------|----------|
| `03_IDENTITY_AND_ACCESS/AUTHENTICATION.md` | JWT, OTP, WebAuthn passkeys |
| `03_IDENTITY_AND_ACCESS/AUTHORIZATION.md` | Role matrix, portal guards, permission system |
| `03_IDENTITY_AND_ACCESS/IDENTITY_VERIFICATION.md` | Fayda/NIDP integration, KYC flow |
| `03_IDENTITY_AND_ACCESS/OTP_AND_SESSIONS.md` | OTP delivery, encryption, session management |

### Section 04: Financial System
| File | Contents |
|------|----------|
| `04_FINANCIAL_SYSTEM/PAYMENT_ARCHITECTURE.md` | Telebirr, payment orders, order types |
| `04_FINANCIAL_SYSTEM/BROKER_FEES.md` | Fee formula, tier-based rates, platform_settings |
| `04_FINANCIAL_SYSTEM/TRANSACTIONS.md` | Transaction lifecycle, wallet, ledger |
| `04_FINANCIAL_SYSTEM/RECONCILIATION.md` | FP&A, tax rules, audit trail |

### Section 05: AI and Intelligence
| File | Contents |
|------|----------|
| `05_AI_AND_INTELLIGENCE/HUNTIQ_AI.md` | AI architecture, Gemini integration, Python subprocess |
| `05_AI_AND_INTELLIGENCE/AI_GOVERNANCE.md` | Policy file structure, intent routing, out-of-domain rejection |
| `05_AI_AND_INTELLIGENCE/SEMANTIC_CLASSIFICATION.md` | Classification engine, entity discovery |

### Section 06: Security and Compliance
| File | Contents |
|------|----------|
| `06_SECURITY_AND_COMPLIANCE/SECURITY_ARCHITECTURE.md` | WebAuthn, CSRF, geoblock, rate limiting |
| `06_SECURITY_AND_COMPLIANCE/FRAUD_PREVENTION.md` | OTP blocking, referral abuse, trust & safety |
| `06_SECURITY_AND_COMPLIANCE/AUDIT_AND_COMPLIANCE.md` | Audit logs, admin hierarchy, session revocation |

### Section 07: Technical Architecture
| File | Contents |
|------|----------|
| `07_TECHNICAL_ARCHITECTURE/BACKEND.md` | Go structure, all handlers, services, workers |
| `07_TECHNICAL_ARCHITECTURE/DATABASE.md` | 61 tables, all enums, indexes, relationships |
| `07_TECHNICAL_ARCHITECTURE/FRONTEND.md` | Next.js routes, context, hooks, i18n |
| `07_TECHNICAL_ARCHITECTURE/API_REFERENCE.md` | All 180+ public + admin API endpoints |
| `07_TECHNICAL_ARCHITECTURE/INTEGRATIONS.md` | Telebirr, Fayda/NIDP, Gemini, Redis |
| `07_TECHNICAL_ARCHITECTURE/INFRASTRUCTURE.md` | Config, env vars, workers, deployment |

### Section 08: Quality and Operations
| File | Contents |
|------|----------|
| `08_QUALITY_AND_OPERATIONS/MONITORING.md` | Background workers, job logging, health |
| `08_QUALITY_AND_OPERATIONS/DEPLOYMENT.md` | Build, seed, migration, run script |

### Section 09: Validation and Audit
| File | Contents |
|------|----------|
| `09_VALIDATION_AND_AUDIT/DOCUMENT_VALIDATION_REPORT.md` | Per-document validation results |
| `09_VALIDATION_AND_AUDIT/PARAMETER_COVERAGE_REPORT.md` | Parameter counts by pillar and level |
| `09_VALIDATION_AND_AUDIT/CONTRADICTION_REGISTER.md` | Known conflicts between code, docs, DB |
| `09_VALIDATION_AND_AUDIT/DOCUMENTATION_GAP_REPORT.md` | Unverified and partially-implemented areas |

### Section 10: Change Management
| File | Contents |
|------|----------|
| `10_CHANGE_MANAGEMENT/DOCUMENT_CHANGELOG.md` | Documentation version history |

---

## How to Find a Parameter

1. **By ID:** Every parameter has a unique ID like `P-021.2.3`. Look it up in `03_PARAMETER_MASTER_REGISTER.md`.
2. **By pillar:** Use `04_PARAMETER_CLASSIFICATION.md` for the full hierarchy.
3. **By topic:** Use the section table above to find the right file.
4. **By source:** Every parameter links to its source file, DB column, or API endpoint.

## Parameter ID Format

```
P-{PILLAR}.{LEVEL1}.{LEVEL2}.{LEVEL3}
Examples:
  P-021.1.4    = Pillar 21, Category Slugs
  P-034.2.1    = Pillar 34, Broker Fee Rate
  P-012.3.2    = Pillar 12, JWT Secret validation
```

## Implementation Status Codes

| Code | Meaning |
|------|---------|
| ✅ IMPLEMENTED | Fully implemented and verified in source |
| ⚠️ PARTIAL | Partially implemented — some aspects missing |
| 🔵 PLANNED | Defined but not yet implemented |
| 🔴 DEPRECATED | Present but no longer used |
| ❓ UNVERIFIED | Cannot confirm implementation status |

## Technical Terminology

| Term | Definition |
|------|-----------|
| **Tier** | Seller/buyer membership level: `normal`, `gold`, `premium`, `ultra` |
| **Pillar** | Major documentation category (1–51) |
| **Classification System** | One of 7 category trees (SYS_PROD, SYS_SRV, SYS_EMP, SYS_GIG, SYS_MED, SYS_OPP, SYS_PRM) |
| **Canonical Entity** | A real-world product concept that can appear across multiple categories |
| **Portal** | One of 6 admin console entry points (executive, security, platform, operations, moderation, support) |
| **Capability** | An additive account function: `buyer`, `seller`, `landlord`, `renter`, `service_provider`, `advertiser` |
| **Platform Settings** | Runtime-configurable parameters stored in `platform_settings` DB table |
| **Broker Fee** | Commission deducted from seller on transaction: default 2% |
| **Listing Fee** | Time-based fee for product visibility: startup + weekly increment |
| **FP&A** | Financial Planning & Analysis module |
| **NIDP/Fayda** | Ethiopian National ID Provider — used for KYC verification |
| **Telebirr** | Ethiopian mobile money payment provider |
| **WebAuthn** | FIDO2 passkey authentication for admin accounts |

---

## Quick Reference — Key Numbers

| Metric | Value | Source |
|--------|-------|--------|
| Database tables | 61 | `information_schema.tables` |
| Migrations | 65 | `backend/internal/database/migrations/` |
| Backend handlers | 33 | `backend/internal/handler/` |
| Backend services | 30 | `backend/internal/service/` |
| Frontend app routes | 60+ | `frontend/src/app/` |
| Classification systems | 7 | `loccatdata/categories/classification-systems/` |
| Canonical categories | 20,528 | `seed.go` expectedMasterCategoryCount |
| Location nodes | 417 | `seed.go` expectedMasterLocationCount |
| Admin roles | 34 | `internal/models/passkey.go` |
| Platform setting keys | 35 | `platform_settings` table |
| Background workers | 5 | `internal/worker/` |
| Supported languages | 4 | en, am, or, ti |
| Public API endpoints | ~90 | `cmd/api/routes.go` |
| Admin API endpoints | ~90 | `cmd/api/routes.go` |

---

*This documentation was generated from direct source code inspection, database schema queries, and configuration file analysis. All numbers and claims are evidence-based.*
