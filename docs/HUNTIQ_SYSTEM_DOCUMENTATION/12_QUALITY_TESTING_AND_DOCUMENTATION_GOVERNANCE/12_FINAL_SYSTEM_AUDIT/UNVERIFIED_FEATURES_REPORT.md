# Unverified Features Report

**Source:** current Go test inventory, implementation status register, and operational evidence limits

**Review date:** 2026-12-19  
**Scope:** capability evidence that is not established by repository source and the tests actually executed.

## Current Verification Limits

The repository contains 18 Go test files, including unit tests and database/repository integration tests. This count is source inventory, not a test pass result. There are no frontend test/spec files and no automated browser E2E suite. Database-backed Go tests require an isolated `TEST_DATABASE_URL`; skipped tests do not count as verification. See the [final completeness report](FINAL_COMPLETENESS_REPORT.md) for commands run during this audit.

| Capability | Why unverified or partial | Next evidence needed |
|---|---|---|
| Live PostgreSQL schema and migration state | Migration files through 077 are checked in; the production migration ledger and schema were not inspected. | Read-only production verification through approved operations; disposable-database upgrade tests. |
| Global single active session | Source and unit tests exist; database concurrency and deployment rollout are unverified. | PostgreSQL concurrency tests, cross-client/browser tests, rollout and rollback evidence. |
| Full admin role, permission, scope matrix | Selected middleware/model/repository tests exist; every route and live assignment was not exercised. | Isolated PostgreSQL route/permission matrix tests and authorized live assignment review. |
| Admin passkey journeys | Source and selected tests exist; authenticators/browser ceremonies and recovery are not tested here. | Browser/device enrollment, login, recovery, and privileged action tests. |
| Payment provider verification | Telebirr/CBE adapters fail closed; no live provider contract or connectivity is available. | Official merchant integration, authenticated query/callback, reconciliation, sandbox and controlled live tests. |
| Manual payment investigation | Migration 076 and source workflow exist; reference is only a claim until external evidence is reviewed. | Database migration verification, reviewer separation/replay tests, operational evidence procedure. |
| SMS delivery | AfroMessage adapter is present; provider account, connectivity, and delivery receipts are unverified. | Approved sandbox credentials and delivery/failure/retry observations. |
| Account recovery and OTP delivery | Service paths and tests cover selected behavior; email provider is not injected and SMS delivery is unverified. | Complete replay/expiry/throttle tests and provider delivery verification. |
| Listing and enquiry journeys | Handlers and UI exist; current full browser path was not run in this audit. | Isolated-stack browser tests for listing, contact privacy, status and enquiry. |
| Search relevance and taxonomy quality | Source, migrations, and alias resolution exist; live data quality and relevance have no measured result. | Approved dataset checks and representative relevance evaluation. |
| AI behavior and resilience | Go/Python source exists; external model access, failure injection, language quality, and safety evaluation are not verified here. | Deterministic contract tests plus provider sandbox/failure tests and documented evaluation set. |
| Upload privacy and storage durability | Upload routes/components exist; production storage ACL, cleanup, and retention are not verified. | Adversarial file tests, access-control tests, and operational storage/cleanup evidence. |
| Backups, restore, monitoring, alerting, disaster recovery | Configuration/runbook documentation does not prove deployed operations. | Successful restore drill, telemetry/alert checks, incident exercise, and capacity/load results. |
| Accessibility, low bandwidth, localization completeness | Frontend source and locale files exist; conformance and slow-network behavior have no test evidence. | Accessibility audit and representative device/network/browser checks. |

## Interpretation

`UNVERIFIED` describes the evidence boundary, not necessarily missing source code. `BLOCKED` is used where an unavailable dependency prevents the required capability, including production Telebirr/CBE processing. Current status and source locations are maintained in the [implementation status register](../10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
