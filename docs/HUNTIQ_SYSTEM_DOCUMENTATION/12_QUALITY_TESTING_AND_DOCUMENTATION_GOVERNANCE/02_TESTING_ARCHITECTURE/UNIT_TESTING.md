# Unit Testing

**Source:** repository Go test files, `frontend/package.json`, and isolated test requirements in source

**Review date:** 2026-12-19  
**Status:** Current source inventory; execution results are recorded separately in the audit report.

## Current Coverage

The backend contains Go tests for session authority, admin permissions and scope, approval workflows, location policy, OTP/SMS behavior, payment provider fail-closed behavior, payment simulator configuration, privacy redaction, and database/repository behavior. The current tree contains 18 Go test files. `admin_governance_integration_test.go` and database/repository tests need PostgreSQL; they skip or cannot complete without an isolated test database.

There are no frontend `*.test.*` or `*.spec.*` files in the current tree. `frontend/package.json` declares a Node test command, but the configured tests were not found. The AI package has no `service_test.go`; do not treat AI behavior as unit-tested based on implementation files alone.

## Verification Boundary

| Area | Source evidence | Current limit |
|---|---|---|
| Session/auth and admin policy | `backend/internal/service/*_test.go`, `backend/internal/middleware/*_test.go`, `backend/internal/models/*_test.go` | Test execution proves only the covered cases; it does not establish browser, device, or production behavior. |
| Payment/SMS/privacy | `backend/internal/payment/provider_pending_test.go`, service tests, handler privacy test | Provider credentials/connectivity and delivery are not proven by unit tests. |
| Database/repositories | `backend/internal/database/migrate_test.go`, repository tests | Requires a test database for integration assertions; production schema is not inspected here. |
| Frontend | No test/spec source files found | Typecheck/lint/build are not frontend behavioral tests. |

Run the backend suite with an isolated `TEST_DATABASE_URL` when database-backed tests are intended. Never point it at production. For routine package tests without a database, note skipped integration cases in the command output. The latest commands and outcomes belong in the dated audit report rather than being copied into this evergreen page.

## Coverage Gaps

- Add frontend tests for route guards, listing forms, localized flows, API error handling, and contact privacy.
- Add API and PostgreSQL integration tests for end-to-end authorization, session replacement/revocation, payment verification, and migration upgrades.
- Add AI contract tests using deterministic stubs; do not require live Gemini access.
- Add browser tests for seller, buyer, membership, and admin journeys.
