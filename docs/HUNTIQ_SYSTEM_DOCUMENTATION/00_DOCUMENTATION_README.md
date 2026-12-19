# HUNTIQ System Documentation — Reader Guide

**Document ID:** DOC-README  
**Pillar:** Root  
**Review date:** 2026-12-19

## Purpose and authority

This documentation describes the HUNTIQ repository as checked in and the approved business requirements that remain future work. Source code, migrations, and configuration establish what is present in the repository; tests establish only the behavior they exercise. A repository inspection does not establish production deployment, live database state, provider access, or operational readiness.

The [master index](00_MASTER_INDEX.md) is the entry point. The [implementation status register](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md) is authoritative for platform capability status. The [database register](09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/COMPLETE_SCHEMA_REGISTER.md), [API endpoint register](10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/ENDPOINT_REGISTER.md), [security control register](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/SECURITY_CONTROL_REGISTER.md), and [full Markdown inventory](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/DOCUMENT_INVENTORY.md) are authoritative within their scopes.

## Implementation status vocabulary

Use these values for capabilities. A document's review state is separate from its feature status.

| Status | Meaning |
|---|---|
| `IMPLEMENTED` | Source and available verification evidence establish the stated behavior within its documented scope. |
| `PARTIALLY_IMPLEMENTED` | Some behavior exists; named limitations prevent treating the full requirement as complete. |
| `IN_PROGRESS` | Current source changes demonstrate active implementation, but completion is not established. |
| `PLANNED` | Approved requirement or design with no completed implementation. |
| `NOT_IMPLEMENTED` | The capability was checked for and is absent. |
| `BLOCKED` | Work depends on a verified unavailable dependency or decision. |
| `UNVERIFIED` | Available source and test evidence cannot establish the claim. |
| `DEPRECATED` | Present but no longer recommended or supported. |
| `REMOVED` | Previously present and confirmed removed. |

Where relevant, distinguish source implementation, automated test coverage, live database verification, external provider verification, and production deployment. Do not use `ACTIVE`, `DEMO_MODE`, or `UNAVAILABLE` as substitutes for the status vocabulary; explain these as operating conditions or dependency states.

## Navigate by role

- **New developer:** [system architecture](10_APPLICATION_AND_API_ARCHITECTURE/01_SYSTEM_ARCHITECTURE.md), [backend overview](10_APPLICATION_AND_API_ARCHITECTURE/02_BACKEND_GO_FIBER/BACKEND_OVERVIEW.md), [frontend overview](10_APPLICATION_AND_API_ARCHITECTURE/03_FRONTEND_NEXTJS/FRONTEND_OVERVIEW.md), then [local development](11_INFRASTRUCTURE_AND_OPERATIONS/03_LOCAL_DEVELOPMENT_ENVIRONMENT.md).
- **Product or business reviewer:** [business requirements](01_BUSINESS_AND_PRODUCT_ARCHITECTURE/04_BUSINESS_REQUIREMENTS.md), [business rules](01_BUSINESS_AND_PRODUCT_ARCHITECTURE/05_BUSINESS_RULES_AND_CONSTRAINTS.md), and [workflows](01_BUSINESS_AND_PRODUCT_ARCHITECTURE/09_BUSINESS_WORKFLOWS.md).
- **Security reviewer:** [threat model](08_SECURITY_AND_COMPLIANCE/03_THREAT_MODEL_AND_RISK_REGISTER.md), [security audit](08_SECURITY_AND_COMPLIANCE/SECURITY_AUDIT_AND_REMEDIATION_STATUS.md), and the security control register.
- **Database reviewer:** [database overview](09_DATA_AND_DATABASE_ARCHITECTURE/01_DATABASE_OVERVIEW.md), [schema register](09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/COMPLETE_SCHEMA_REGISTER.md), and [migration architecture](09_DATA_AND_DATABASE_ARCHITECTURE/06_MIGRATION_ARCHITECTURE.md).
- **API or integration reviewer:** [endpoint register](10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/ENDPOINT_REGISTER.md), [integration register](06_COMMUNICATION_AND_EXTERNAL_INTEGRATIONS/04_EXTERNAL_SERVICE_INTEGRATIONS/INTEGRATION_REGISTER.md), and payment documents in Pillar 05.

## Repository facts and limits

- Backend module: Go 1.26.0, Fiber v2.52.16 (`backend/go.mod`).
- Frontend dependencies: Next.js 16.4.6 and React 19.3.1 (`frontend/package.json`).
- PostgreSQL schema changes are in `backend/internal/database/migrations/`; checked-in migration files run through 077. The live database was not inspected.
- API routes are registered in `backend/cmd/api/routes.go` and related route-registration methods. Avoid fixed route totals; grouped and conditional registrations can change the count.
- The frontend uses the Next.js App Router under `frontend/src/app/`.
- A development payment simulator is not a payment provider. No genuine Telebirr or CBE payment flow is verified.
- The six named admin consoles and Finance workspace share the same Next.js application and backend authorization system. Live accounts and assignments were not inspected.

## Maintenance

Update the relevant authoritative document when source routes, migrations, business rules, provider behavior, configuration, or tests change. Include source paths and verification method. Update derived indexes and registers in the same change. Use the [documentation validation guide](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/11_DOCUMENTATION_VALIDATION/DOCUMENT_VALIDATION_AUTOMATION.md) and the [ownership register](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/15_DOCUMENT_OWNERSHIP_AND_REVIEW.md) before reporting a document complete.
