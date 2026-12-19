# HUNTIQ System Documentation — Master Index

**Document ID:** DOC-000  
**Review date:** 2026-12-19
**Scope:** Checked-in source and documented requirements; production state is outside this repository review.

## Current system summary

HUNTIQ is a listing and central-broker enquiry platform for sale, rental, service, employment, and announcement opportunities. The application records listings, enquiries, membership/payment workflow records, and administrative decisions. An enquiry or declared transaction outcome does not establish settlement of the underlying buyer–seller transaction. HUNTIQ must not be described as an escrow or goods-checkout marketplace.

The repository contains a Go 1.26/Fiber v2 API, a Next.js 16 App Router frontend, and PostgreSQL migrations through 077. Six named administration consoles and the Finance workspace are implemented within one application and identity system. This is a source-state summary; it does not assert live deployment, migration application, provider credentials, or production readiness.

The documentation tree passes structural and link validation, but the full source-level Markdown audit is still in progress. The [current audit report](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/FINAL_COMPLETENESS_REPORT.md) records retained files that have not yet been individually source-verified.

### Capability status snapshot

| Capability | Current status | Evidence and limit |
|---|---|---|
| User accounts, password login, OTP flows, recovery, and session authority | `PARTIALLY_IMPLEMENTED` | Go auth services, middleware, and migrations 023/045/068; provider delivery and all account workflows are not production-verified. |
| Listings, category/classification, location, and search | `PARTIALLY_IMPLEMENTED` | Handlers, services, repositories, migrations, and frontend routes exist; full workflow and data coverage are not runtime-verified. |
| Buyer/seller enquiries and broker workflow | `PARTIALLY_IMPLEMENTED` | `order_requests` and related handlers exist; enquiry records are not proof of completed or paid transactions. |
| Broker transaction fees and seller payouts | `NOT_IMPLEMENTED` | Current seller agreement reports remain unverified and store zero broker fee and seller proceeds; referral rewards are separate. |
| Membership entitlements | `PARTIALLY_IMPLEMENTED` | Tier and entitlement code exists; genuine paid activation depends on verified payment evidence. |
| User account deletion and erasure | `NOT_IMPLEMENTED` | Current route/service review found no complete self-service deletion and retention workflow. |
| Development payment simulator | `IMPLEMENTED` for isolated test behavior | Development-only routes and test-account restrictions exist; it moves no money and cannot prove production payment. |
| Telebirr and CBE production payment | `BLOCKED` | Adapters fail closed pending official merchant integration and end-to-end verification. |
| AfroMessage SMS | `PARTIALLY_IMPLEMENTED` | Provider adapter and configuration exist; connectivity, merchant account, and delivery were not verified. |
| Admin authentication, permissions, geographic scopes, and approvals | `PARTIALLY_IMPLEMENTED` | Source and migrations 066–073 include these controls; database rollout, browser ceremonies, and complete scope/approval coverage remain unverified. |
| AI assistant and Gemini integration | `PARTIALLY_IMPLEMENTED` | Go/Python integration exists; runtime credentials, external service behavior, and production controls were not verified. |
| LinkedIn login, WebSocket messaging, automated backups and observability pipelines | `NOT_IMPLEMENTED` or `UNVERIFIED` as scoped in the status register | Interfaces, route names, or planned documents do not prove a working integration. |

For detailed feature evidence and gaps, see the [implementation status register](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md), [integration register](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/EXTERNAL_INTEGRATION_REGISTER.md), and [final audit report](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/FINAL_COMPLETENESS_REPORT.md).

## Documentation map

