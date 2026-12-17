# Unverified Features Report

**Source:** quality pillar posture documents; verification columns in the requirements traceability matrix

## Audit Question

Which documented capabilities lack verification evidence beyond static tracing — i.e., are asserted from code but not exercised by any automated or recorded manual check?

## Verification Posture Baseline

With the automated suites deleted (gap G-01), verification classes available today are: compile/type/lint/build gates; static route/schema/config review; recorded browser smoke checks from sprint history; reconciliation counts from taxonomy/migration work. Anything outside those classes is unverified at runtime.

## Register of Unverified-at-Runtime Capabilities

| # | Documented Capability | Why Currently Unverified at Runtime | Verification Debt Owner |
|---|----------------------|------------------------------------|------------------------|
| UV-01 | Permission/role gate matrix returning correct 401/403 across all admin endpoints | Only static route review performed; no auth-bypass tests exist | Restored API/integration tests (Pillar 12 plan) |
| UV-02 | CSRF exempt vs. non-exempt behavior on mutating endpoints | Middleware reviewed; negative request tests absent | Same suite |
| UV-03 | Rate-limit thresholds incl. dev relaxations at boundary values | Spot flooding performed historically for some families; systematic boundary checks absent | Same suite |
| UV-04 | Payment state-machine transitions and webhook signature validation (Telebirr demo) | Flows reviewed; no automated webhook replay tests | Payment integration tests |
| UV-05 | Referral commission accrual/self-referral prevention under concurrency | Rules implemented; no concurrency tests | Concurrency/load plan |
| UV-06 | Tier upgrade end-to-end (request→payment→tier change) across all tier boundaries | Journey-level browser checks covered happy paths for common flows; systematic tier-boundary cases absent | E2E restoration |
| UV-07 | OTP phone-blocking thresholds after repeated failures | Migration exists; threshold behavior untested at runtime | Security tests |
| UV-08 | AI engine fallback matrix (service unavailable/timeout/rate-limited) under real failures | Fallback code paths reviewed; failure injection never scripted | AI tests with failing Gemini key |
| UV-09 | Upload validation (MIME/magic/size) against adversarial files | Validation reviewed; adversarial corpus never run | Security tests |
| UV-10 | Geo-block enable/disable including webhook exemptions | Middleware reviewed; toggle never exercised in a verified environment | Ops verification |
| UV-11 | Performance ceilings (pool saturation, AI latency percentiles) | No load tests exist; only design-derived limits recorded | Load-test plan (Pillar 12/11) |
| UV-12 | Accessibility conformance of key journeys | No tooling/audits recorded | Accessibility testing plan |

## Not Unverified (Clarification)

Capabilities with recorded runtime evidence from sprint smoke passes — home discovery flow, GPS location search response-key fix, locale parity fixes, admin console navigation incl. dead route resolution, AI greeting/out-of-domain spot checks — are verified at the manual-evidence level and cited accordingly in the traceability matrix; they are not listed here.

## Closing Rule

Each UV entry closes when its owning verification plan runs and records results; the closure appends to this report and the changelog.
