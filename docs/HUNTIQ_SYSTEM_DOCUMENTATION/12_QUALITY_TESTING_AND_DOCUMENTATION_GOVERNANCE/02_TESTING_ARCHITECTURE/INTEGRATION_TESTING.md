# Integration Testing

**Source:** current Go test inventory, backend repository tests, and `backend/cmd/api/routes.go`

**Review date:** 2026-12-19

## Current Coverage

The repository contains focused Go integration tests, including `backend/internal/repository/admin_governance_integration_test.go`, `backend/internal/repository/payment_exception_repo_test.go`, `backend/internal/database/migrate_test.go`, and `backend/internal/handler/product_privacy_test.go`. Their coverage is limited to the cases in those files. Database-backed tests require an isolated PostgreSQL test database; no production database or provider is assumed.

No assembled API-wide `backend/cmd/api/master_e2e_test.go` exists. No frontend browser-test suite is present. The current source inventory is not evidence that every integration test has passed; consult the dated validation report for commands actually executed and skips/failures.

## Integration Boundaries to Cover

| Boundary | Acceptance evidence needed |
|---|---|
| Fiber router and middleware | Auth, CSRF, rate limit, role/permission and scope behavior for representative route families. |
| Handler, service, repository, PostgreSQL | Request validation, authorization, transaction rollback, constraints, and persisted results. |
| Global session authority | Concurrent logins, replacement rollback, old access/refresh rejection, and cross-admin/marketplace session behavior. |
| Payment verification | User reference remains pending; authorized review uses independent evidence and atomic decision/entitlement updates; replay is rejected. |
| Migration lifecycle | Fresh database and supported upgrade path; migration state is compared with the expected manifest. |
| SMS/provider boundaries | Deterministic adapter tests; live delivery/provider verification is a separate operational check. |

Use a disposable database and explicit test credentials. Do not let integration tests migrate or mutate a production database. Keep external providers stubbed unless a dedicated provider sandbox is configured.
