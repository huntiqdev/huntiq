# Security Testing

**Source:** Pillar 08 security documents; deletion history of test suites; CI composition of `.github/workflows/webpack.yml`

## Relationship to Pillar 08

Pillar 08 (`08_SECURITY_AND_COMPLIANCE/10_COMPLIANCE_AND_ASSURANCE/SECURITY_TESTING.md`) is the authoritative security-testing record for the platform. This document indexes it from the quality pillar's perspective and adds the testing-specific execution notes.

## Verified Security Behaviors (Manual Evidence)

| Control | Verification Method Recorded |
|---------|------------------------------|
| Startup secret enforcement | Observed fatal exits for missing/short JWT secret and invalid base64 OTP key |
| CSRF double-submit behavior | Browser cross-origin request behavior checked during middleware work |
| Rate limiting thresholds | Manual request flooding used to confirm 429 responses per limiter family |
| AI jailbreak/privacy rejection | Prompt-level attempts confirmed zero-Gemini rejection paths |
| Dev OTP endpoint isolation | Route registration conditional confirmed tied to `APP_ENV=development` |

## Missing Automated Coverage

No automated security tests, scanners, or CI gates exist today: no `govulncheck`, no `npm audit`, no SAST/DAST, no dependency alerting, and the deleted suites included no auth-bypass regression tests. The CI workflow compiles the frontend only.

## Restoration Plan (Aligned With Pillar 08)

1. CI: add `govulncheck ./...` and `npm audit --audit-level=high` alongside the existing build step.
2. Contract tests: enumerate protected route families and assert 401/403 matrices (role, permission, tier, platform-owner/admin exclusives) per the route review tables.
3. Negative tests: CSRF-present/absent on mutating endpoints for exempt vs. non-exempt paths; geo-block on/off behavior for exempt webhook paths; dev OTP endpoints returning 404 under production posture.
4. Periodic manual penetration review scoped to the threat model in `08_SECURITY_AND_COMPLIANCE/03_THREAT_MODEL_AND_RISK_REGISTER.md`.
