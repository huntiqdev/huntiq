# Source Traceability Report

**Review date:** 2026-12-19  
**Scope:** current-state claims in the requirements, implementation, API, database, security, integration, and validation registers.

## Method

The audit compared high-risk current-state claims with checked-in Go routes/services/repositories, frontend route/components, migration filenames and SQL, environment/dependency manifests, and the current Go test inventory. The repository-wide documentation validator checks links and metadata. Targeted source-path scanning found and corrected stale handler, model, form, and migration references.

This is not evidence that every sentence in every retained Markdown file was individually matched to a source line. The [document inventory](DOCUMENT_INVENTORY.md) marks which files changed and records where deployment/provider/database evidence remains unavailable. Older reconnaissance, changelogs, baseline matrices, and advancement reports remain dated historical material.

## Current Source Anchors

| Domain | Primary anchors | Evidence limit |
|---|---|---|
| Business and product | Functional requirements, business rules, workflow docs; relevant handlers/services | Some requirements are approved future work and are labeled separately. |
| Identity and authorization | `backend/internal/service/`, `backend/internal/middleware/`, `backend/internal/models/user.go`, `backend/internal/models/admin_scope.go`, migrations 067–072 | Live users, roles, assignments, and deployed migration state were not inspected. |
| Taxonomy/location | Category/location handlers, services, repositories; migrations 054 and 059–070 | Seeded/live data quality and coverage are unverified. |
| Broker workflow | Buyer/seller handlers and repositories; migration 022 | Records do not prove external transaction completion or settlement. |
| Payments and finance | `backend/internal/payment/`, payment/membership services, migrations 073–076 | No production merchant account or provider settlement evidence was available. |
| SMS and external integrations | SMS services/adapters, config, migration 075 | Credentials, connectivity, and delivery are unverified. |
| AI | `backend/internal/ai/`, `backend/ai/script.py`, `backend/ai/policy.json` | External model access and runtime evaluation are unverified. |
| Security | Middleware, auth/session/approval services, route gates, security migrations and tests | Source/test evidence is partial; no production assessment or penetration test was performed. |
| Database | `backend/internal/database/migrations/`, migration runner, models/repositories | Checked-in migrations run through 077; live database state was not queried. |
| Frontend and API | `frontend/src/app/`, `frontend/src/components/`, API clients, `backend/cmd/api/routes.go` | Source registration does not prove end-to-end behavior; frontend behavioral tests are absent. |
| Operations | Compose/deployment/config files, CI workflow, workers, runbooks | No deployed monitoring, restore drill, or load-test evidence was available. |

## Traceability Rule

Use the owning documents and registers in [Duplication and Authority Map](../11_DOCUMENTATION_VALIDATION/DUPLICATION_REPORT.md). For each capability, state its source path, status, actual verification, and remaining limit. Missing production or provider evidence stays `UNVERIFIED` or `BLOCKED`; it is not inferred from code structure.
