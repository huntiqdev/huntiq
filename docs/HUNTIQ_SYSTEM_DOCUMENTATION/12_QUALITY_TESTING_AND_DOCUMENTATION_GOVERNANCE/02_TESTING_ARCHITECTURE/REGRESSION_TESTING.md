# Regression Testing

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** PARTIALLY_IMPLEMENTED — CI runs focused Go tests and frontend static/build checks; automated frontend behavior coverage was not found.  
**Sources:** `.github/workflows/webpack.yml`, `backend/**/*_test.go`, `frontend/package.json`, `backend/scripts/validate_migrations.sh`

## Current Regression Gates

The checked-in GitHub Actions workflow runs frontend ESLint, TypeScript checking, and a Next.js build; validates backend migrations; runs Go tests; and builds the API binary. The Go tests cover selected packages and cases, not every route or user journey. No frontend test/spec files or browser E2E suite were found. `npm test` is declared, but its configured test files were not found in the frontend tree.

These are source-level CI definitions; this page does not assert that a particular commit's workflow passed. The dated audit report records commands actually run during this documentation task.

## Useful Regression Boundaries

Prioritize tests around API contracts consumed by the frontend, session replacement/revocation, admin role and scope checks, payment review/entitlement state, listing lifecycle, migration upgrades, and locale key completeness. Add browser journeys only with controlled test data and mocked external providers. Record failures and exact environment/commit in the test result rather than relying on historical sprint notes.
