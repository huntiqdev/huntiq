# HUNTIQ Administration Architecture Implementation Report

**Source:** repository source, migrations, route registrations, frontend admin pages, and test results.  
**Review date:** 2026-12-18  
**Status:** Implementation in progress; production acceptance not demonstrated  
**Scope:** Repository source, migration files, route registrations, frontend admin pages and tests in the current worktree. No production database or administrator account inventory was accessed.

## 1. Assessment

HUNTIQ retains one Go/Fiber API and one Next.js administration application with six named console experiences and a pre-existing Finance workspace. The implementation strengthens shared administrator authentication, limits first-time passkey setup, narrows several default roles, and makes permission selection part of the transactional administrator creation flow.

This does not complete the requested enterprise workflow platform. Regional access is fail-closed but supported only for a small set of scoped operations. A central task/approval engine, two-person refund approval, and an administrative automation control center are absent. Migration execution, live administrator status, browser ceremonies, and PostgreSQL-backed authorization remain unverified. **Do not treat this worktree as production-ready.**

## 2. Initial architecture observed

At the start of this implementation chain, six Next.js console experiences and a larger `/admin/*` page tree shared a frontend auth context and Go/Fiber APIs. Console-specific login URLs all depended on the same backend identity system. Admin login supported WebAuthn and password/email-OTP flows. The password/OTP path could create a normal privileged admin session, so it did not enforce the intended passkey policy.

Permission assignment was also split across requests: the creation modal created an administrator and then attempted to replace its permissions. Failure of the second request was ignored. Role templates in that modal had drifted from backend role defaults. Geographic authorization rejected regional access to unscoped routes, but many expected regional operations had no scoped handler. Existing finance and refund flows were separate domain operations, not a central approval workflow.

```mermaid
flowchart LR
  subgraph UI[Next.js administration UI]
    EC[Executive Console]
    SC[Security Console]
    PC[Platform Console]
    OC[Operations Console]
    MC[Moderation Console]
    SuC[Support Console]
    AP[/admin pages and existing Finance workspace]
    AC[Shared AuthContext and API client]
    EC --> AC
    SC --> AC
    PC --> AC
    OC --> AC
    MC --> AC
    SuC --> AC
    AP --> AC
  end
  AC --> API[Go Fiber API]
  API --> AH[Admin auth: passkey OR password/email OTP]
  API --> AM[Admin route handlers and middleware]
  AM --> SV[Services]
  SV --> RP[Repositories]
  RP --> DB[(PostgreSQL)]
  W[Background workers and provider adapters] --> DB
```

This diagram describes the initial code path reviewed for this task, not a claim that every route or database operation was verified against a live deployment.

## 3. Current code architecture

Admin authentication now records `legacy`, `bootstrap`, or `passkey` as the DB-authoritative admin-session authentication method. Protected admin routes require a passkey session. If an account has no active passkey, password plus email OTP may establish only a restricted setup session. That session can read its own empty permission summary and register a passkey. Registration revokes active sessions and returns the user to sign in with the new passkey.

The normal admin route group checks the authenticated account, admin role, passkey session, geographic assignment, and route permission. PostgreSQL `user_auth_sessions` remains the shared last-login-wins authority for all accounts. Regional admin requests are allowed only for routes in an explicit allowlist whose handlers perform SQL-level geographic filtering; other regional operations are denied.

```mermaid
flowchart LR
  subgraph UI[One Next.js admin application]
    C[Six retained consoles]
    P[Shared /admin pages]
    F[Finance workspace]
    PM[Passkeys and authenticator management]
    C --> CTX[Shared auth context and typed API client]
    P --> CTX
    F --> CTX
    PM --> CTX
  end
  CTX --> API[Go Fiber API]
  API --> LOGIN{Admin authentication}
  LOGIN -->|Registered credential| PK[WebAuthn passkey login]
  LOGIN -->|No active passkey only| BOOT[Password and email OTP restricted bootstrap]
  BOOT -->|Registration allowlist only| ENROLL[Passkey enrollment]
  ENROLL --> REVOKE[Revoke setup and prior sessions]
  REVOKE --> PK
  PK --> AUTH[RequireAuth: account session authority and admin session]
  AUTH --> PASS[Require passkey session]
  PASS --> SCOPE[Live admin scope and regional route allowlist]
  SCOPE --> PERM[Backend route permission check]
  PERM --> SVC[Handlers, services, repositories]
  SVC --> DB[(PostgreSQL: users, sessions, permissions, scopes, domain records, audit)]
  SVC -. existing domain-specific flows .-> WF[Refund, upgrade, withdrawal workflows]
  WF -. missing unified ownership .-> FUTURE[Central tasks, two-person approval and automation control]
```

The dashed final nodes are missing capabilities, not implemented components.

## 4. Portal responsibility matrix

