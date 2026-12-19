# Security Control Register
**Pillar:** 12 — Quality, Testing and Documentation Governance  

**Review date:** 2026-12-19  
**Sources:** Security audit, current middleware/routes, services, migrations, and available tests.

| Control | Required | Implemented in source | Verified | Remaining gap |
|---|---|---|---|---|
| Single active session | All protected account requests check one authoritative session and revoke previous session | Session service, middleware, migration 068 | Source/unit-test coverage; no deployed PostgreSQL verification | Test live rollout and concurrent devices. |
| Password and token security | Adaptive hashes, signed/expiring access tokens, revocable refresh sessions, key hygiene | Auth service, JWT/crypto configuration, session tables | Source and available tests; deployment secrets not reviewed | Verify key storage/rotation, TTLs, cookies, recovery. |
| Admin passkey | WebAuthn challenge validation and privileged-session gate | Admin auth service/middleware; migrations 007/072 | Unit/source tests; no browser ceremony | Test enrollment, recovery, supported browsers, database rollout. |
| OTP security | Purpose binding, expiry, attempt limits, single use, no production value disclosure | Dual and legacy OTP code, migration 045, dev-only console | Partial unit tests; delivery/end-to-end coverage unverified | Reconcile legacy paths; test replay and provider delivery. |
| RBAC and least privilege | Server-side permission checks; deny missing/unknown grants | Admin middleware/services and route gates | Unit/source tests; full PostgreSQL role matrix unverified | Test every admin route and handler with real migrated schema. |
| Geographic scope | Scope each regional query/mutation and fail closed elsewhere | Scope service/middleware; migrations 066/070 | Limited unit/source evidence; DB query behavior unverified | Expand scoped handlers only with SQL tests. |
| Separation of duties | Different authorized admins approve high-risk operations; target operation consumes approval | Approval records/migration 073; refund handler consumes matching record | Source/unit tests; database concurrency/remaining actions unverified | Wire each policy to a transactional domain handler. |
| CSRF/CORS/headers | Restrict cross-origin state changes and browser origins | Fiber middleware/config | Source review; deployed proxy behavior unverified | Verify production origin, proxy, cookie, and callback settings. |
| Input/XSS/API | Validate inputs, encode output, authenticate protected routes, bound abuse | DTO/handler validation, React rendering, middleware/rate limiters | Source review and selected tests | Endpoint-wide negative and browser tests not available. |
| File access | Validate upload and enforce ownership/access policy | Upload handlers/validators | Source review only | Verify storage ACL, malware scan, retention, signed access, and production config. |
| Financial integrity | Server pricing, verified evidence, idempotent transitions, audit | Payment service, pending provider adapters, simulator/exception workflows, migrations 074–076 | Unit/source tests; no production provider test | Keep real payments blocked until official provider integration and reconciliation pass. |
| Auditability | Attribute privileged actions and preserve approval/evidence history | Admin logs and append-only DB triggers in migrations 073/076 | Source review; trigger execution and uniform coverage unverified | Test triggers and audit completeness in PostgreSQL. |
| Privacy and retention | Minimize public data and define retention/deletion | Contact privacy code/migration 067; file/OTP controls | Partial source tests; live/browser behavior unverified | Complete data inventory, deletion lifecycle, retention, and public response tests. |
| Incident response | Detect, contain, preserve evidence, recover, review | Procedure documents and selected security logs | No operational exercise/deployed alerts verified | Assign owners, run incident exercises, verify alert pipeline. |
| Dependency/vulnerability review | Track and remediate vulnerable dependencies | Dependency manifests | No automated scanning result was verified for this audit | Add/verify supply-chain scan and update policy. |

`Implemented in source` is not equivalent to `Verified`. No production security control is certified by this register. See [Security Audit and Remediation Status](../../08_SECURITY_AND_COMPLIANCE/SECURITY_AUDIT_AND_REMEDIATION_STATUS.md).
