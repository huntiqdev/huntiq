# Documentation Coverage Report

**Source:** repository-wide Markdown inventory and `validate_docs.py`

**Review date:** 2026-12-19  
**Inventory:** [Repository-wide Markdown inventory](../12_FINAL_SYSTEM_AUDIT/DOCUMENT_INVENTORY.md)

## Scope and Coverage

The inventory covers all repository Markdown files, not only the HUNTIQ documentation tree. It includes the root README and operational notes, `frontend/AGENTS.md`, all files in `docs/HUNTIQ_SYSTEM_DOCUMENTATION/`, and any nested Markdown discovered by the validator.

| Area | Current documentation | Evidence boundary |
|---|---|---|
| Business and product | Pillar 01 requirements, rules, workflows, revenue model, and risks | Requirements and business policy are kept distinct from source implementation. |
| Identity and access | Pillar 02 authentication, sessions, permissions, identity, and account workflows | Production assignments, provider delivery, and browser ceremonies are not established here. |
| Catalog and discovery | Pillar 03 taxonomy, location, listings, search, and media | Deployed data quality and end-to-end relevance remain unverified. |
| Broker and opportunities | Pillar 04 enquiries, opportunity lifecycle, and connection rules | An enquiry does not establish a sale, payment, or settlement. |
| Payments and finance | Pillar 05 provider state, payment verification, membership, and finance | Telebirr/CBE live processing is blocked; simulator is test-only. |
| Communications and integrations | Pillar 06 SMS, notifications, and external provider boundaries | Provider access/delivery is unverified; absent integrations remain explicit. |
| AI | Pillar 07 architecture, policy, classification, and fallback behavior | Runtime provider access and safety/performance are not verified by source review. |
| Security and privacy | Pillar 08 controls, threat model, privacy, and remediation | Source/unit evidence is not a penetration test or production assurance. |
| Database | Pillar 09 migrations, schema, relationships, lifecycle, and recovery | Checked-in migrations run through 077; deployed schema and backup restoration are unverified. |
| Application and API | Pillar 10 backend, frontend, routes, configuration, and contracts | Static route registration does not prove every endpoint at runtime. |
| Infrastructure and operations | Pillar 11 local setup, deployment, resources, monitoring, and recovery | Deployment telemetry, production backups, and load capacity lack verified operational evidence. |
| Quality and governance | Pillar 12 testing, registers, documentation validation, and audit reports | Go tests exist; frontend behavioral tests and full browser E2E are absent. |

## Validation Limits

The validator checks repository Markdown discovery, non-empty files, document metadata, relative links/anchors, pillar indexes, and Mermaid fence/header structure. It does not render diagrams, establish that every detailed source claim remains current, connect to the production database, call external providers, or verify deployed behavior. The inventory marks historical and updated documents and points to remaining verification limits rather than claiming blanket source validation.