| Experience | Current implementation evidence | Boundary or missing responsibility |
|---|---|---|
| Executive Console | `/executive-console`; analytics-gated overview and reporting | Governance, department performance, and exceptional approval oversight are not a complete executive governance workflow. |
| Security Console | `/security-console`; security/session, zone, and audit-oriented views | Distributed attack monitoring, evidence case management, and a complete access-review workflow are not established. |
| Platform Console | `/platform-console`; taxonomy, location, and master-data views | It does not establish live database, migration, queue, release, or provider health monitoring. |
| Operations Console | `/operations-console`; operational queues and scoped listing/verification actions | Regional SQL scope is not implemented for every operational data type or mutation. |
| Moderation Console | `/moderation-console`; listing moderation and trust/safety views | Risk-based automation, sampling metrics, and moderation case/task assignment are incomplete. |
| Support Console | `/support-console`; support-oriented seller, appeal, and case views | A full ticketing, communication, and escalation system is not present. Support defaults do not grant refunds or finance permissions. |
| Finance workspace | Existing `/admin/finance`; planning and financial views; separate transaction, payment, referral, and refund routes | The workspace is not a complete ledger, settlement reconciliation, or payout engine. Forecasts are planning data. Refund permissions are coarse; marking a request processed records a reference and state, not provider execution. |

The six consoles remain separate navigation experiences in the same authenticated application. They do not create separate identity systems.

## 5. Admin page inventory

The current source tree contains **34** `frontend/src/app/admin/**/page.tsx` routes. No admin page was removed in this implementation chain. The Finance workspace existed before this work. The passkey enrollment page and passkey management page were added during this chain.

| Route group | Existing pages |
|---|---|
| Overview and governance | `/admin`, `/admin/dashboard`, `/admin/users`, `/admin/approvals`, `/admin/logs`, `/admin/settings` |
| Listings and platform data | `/admin/products`, `/admin/categories`, `/admin/attributes`, `/admin/classification`, `/admin/locations`, `/admin/search`, `/admin/banners`, `/admin/operations` |
| Finance, membership and growth | `/admin/finance`, `/admin/payments`, `/admin/transactions`, `/admin/profit`, `/admin/refunds`, `/admin/upgrades`, `/admin/referrals`, `/admin/premium-users`, `/admin/sellers` |
| Trust and account cases | `/admin/appeals`, `/admin/trust-safety`, `/admin/verification` |
| Administrator authentication | `/admin/passkeys`, `/admin/passkey-enrollment`, `/admin/login`, `/admin/owner-login`, `/admin/platform-login`, `/admin/security-login`, `/admin/staff-login`, `/admin/ceo-login` |

The six retained console pages are `/executive-console`, `/security-console`, `/platform-console`, `/operations-console`, `/moderation-console`, and `/support-console`.

The requested page families for access reviews, task queues, general approvals, customer-support tickets, risk/fraud cases, audit export, release management, automation control, and provider settlement are not separate working modules in the current page inventory. Existing pages with similar labels do not imply those workflows exist.

## 6. Roles and permissions

The backend retains the 30 named enterprise roles in `backend/internal/models/passkey.go`, plus legacy `normal` and `super` compatibility values. No role was merged or newly created in this change. Backend `RoleDomainPermissions` is the role-default source. A Platform Owner can set explicit per-account overrides; explicit database rows, including disabled rows, remain authoritative.

| Role family | Default access pattern | Restricted boundary |
|---|---|---|
| Platform Owner | Dashboard, analytics, logs, and operations baseline | No implicit finance, refund, private-listing, or owner bypass of permission checks; sensitive capabilities require explicit permission rows. |
| Executive governance | Governance and compliance views | No default finance/refund execution. |
| Security and trust | Logs, trust/safety, selected operational and transaction visibility by role | SOC roles do not automatically receive security-policy, finance, or refund controls. |
| Finance | Finance, transaction, profit, referral, and withdrawal visibility by specific role | FinanceSupportAgent has transaction visibility only by default; no refunds, membership upgrades, or finance assumption management. `escrow_reconciler` remains a legacy role name and does not prove an escrow workflow exists. |
| Operations and moderation | Listings, verification, appeals, and content actions by specific role | Operations baseline excludes finance, transaction, and refund permissions. RefundReviewOfficer remains separately granted coarse refund/transaction access. |
| Platform, taxonomy, location | Settings, categories, location and platform configuration by specific role | Platform administration does not imply finance access. |
| Support | Seller/account assistance and appeals by specific role | Support baselines exclude finance and refund access. |

The owner provisioning UI reads the canonical role defaults from a Platform-Owner-only API. Delegated role provisioning omits custom permissions and uses backend defaults. Owner-selected permissions are validated against `AllAdminPermissions`, written with the user row, location assignments, and creation audit event in the existing repository transaction, and are no longer applied in a second best-effort request.

