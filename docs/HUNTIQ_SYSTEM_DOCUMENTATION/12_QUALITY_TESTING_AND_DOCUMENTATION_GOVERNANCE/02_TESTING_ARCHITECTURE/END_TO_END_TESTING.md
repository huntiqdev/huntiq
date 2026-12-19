# End-to-End Testing

**Source:** current repository test inventory and `frontend/package.json`

**Review date:** 2026-12-19

## Current State

No automated browser E2E suite or frontend test/spec files were found in the current repository. The frontend npm test script does not currently correspond to discovered frontend tests. Manual browser checks mentioned in historical sprint notes are dated evidence and do not establish that those flows work in the current worktree.

The Go tests under `backend/internal` exercise selected package and database boundaries, but there is no assembled application E2E suite at `backend/cmd/api/master_e2e_test.go`. A passing Go test run must not be described as browser or full-stack verification.

## Recommended Critical Journeys

1. Register/sign in, recover account, and verify session replacement across two clients.
2. Create a listing, classify it, attach location/media, and confirm its moderation state.
3. Search and submit an enquiry; verify an enquiry is not recorded as a completed sale or payment.
4. Submit a membership payment reference and verify it stays pending until the authorized independent-review workflow is completed.
5. Exercise admin portal access using role, permission, and city-scope boundaries.
6. Switch supported locales and check the main registration, listing, search, and membership flows.

When adding browser automation, use isolated test accounts/data and mock external providers. Record any manual run with date, commit, environment, and observed outcome; do not carry historical sprint claims forward as current results.
