# Undocumented Features Report

**Source:** current capability/status registers and focused source review

**Review date:** 2026-12-19  
**Inputs:** current implementation status, API/database/security/integration registers, and repository source review.

## Scope

This pass checked the major capability surfaces against their owning documentation: business workflows, authentication and administration, listings/search/taxonomy/location, broker enquiries, payments/membership, SMS and external integrations, AI, security, database, frontend/API, and operations. Route and schema lists are maintained in dedicated registers; this report intentionally avoids unstable aggregate counts.

## Coverage Findings

| Surface | Owning documentation | Remaining documentation or verification gap |
|---|---|---|
| Business requirements and rules | Pillar 01; business rule and requirements traceability registers | Detailed source implementation is partial for multiple requirements; see status column/evidence. |
| Account, session, admin role/scope/approval | Pillars 02 and 08; admin architecture and security registers | Live assignments, deployment and complete consuming approval workflows are unverified/partial. |
| Listings, taxonomy, location, search and media | Pillar 03; schema and API registers | Seed/live dataset quality and full browser behavior are unverified. |
| Broker enquiries and opportunity lifecycle | Pillar 04; business rules and schema registers | Enquiry is not proof of completed sale/payment; settlement functionality is outside current support. |
| Membership, payment, finance | Pillar 05; provider and implementation registers | Real Telebirr/CBE payment is blocked; manual evidence review is scoped and migration rollout unverified. |
| SMS, notifications, other external providers | Pillar 06; external integration register | Connectivity, delivery, and provider contracts remain unverified where stated. |
| AI assistant and classification | Pillar 07 | Runtime provider access, performance, and broad evaluation remain unverified. |
| Security and privacy | Pillar 08; control register | Production assurance, retention execution, and penetration testing remain outstanding. |
| Database schema and lifecycle | Pillar 09; complete schema and object registers | Production schema/ledger, restore, and retention jobs require operational verification. |
| Frontend/API and deployment | Pillars 10–11 | API contract runtime and browser E2E evidence are incomplete; frontend behavioral suite is absent. |
| Testing/governance | Pillar 12 | 18 Go test files exist; no frontend test/spec files or automated browser E2E suite were found. |

## Result

No major domain identified in the reviewed source surfaces lacks an owning documentation area. This is a domain coverage finding, not a claim that every endpoint, table, component, or sentence has been exhaustively documented or runtime verified. The per-file [inventory](DOCUMENT_INVENTORY.md), [API register](../10_MASTER_REGISTERS/API_MASTER_REGISTER.md), and [schema register](../../09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/COMPLETE_SCHEMA_REGISTER.md) provide detailed navigation and limits.

## Maintenance

When adding a route, table, provider, background job, or user journey, update its owning domain document and appropriate register in the same change. New behavior remains `UNVERIFIED` until its test or operational evidence is recorded.
