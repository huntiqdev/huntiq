# Release Acceptance Criteria

**Source:** gates actually applied during sprints (go build, tsc, browser smoke), config fail-secure startup, migration manifest discipline

## Mandatory Gates (Blocking)

A release candidate must satisfy all of the following, each of which is executable today:

| # | Criterion | Verification |
|---|-----------|--------------|
| 1 | Backend compiles | `go build` of the module succeeds |
| 2 | Frontend typechecks | `npm run typecheck` exits clean |
| 3 | Frontend lints | `npm run lint` exits clean |
| 4 | Frontend builds | `npm run build` (CI webpack workflow mirrors this) succeeds |
| 5 | Migration manifest integrity | Repository migration files are sequential and the target database's `schema_migrations` state is verified against the release head |
| 6 | Production posture safe | `APP_ENV` is not `development`; development OTP/payment simulator routes are not registered; CSRF Secure cookie posture enabled |
| 7 | Secrets hygiene | No `.env`/secrets in the commit; required env vars documented for the tier |
| 8 | Config fail-secure holds | Startup with tier secrets present boots past `config.Load()` validations |

## Functional Smoke Set (Blocking, Manual)

| # | Journey |
|---|---------|
| 9 | Public catalog: home → location/intent discovery → product listing renders |
| 10 | Auth: seller login works; 401 surfaces for protected routes when unauthenticated |
| 11 | Seller flow: create-listing wizard completes and listing lands in pending |
| 12 | Admin flow: console login (passkey portal), pending review action executes |
| 13 | AI: `/api/ai/health` returns 200; chat greeting and out-of-domain paths behave; fallback posture when Gemini key absent |
| 14 | Localization: locale switch updates hero/banner/nav copy in all four languages without layout breakage |

## Advisory Gates (Non-Blocking, Recorded)

- Review of the known-defect register confirms no regression has been reintroduced (admin page guard gaps, dashboard placeholder data, role asymmetries).
- Taxonomy invariants hold: no duplicate slugs, category IDs only via the constants module, DB-driven icons render.
- Rate-limit families behave at threshold in spot checks.

## Release Recording Requirement

Every release must append an entry to `13_DOCUMENT_CHANGELOG.md` and, when parameters/config values changed, to `14_PARAMETER_CHANGE_HISTORY.md`, so documentation state moves in lockstep with code state.
