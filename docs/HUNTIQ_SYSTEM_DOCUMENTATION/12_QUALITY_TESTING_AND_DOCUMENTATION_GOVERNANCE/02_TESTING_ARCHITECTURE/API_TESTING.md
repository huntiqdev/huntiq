# API Testing

**Source:** `backend/cmd/api/routes.go`, `10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/` contracts

## Current API Verification Method

With automated suites removed, API behavior is verified through two evidence streams:

1. **Static contract review** — the full route registration file (~394 routes across ~680 lines) was audited to produce the endpoint register, auth matrix, rate-limit table, and error-envelope contract documented in Pillar 10.
2. **Live smoke checks** — representative endpoints (public catalog, login flows, admin gated endpoints, AI chat/health, upload paths) were exercised manually in the browser during feature work, and known defects were either fixed and committed or recorded in the gap registers.

## Contract Assertions an API Test Suite Should Enforce

| Contract | Assertion Source |
|----------|------------------|
| Every error body is `{"success": false, "error": string}` | `API_ERROR_CONTRACTS.md` |
| Rate-limited families return 429 with their family-specific message at threshold | `API_RATE_LIMITS.md` |
| Role gates: seller/buyer/admin groups reject foreign roles with 403 | `API_AUTHENTICATION.md` |
| Permission gates (analytics/finance/settings/etc.) and platform-owner/admin exclusives reject with 403 | Route review |
| Dev OTP endpoints are absent unless `APP_ENV=development` | routes.go conditional registration |
| AI endpoint returns 200 with `is_out_of_domain`/`fallback_used` semantics rather than 5xx where fallbacks exist | AI flow contract |
| Webhook/geo/CSRF exemptions hold exactly for the enumerated exempt paths | middleware configuration |

## Recommended Execution Model

Drive the assertions against an in-process Fiber app (no listener) with ephemeral test config, a scratch PostgreSQL schema, and the AI engine either stubbed at the supervisor boundary or running with a failing Gemini key to exercise fallback paths deterministically. Keep the suite in `cmd/api` beside the removed `master_e2e_test.go` location so the historical naming is restored with clearer scope.
