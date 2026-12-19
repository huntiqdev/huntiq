# Quality Assurance Strategy

**Source:** current Go test inventory, `frontend/package.json`, Go module, documentation validator

**Review date:** 2026-12-19  
**Current scope:** source review and locally executable repository checks; deployment and provider verification are separate.

## Current QA Posture

The repository contains 18 Go test files across unit and database/repository coverage. Frontend behavioral test/spec files were not found. Some Go integration tests require `TEST_DATABASE_URL`; a successful run without it does not verify database-dependent behavior. Current command outcomes and skips are recorded in [Final Completeness Report](12_FINAL_SYSTEM_AUDIT/FINAL_COMPLETENESS_REPORT.md).

## Quality Gates

| Gate | Command or source | What it establishes |
|---|---|---|
| Backend behavior | `go test ./...` with isolated test services/configuration | Only assertions in tests that actually ran; database-dependent tests need a test database. |
| Backend static checks | `go vet ./...` | Vet diagnostics for packages; not runtime correctness. |
| Frontend types | `npm run typecheck` | TypeScript type-check result. |
| Frontend lint | `npm run lint` | Lint result for the configured source scope. |
| Frontend build | `npm run build` | Production compilation/build result, not browser journey behavior. |
| Documentation | `python3 docs/HUNTIQ_SYSTEM_DOCUMENTATION/12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/11_DOCUMENTATION_VALIDATION/validate_docs.py` | Markdown structure, metadata, links/anchors, and Mermaid fence/header checks. |

Do not treat an npm test script as coverage when no test files are present. Do not treat migration files as proof the production database has applied them.

## Release Evidence

For each release, record the commit, command, result, environment, and skipped tests. Use an isolated database for integration tests. Provider sandbox/live verification must be recorded separately and must not use real customer transactions as test evidence. Browser coverage should be added for registration, listing, enquiry, membership, and privileged admin workflows.