| # | Pillar | Index |
|---|---|---|
| 01 | Business and Product Architecture | [Domain index](01_BUSINESS_AND_PRODUCT_ARCHITECTURE/00_DOMAIN_INDEX.md) |
| 02 | User Identity and Access Management | [Domain index](02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/00_DOMAIN_INDEX.md) |
| 03 | Core Platform and Discovery | [Domain index](03_CORE_PLATFORM_AND_DISCOVERY/00_DOMAIN_INDEX.md) |
| 04 | Central Broker and Opportunity System | [Domain index](04_CENTRAL_BROKER_AND_OPPORTUNITY_SYSTEM/00_DOMAIN_INDEX.md) |
| 05 | Financial and Payment System | [Domain index](05_FINANCIAL_AND_PAYMENT_SYSTEM/00_DOMAIN_INDEX.md) |
| 06 | Communication and External Integrations | [Domain index](06_COMMUNICATION_AND_EXTERNAL_INTEGRATIONS/00_DOMAIN_INDEX.md) |
| 07 | AI and Intelligence | [Domain index](07_AI_AND_INTELLIGENCE/00_DOMAIN_INDEX.md) |
| 08 | Security and Compliance | [Domain index](08_SECURITY_AND_COMPLIANCE/00_DOMAIN_INDEX.md) |
| 09 | Data and Database Architecture | [Domain index](09_DATA_AND_DATABASE_ARCHITECTURE/00_DOMAIN_INDEX.md) |
| 10 | Application and API Architecture | [Domain index](10_APPLICATION_AND_API_ARCHITECTURE/00_DOMAIN_INDEX.md) |
| 11 | Infrastructure and Operations | [Domain index](11_INFRASTRUCTURE_AND_OPERATIONS/00_DOMAIN_INDEX.md) |
| 12 | Quality, Testing and Documentation Governance | [Domain index](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/00_DOMAIN_INDEX.md) |

## Authoritative references

| Topic | Source of truth |
|---|---|
| Business requirements | [Functional requirements](01_BUSINESS_AND_PRODUCT_ARCHITECTURE/04_BUSINESS_REQUIREMENTS.md) and [business rules](01_BUSINESS_AND_PRODUCT_ARCHITECTURE/05_BUSINESS_RULES_AND_CONSTRAINTS.md) |
| Non-functional requirements | [NFR specification](01_BUSINESS_AND_PRODUCT_ARCHITECTURE/13_NON_FUNCTIONAL_REQUIREMENTS.md) |
| API routes | [Endpoint register](10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/ENDPOINT_REGISTER.md); registrations in `backend/cmd/api/routes.go` |
| Schema and migrations | [Schema register](09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/COMPLETE_SCHEMA_REGISTER.md); SQL files in `backend/internal/database/migrations/` |
| Security controls | [Security control register](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/SECURITY_CONTROL_REGISTER.md) and [security audit](08_SECURITY_AND_COMPLIANCE/SECURITY_AUDIT_AND_REMEDIATION_STATUS.md) |
| Current gaps and contradictions | [Documentation gap register](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/11_DOCUMENTATION_VALIDATION/DOCUMENTATION_GAP_REGISTER.md) and [contradiction register](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/11_DOCUMENTATION_VALIDATION/CONTRADICTION_REGISTER.md) |
| All Markdown files | [Full document inventory](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/DOCUMENT_INVENTORY.md) |

## Architecture diagrams

| Subject | Document |
|---|---|
| System topology and trust boundaries | [System architecture](10_APPLICATION_AND_API_ARCHITECTURE/01_SYSTEM_ARCHITECTURE.md) |
| Backend request and middleware flow | [Middleware architecture](10_APPLICATION_AND_API_ARCHITECTURE/02_BACKEND_GO_FIBER/MIDDLEWARE_ARCHITECTURE.md) |
| Admin authentication, scopes, and approvals | [Administration implementation report](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/ADMINISTRATION_ARCHITECTURE_IMPLEMENTATION_REPORT.md) |
| Data entities and lifecycle | [ERD and data flows](09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/ERD_AND_DATA_FLOWS.md) |
| Payment lifecycle | [Payment lifecycle](05_FINANCIAL_AND_PAYMENT_SYSTEM/02_PAYMENT_PROCESSING/PAYMENT_LIFECYCLE.md) |
| Security trust boundaries | [Threat model](08_SECURITY_AND_COMPLIANCE/03_THREAT_MODEL_AND_RISK_REGISTER.md) |

## Review notes

The [reconnaissance reports](00_EXISTING_DOCUMENTATION_RECONNAISSANCE.md) and Pillar 12 reports record earlier snapshots and are not live system telemetry. Do not reuse historical route/table totals or account lists as current facts. Mermaid diagrams were checked for fences and recognized diagram headers; renderer output was not independently verified. See the [final report](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/FINAL_COMPLETENESS_REPORT.md) for validation results and remaining unknowns.
