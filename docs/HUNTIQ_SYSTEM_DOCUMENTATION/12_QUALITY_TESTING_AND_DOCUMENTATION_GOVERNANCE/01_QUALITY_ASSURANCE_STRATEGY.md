# Quality Assurance Strategy

**Source:** cleanup-sprint history, `frontend/package.json`, `backend/Makefile`, route/rate-limit review of `backend/cmd/api/routes.go`

## Current QA Posture

During the master cleanup sprint, the repository's automated tests were deliberately removed: 25 Go test files (including `cmd/api/master_e2e_test.go` and `internal/database/migrate_test.go`), 10 Python tests, and 2 frontend test files were deleted, alongside `scratch/` artifacts and `__pycache__` directories. The retained quality gates are compile/type/build verification plus targeted manual validation.

## Retained Automated Gates

| Gate | Command/Location | Scope |
|------|------------------|-------|
| Backend compile | `go build` (Makefile targets) | Whole Go module |
| Frontend types | `npm run typecheck` (`tsc --noEmit`) | All frontend TypeScript |
| Frontend lint | `npm run lint` (ESLint over `src`) | Frontend source |
| Frontend build | `npm run build` / CI webpack workflow | Production bundle compile |
| Config fail-secure startup | `config.Load()` fatal checks | Deployment correctness at boot |
| Migration integrity | `schema_migrations` recording of all 65 versions | Schema state |

## Manual Verification Practice Used During Sprints

| Verification | Method |
|---------------|--------|
| API route/auth/permission correctness | Route-table review of `routes.go` (~394 routes) against role/permission gates |
| Runtime flows (home page, GPS location search, banner/i18n keys, language selector) | Browser-driven smoke checks per fix, committed after observation |
| Taxonomy restructures (45→14 family merge, node archival) | Count reconciliation (20,528→ smaller active set, zero lost nodes reported) and collision checks |
| Migration consolidation (79→65) | Live database set to recorded state; startup re-run passing |
| AI domain behavior | Prompt-level checks for out-of-domain rejection, privacy intents, fallback replies |

## Strategy Principles Going Forward

1. Build/type gates stay mandatory for every commit.
2. Any restored automated testing should begin with the highest-leverage, lowest-maintenance suites: route auth/permission contract tests and config startup validation.
3. Registry-driven manual QA: use this pillar's registers (API master register, implementation status) as checklists for release smoke passes.

## Explicit Non-Claims

- No statement in this pillar asserts current unit/integration/E2E coverage; those suites do not exist in the repository at documentation time.
