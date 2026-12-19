# Code Quality and Standards

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** PARTIALLY_ENFORCED — CI runs selected frontend and Go checks; the repository does not define a complete architecture-lint or security-scanning policy.  
**Sources:** `.github/workflows/webpack.yml`, `backend/internal/`, `frontend/src/`, `backend/internal/database/migrations/`

## Backend Structure

The backend is organized into Fiber routes/handlers, services, repositories, models, middleware, workers, and integrations. A common request path is route and middleware → handler → service → repository → PostgreSQL. Treat this as the prevailing organization, not an invariant: inspect the concrete call path because direct dependencies and special-purpose flows exist.

Repositories contain much of the SQL and values are generally passed as query parameters. Dynamic query structure must still be reviewed for allowlisting and safe construction. Migrations are versioned and validated by the CI script; this does not establish that every migration is idempotent or that a deployed database has applied them.

## Frontend Structure

The frontend uses Next.js App Router with TypeScript/TSX, ESLint, and Tailwind. Authentication, locale, and theme contexts provide shared client state; no external state-management library is declared in `package.json`. These choices do not establish that all components follow a uniform pattern or that the UI is fully localized/accessibility-conformant.

## Enforced CI Checks

The checked-in workflow runs `npm run lint`, `npm run typecheck`, and `npm run build`; it validates migrations, runs `go test ./...`, and builds the API binary. It does not configure a dedicated Go formatter/static-analysis step, dependency vulnerability scan, browser test, or load test. A workflow definition is not evidence of a successful run for a particular revision.

When changing cross-layer behavior, preserve parameterized SQL, context cancellation, route-specific authorization, error contracts, migration compatibility, and localized user-facing strings. Verify each property through the relevant code path and tests rather than relying on this page as a blanket guarantee.
