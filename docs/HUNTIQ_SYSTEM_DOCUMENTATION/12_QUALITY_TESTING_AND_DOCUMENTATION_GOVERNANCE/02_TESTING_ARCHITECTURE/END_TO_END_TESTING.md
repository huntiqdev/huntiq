# End-to-End Testing

**Source:** deletion history (`backend/cmd/api/master_e2e_test.go` and frontend test files removed); browser-driven sprint verification

## Historical Coverage (Removed)

End-to-end verification previously existed in two layers: the backend master E2E suite (removed) and two frontend test files consumed by the `node --test tests/**/*.test.mjs` script hook that still remains declared in `frontend/package.json`. The tests directory contents were deleted; the script target itself is dormant.

## E2E Verification Actually Practiced

During feature sprints, end-to-end validation was performed manually in the browser against locally running full stacks (Next.js dev server + Go API + PostgreSQL + AI engine). Recorded examples include:

| Scenario Verified | Outcome Recorded |
|-------------------|------------------|
| Home page discovery flow (location gate → intent) | Defects found (3-hop journey, infinite render loop, tire-card ordering) then fixed and committed (`ea38c80`) |
| GPS detection and hierarchy search | Wrong response key found (`resolved_levels` vs `matched_location`) and fixed (`cc6d14b`) |
| Language selector and hero banner localization | Key misplacement (`nav` vs `ui`) and short-label defects found and fixed across all four JSON files (`dc3e51b`, `d1dd0e5`) |
| Admin console navigation (including the non-existent `/admin/security-login` resolving to notFound) | Portal inventory documented; real passkey login confirmed at `/security-console/login` |

## Restoring Automated E2E

A minimal, high-signal automated E2E layer would script the same journeys the manual passes covered:

1. Home → location select → intent select → product listing visible.
2. Seller login → create-listing wizard (name-first classification) → pending state shown.
3. Admin passkey login → pending product review → approve.
4. AI chat: greeting fast path, out-of-domain rejection, search-with-listings response.
5. Language switch per locale asserting translated hero/banner copy.

Execution should reuse the dormant `node --test` frontend hook or adopt Playwright; either way, runs require the full local stack bootstrapped per run since no hosted E2E environment exists.