This is role separation with a new high-risk approval record service. The `refunds` permission still combines refund listing and review, while marking a refund processed now requires the separate `finance.refunds.execute` permission and consumes a matching two-person approval. Platform-owner-only provider configuration remains role-gated rather than controlled by a unified permission and approval policy.

## 7. Data ownership and access

| Data | Authoritative owner/key | Current access control and limitation |
|---|---|---|
| Admin identity and roles | `users.id` integer, `role='admin'`, `admin_role` | `RequireAuth` reloads authoritative session/user state. Session/scope/permissions reference the same integer identity; live database consistency is not verified. |
| Account-wide active session | `user_auth_sessions.user_id` | PostgreSQL-backed replacement and request validation; migration 068 is not applied in a HUNTIQ environment here. |
| Admin session and authentication method | `admin_sessions.user_id`, `authentication_method` | Passkey-only protected API policy; migration 072 is not applied here. Historical sessions default to `legacy` and require fresh sign-in. |
| Effective permissions | `admin_permissions(admin_id, permission)` plus role defaults | Backend middleware enforces feature permissions. Owner overrides can explicitly revoke defaults. Not all permission keys have separate read/write distinctions. |
| Geographic assignment | `users.scope_*` and `admin_location_assignments` | Scope is loaded for admin requests; region/city filtering exists for a small set of listing/seller handlers. Middleware denies other regional routes. Broader scoped operations remain unavailable. |
| Refund requests | Existing refund case records | One `refunds` permission covers review and mark-processed endpoints. No central two-person approval; processing reference is not verified provider execution. |
| Audit | `audit_logs` and admin log APIs | Administrator creation and its permissions/scope are now recorded in the repository transaction. Enterprise-wide audit retention, export approvals, and tamper-proof external retention are not demonstrated. |
| Tasks and automation | Existing workers and domain-specific operations | No central administrator task/assignment engine or automation control center was found. |

No administrator account or enrollment status was audited because there was no authorized HUNTIQ database connection available. `ADMIN_CREDENTIALS.md` was not opened and no credential values are reproduced here.

## 8. Database and migration plan

The current worktree contains migrations 066–073. Migration 072 adds the `admin_sessions.authentication_method` column and check constraint; old rows receive `legacy`. Migration 073 adds high-risk approval policies, requests, and append-only decisions. These are additive and must be applied before code depending on them is deployed. No migration was applied to a production or HUNTIQ database.

The required deployment sequence is: repair/validate the repository’s historical migration baseline, take and verify a backup, apply migrations in order in disposable staging, run PostgreSQL integration tests, inventory real admin passkey enrollment without exposing credentials, exercise first-enrollment and recovery paths, then deploy the compatible application. Existing application binaries and DB rollout are not certified. The disposable PostgreSQL attempt documented in the security audit stops at historical migration 042; integration tests requiring `TEST_DATABASE_URL` were skipped in this run.

## 9. Implementation changes in this chain

- Removed the development-only direct admin password/session bypass; admin password plus email OTP is restricted to first-passkey setup.
- Added database-authoritative admin authentication-method tags and a bootstrap route allowlist; successful bootstrap enrollment revokes sessions and forces a fresh passkey sign-in.
- Added middleware tests for passkey sessions, restricted bootstrap access, and legacy/missing method denial.
- Removed implicit owner bypass from permission checks and narrowed owner, platform, operations, support, government/legal, moderator, and FinanceSupportAgent defaults. Added role-isolation tests.
- Made selected owner permission provisioning atomic with account creation and audit. Added strict unknown-permission rejection and canonical role defaults API for the modal.
- Added `/admin/passkeys` and retained `/admin/passkey-enrollment`; passkey enrollment is available without a settings permission.
- Retained all six console experiences and the existing Finance workspace. Removed misleading UI role descriptions that implied escrow, double-entry ledger, or unsupported payout functions.
- Added a shared high-risk approval record API, database policy rows, two distinct approver decisions, requester self-approval prevention, idempotent request creation, role-scoped visibility, and an approval history tab at `/admin/approvals`.
- Made refund mark-processed atomic with consumption of an approved request bound to the exact refund ID; added separate `finance.refunds.execute` authorization.
- Earlier changes in the same worktree added geographic assignment tables and fail-closed route handling, global session authority, private contact-access controls, and database-backed admin dashboard counts; they remain pending live database verification.

No central task assignment engine, approval-policy administration UI, broad domain-operation approval gates, provider refund execution integration, new admin automation control center, or new admin account was added.

## 10. Security and regression risks

