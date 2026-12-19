# Security Testing

**Source:** current Go test inventory, security middleware/services, and migration files

**Review date:** 2026-12-19  
**Evidence source:** current Go test inventory, security implementation, and dated validation report.

## Automated Coverage

The current repository includes tests for admin authorization and scope, passkey/session behavior, session authority, payment provider fail-closed behavior, and privacy redaction. See the [unit testing inventory](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/02_TESTING_ARCHITECTURE/UNIT_TESTING.md) for source files and limits. These tests cover selected cases; they do not constitute a full security assessment.

| Control area | Test/source evidence | Verification boundary |
|---|---|---|
| Admin permissions and geographic scope | `backend/internal/middleware/admin_authorization_test.go`, `backend/internal/repository/admin_scope_predicate_test.go`, `backend/internal/models/admin_permissions_test.go` | Covered assertions only; full role matrix and deployed assignments remain unverified. |
| Global session authority | `backend/internal/middleware/session_authority_test.go`, `backend/internal/service/session_service_test.go` | Unit behavior does not prove PostgreSQL concurrency or cross-device production behavior. |
| Passkey/session checks | `backend/internal/middleware/admin_passkey_session_test.go` | Does not replace WebAuthn protocol review or browser/device testing. |
| Payment fail-closed behavior | `backend/internal/payment/provider_pending_test.go` | Does not verify provider sandbox or live payment. |
| Privacy response shaping | `backend/internal/handler/product_privacy_test.go` | Does not prove every route or database access path respects the policy. |
| CSRF, XSS, API abuse, dependencies, DAST, penetration testing | No complete security test evidence established in this audit | Remain unverified or not implemented; see security control register. |

## Required Security Verification

- Run relevant tests and record which database-dependent tests were skipped.
- Test authentication, authorization, CSRF, rate limiting, and session revocation at the HTTP boundary.
- Review file/media authorization and private personal-data responses for caching and leakage.
- Verify payment exception approval, replay handling, and audit effects using an isolated database.
- Run dependency and static security scans in CI; record tool versions and findings.
- Arrange independent penetration testing before production assurance claims.

No test result in this document is a claim that HUNTIQ is fully secure. See the dated final audit for the checks actually executed in this documentation pass.