1. **Database rollout:** migration 072 and migrations 066–071 are uncommitted/unapplied. A deployment without them can fail at startup or admin session validation.
2. **Admin enrollment:** existing passkey registration and recovery state is unknown. Email OTP delivery and browser WebAuthn were not exercised.
3. **Geographic coverage:** regional roles are safely denied from non-allowlisted routes but cannot perform most of their expected admin duties. Existing allowed handlers need PostgreSQL object-level tests.
4. **Refund control:** mark-processed now consumes an unused two-person approval for the exact refund and requires a separate execution permission. Provider money movement remains external and is not verified by HUNTIQ; refund review still uses the existing coarse `refunds` permission.
5. **Finance separation:** finance workspace projections are not a ledger; payment provider configuration remains a direct Platform Owner operation.
6. **Workflow automation:** central approval history and self-approval prevention now exist. Refund mark-processed consumes its matching approval transactionally; financial adjustments, identity overrides, role changes, restrictions, security policy changes, and destructive actions do not yet have consuming domain handlers. No central task assignment, reassignment, escalation/SLA service, or automation management was found.
7. **Legacy admin sessions:** migration tags existing sessions `legacy`, causing them to be denied by privileged routes until the administrator signs in again through passkey or restricted first enrollment.
8. **Frontend integration:** browser workflows, mobile viewport, accessibility, passkey recovery, and real payment/refund workflows remain untested.

## 11. Verification record

Record the results for the current code state after the implementation report and owner provisioning changes are included:

| Check | Result |
|---|---|
| `gofmt` | Passed on modified Go files. |
| `GOCACHE=/tmp/huntiq-gocache go test ./...` with `TEST_DATABASE_URL` unset | Passed. PostgreSQL-backed integration tests skip without the variable. |
| `go test -race ./...` with `TEST_DATABASE_URL` unset | Passed. PostgreSQL-backed integration tests skip without the variable. |
| `go vet ./...` | Passed. |
| Frontend TypeScript check | Passed (`npm run typecheck`). |
| Frontend ESLint | Passed with 0 errors and 141 warnings. |
| Next.js production build | Passed (`npm run build`), including the two passkey pages. |
| Frontend test script | `npm test` exited successfully but discovered 0 tests. |
| `git diff --check` | Passed. |
| Documentation validator | Passed all checks for 357 Markdown files; it reported 21 warnings for source/document links that intentionally leave the docs root. Mermaid rendering remains unvalidated. |
| PostgreSQL migration/integration tests | Not verified; disposable chain is blocked at historical migration 042 and no HUNTIQ database was accessed. |
| Browser/passkey end-to-end tests | Not run. |
| Production administrator inventory | Not verified; no production database accessed. |

## 12. Production-readiness decision

**Not production-ready.** The current changes improve source-level controls but require database migration validation, PostgreSQL integration, real administrator enrollment inventory, browser and recovery tests, regional query tests, remaining domain-operation approval gates, task/automation systems, and financial provider integration. Refund processing consumes authorization evidence but does not verify or execute a provider payment.

## 13. High-risk approval records added

The current approval path is a shared record service inside the existing admin identity and authorization system:

```mermaid
flowchart LR
  UI[Admin approvals page] --> API[Go admin API]
  API --> G[Passkey, session, scope, and generic permission checks]
  G --> S[Action-specific live permission check]
  S --> P[(Database approval policy)]
  S --> R[(Approval request and decision transaction)]
  R --> E[Auditable authorization evidence]
  E -->|Exact refund ID and unused approval| F[Mark refund processed transaction]
  E -. not yet wired to other operations .-> D[Other domain operations]
```

Migration 073 seeds high-risk policies for refund execution, financial adjustment, privileged role elevation, security policy changes, mass account restrictions, identity overrides, and data destruction. Each requires two distinct approvers. The database snapshots the policy version, target type, risk, required permissions, and approval count on each request. Permission checks are split between the generic approvals route permission and the action-specific requester or approver permission. Requesters can see their own requests; other requests are visible only to users who hold that action's approval permission.

Each request requires an idempotency key, reason, policy-owned target type, target reference, and optional bounded evidence references. Decisions are serialized using a row lock. The requester cannot decide their own request, an administrator cannot vote twice, any rejection ends the request, and decision history is append-only at the database trigger level.

The frontend supports requesting, filtering, and deciding approval records while preserving the existing listing-fee and membership-upgrade tabs. Refund processing checks the action, target type, exact refund ID, approved status, required approval count, and unused status inside the same transaction that updates the refund case and consumes the approval. It records the provider reference but does not call or verify a payment provider. Other approved statuses are not consumed by their domain handlers, and their target references are not yet checked against domain records. The approval policy table has no administrative editing workflow. Policies currently change through database migrations; there is no policy-change audit UI or API. PostgreSQL execution, trigger behavior, concurrent decisions, and the migration remain unverified because `TEST_DATABASE_URL` is unset and the historical migration chain fails in disposable setup at migration 042.
