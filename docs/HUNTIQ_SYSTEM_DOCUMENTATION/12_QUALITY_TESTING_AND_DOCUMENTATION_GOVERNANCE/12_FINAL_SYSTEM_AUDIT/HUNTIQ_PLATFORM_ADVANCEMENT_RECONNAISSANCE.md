# HUNTIQ Platform Advancement Reconnaissance

**Review date:** 2026-12-17  
**Review mode:** Source and documentation audit; no application or database changes made during this review  
**Status:** Implementation readiness assessment; runtime and live database state are not verified

> **Historical snapshot:** This report was written against the 2026-12-17 worktree. Its initial findings, file/test/migration counts, and “not implemented” statements predate subsequent session, contact-privacy, approval, payment-simulator, payment-verification, SMS, and listing-type migration changes. The highest checked-in migration file is now 078. Use the [implementation status register](../10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md), [security audit](../../08_SECURITY_AND_COMPLIANCE/SECURITY_AUDIT_AND_REMEDIATION_STATUS.md), and [final audit](FINAL_COMPLETENESS_REPORT.md) for current state. The later implementation addenda remain historical evidence, not production verification.

> **Source follow-on — 2026-12-19:** The P0 expiry defect identified below now has a source-level follow-on: entitlement, account, seller, membership, payment, and upgrade reads treat an expired unified membership as Normal, and the expiry worker clears the unified and legacy tier values together. The missing CI migration-validation entrypoint has also been added as a wrapper around the existing Go validator. No fresh Go checks, CI run, or PostgreSQL-backed expiry/renewal verification was performed. The historical readiness checklist and other P0 items still require the evidence and policy work stated there.

## 1. Executive technical verdict

HUNTIQ has a usable foundation for an incremental trust, privacy, quota, media, and distribution program: a Go/Fiber API, PostgreSQL migration history, a DB-driven membership-entitlement service, payment and identity workflows, moderation/admin surfaces, searchable location data, and a multilingual Next.js frontend. The proposed advancement can fit this architecture if it is delivered in dependency order.

The platform is **not ready for broad quota, trust-badge, video, paid-promotion, or strict single-session rollout**. Source review found a high-priority membership-expiry defect: fulfillment writes a unified `membership_tier` and a `membership_expires_at`, while the hourly expiry worker clears only the legacy seller/buyer tier fields. Entitlement reads then use the still-elevated unified tier without checking its expiry. The mandatory global single-active-session policy is not implemented: regular logins add independent refresh-token families; regular protected requests accept signed JWTs without binding them to a server-side current session; and administrator logins add independent server-side admin sessions. Several handlers fall back to returning an ordinary JWT if session creation fails. These are source-confirmed paths; concurrent runtime behavior was not tested against a live database.

The current upload path stores raw images on a local filesystem, has no account-wide byte ledger, server-side image processing, asset ownership registry, or physical cleanup lifecycle. The current plan entitlements are per-listing counts, not account-wide storage budgets. Video storage, video processing, paid user campaigns, sponsored ranking, follows, and saved searches were not found as end-to-end user features. The proposed allowances therefore cannot be responsibly costed or approved from repository evidence alone.

The contact privacy work already present in this worktree is an **uncommitted, unapplied implementation increment from earlier work**. It adds a privacy migration, API paths, public-response redaction, and focused helper tests. This reconnaissance did not create or modify those files and did not start the application. Since normal startup calls `AutoMigrateAndSeed`, applying them to any database is **NOT VERIFIED** and was intentionally avoided.

**Readiness summary:** resolve entitlement expiry and implement the mandated global session rule; reconcile broker contact disclosure with privacy rules; establish measured quota semantics and media accounting; validate migrations and security behavior in isolated integration tests; then build the media and trust foundations before growth features.

## 2. Scope, method, and evidence limits

The review traced Go routes, middleware, handlers, services, repositories, models, migrations, frontend pages/components/API clients, deployment configuration, CI, and the existing 12-pillar documentation. Evidence references below identify source files and symbols or database objects. Repository text proves what code is present; it does not prove that a live provider, database, deployment, or operator configuration behaves the same way.

The worktree already contained unrelated-to-this-turn modified and untracked files. This report treats the current worktree as the review snapshot where useful, distinguishes those local changes from verified deployed behavior, and does not attribute those changes to this reconnaissance. `ADMIN_CREDENTIALS.md` was not opened. No secrets or user records were read.

No database connection was made. This is material because `backend/cmd/api/main.go` calls `database.AutoMigrateAndSeed` during normal startup, and `backend/internal/database/seed.go` delegates to `RunMigrations`. Running the API could change schema/data. Live schema, applied migration ledger, user/media usage, provider credentials, server capacity, production traffic, and operating costs are therefore **NOT VERIFIED**.

### Evidence confidence labels

| Label | Meaning |
|---|---|
| Source-confirmed | Directly visible in current source or migration text |
| Worktree-only | Present in uncommitted local files; not established as deployed or applied |
| Runtime-not-verified | Requires an isolated or live runtime check |
| Proposed | Recommendation or design only; not implemented |

### Non-destructive checks run for this report

| Check | Result | Limit |
|---|---|---|
| `GOCACHE=/tmp/huntiq-go-cache go test ./...` from `backend/` | PASS | Only `internal/handler` contains Go tests in this snapshot; all other packages report no test files. |
| `GOCACHE=/tmp/huntiq-go-cache go vet ./...` from `backend/` | PASS | Static vet only; no database/provider/runtime exercise. |
| `npm run typecheck` from `frontend/` | PASS | TypeScript compile check only. |
| `npm test` from `frontend/` | Exit 0; 0 tests and 0 suites | Configured test glob finds no frontend test cases, so this is not test coverage. |
| `npm run lint` from `frontend/` | Exit 0; 0 errors and 134 warnings | Warnings include React effect/state patterns, image optimization, and a declaration-order warning in `ThemeContext.tsx`; lint does not establish runtime correctness. |
| Existing documentation validator | PASS: 354 Markdown files across 12 pillars | Structure/content/citation/link/Mermaid syntax/status checks passed; Mermaid rendering was `NOT_VALIDATED` because no renderer is installed. |
| `git diff --check` | PASS | Checks tracked diffs; the documentation validator also parsed this new report. |
| CI migration validator script presence | MISSING | Workflow references `backend/scripts/validate_migrations.sh`; no file exists at that path in this snapshot. No database migration command was run. |

No API server, migration apply, live database query, provider callback, browser session, frontend production build, or load test was run. The first Go test/vet invocation was made from the repository root and correctly rejected because the module is under `backend/`; rerunning from `backend/` passed as shown above.

## 3. Repository and deployment inventory

| Area | Repository evidence | Assessment |
|---|---|---|
| Backend | 210 Go files; `backend/cmd/api/main.go`, `backend/cmd/api/routes.go`, `backend/internal/{handler,service,repository,worker}` | Go/Fiber layered API; route file contains 401 route-registration expressions. Dynamic registration and aliases make that a source count, not a unique public API count. |
| Frontend | 209 `.ts`/`.tsx` files under `frontend/src`; Next.js, React, TypeScript, Tailwind | App Router pages, shared components, contexts, API wrappers, and EN/AM/OR/TI JSON locales. Localization completeness and device performance are not runtime-verified. |
| Database source | 66 SQL files under `backend/internal/database/migrations/`, numbered 001–066 | Migration history includes core schema, taxonomy, payments, identity, entitlements, and a worktree-only contact migration. Source scan found 114 `CREATE TABLE`, 29 `CREATE VIEW`, 24 `CREATE TRIGGER`, 63 `CREATE FUNCTION`, and 16 `CREATE TYPE` statement occurrences. These are migration statement occurrences, not counts of distinct or live objects; migrations include `IF NOT EXISTS`, replacements, and compatibility statements. |
| Runtime versions | `backend/go.mod`, `frontend/package.json` | Go module requests Go 1.26.0; frontend declares Next `^16.4.6`, React `^19.3.1`, TypeScript `^5.7.2`. Installed/deployed versions are not verified. |
| Compose | `docker-compose.yml` | PostgreSQL `postgres:16-alpine`, Redis `7.2-alpine` with 512 MB configured maxmemory, Go API, Next frontend, local named volumes including `uploads_data`. This does not pin PostgreSQL patch 16.4 or demonstrate production capacity. |
| Storage | `backend/internal/handler/upload_handler.go`, Compose `uploads_data` | Local filesystem, publicly served under `/uploads`; no object-storage/CDN adapter was found in the traced upload path. Backup/restore behavior is not verified. |
| CI | `.github/workflows/webpack.yml` | Workflow requests frontend install/lint/typecheck/build and backend migration validation/tests/build. It invokes `./backend/scripts/validate_migrations.sh`, but `backend/scripts/` is absent in the repository snapshot. Unless generated elsewhere by CI (no evidence found), the workflow stops at that step. |
| Tests | `backend/internal/handler/product_privacy_test.go` (worktree-only); frontend `package.json` | Current visible Go test is a focused response-redaction helper test. No frontend test files were found by the configured `tests/**/*.test.mjs` path; prior local execution reported zero test suites. Database/API integration, browser journeys, race, load, and adversarial media tests are not evidenced. |
| Documentation | 353 Markdown files under `docs/HUNTIQ_SYSTEM_DOCUMENTATION/` | Existing 12-pillar system with indexes, registers, validation scripts, and audit reports. Some source/status statements require reconciliation as listed below. |

### Current architecture overview

```mermaid
flowchart LR
  Browser[Next.js browser and server rendering] -->|same-origin API and internal API URL| Fiber[Go Fiber API]
  Fiber --> Middleware[Auth, permission, CSRF and rate-limit middleware]
  Middleware --> Handlers[Handlers]
  Handlers --> Services[Domain services]
  Services --> Repositories[PostgreSQL repositories]
  Repositories --> PG[(PostgreSQL)]
  Services -. optional cache .-> Redis[(Redis)]
  Fiber -->|public static path| Uploads[(Local uploads volume)]
  Fiber --> Workers[In-process ticker workers]
  Workers --> PG
  Services --> Payment[Payment provider adapters]
  Services --> NIDP[National ID provider adapter]
  Services --> SMS[SMS integration]
```

Source anchors: `docker-compose.yml`; `backend/cmd/api/main.go`; `backend/cmd/api/routes.go`; `backend/internal/middleware/`; `backend/internal/service/`; `backend/internal/repository/`; `frontend/src/lib/api/core.ts`. Provider reachability, production topology, and the number of running API instances are **NOT VERIFIED**.

## 4. Existing capability matrix

“Implemented” below describes source presence. It does not imply complete end-to-end testing. Worktree-only contact capabilities are explicitly marked.

| # | Capability | Existing implementation and evidence | Defect or gap | Recommendation / readiness |
|---:|---|---|---|---|
| 1 | Membership entitlements | DB plans and `membership_entitlements` in migration 053; `EntitlementService` loads limits/features. | Snapshot uses `membership_tier`, not expiry-aware effective entitlement; legacy fields coexist. | **Defective / P0:** make one expiry-aware authority and test all gates. |
| 2 | Upgrade and downgrade | `MembershipService.InitiateUpgrade`, payment fulfillment repositories; progressive NORMAL→GOLD→PREMIUM→ULTRA transitions. | Separate payment/membership initiation paths; expiry path is incorrect; no user-facing downgrade lifecycle evidenced. | **Partially implemented:** define canonical transition/fulfillment service, reconcile old data, test replay/concurrency/expiry. |
| 3 | Identity verification | `NIDPService`, identity handlers/repositories, consent, session and audit models. | Runtime provider and full phone-reconciliation outcomes not tested here. | **Ready with changes:** preserve fail-closed provider behavior; add contract-backed integration tests and retention controls. |
| 4 | Fayda/National-ID integration | `OfficialEthiopianNIDPAdapter` and Fayda provider types in `nidp_service.go` and `fayda_service.go`. | Code/config do not prove provider authorization, production endpoint contract, credentials, or approval. | **Blocked by dependency:** obtain provider contract and test environment before production claims. |
| 5 | Phone verification | OTP services, SMS adapter, verified timestamps and National-ID phone reconciliation. | SMS delivery, retry behavior, and match edge cases are not runtime-verified. | **Implemented, insufficiently tested:** test throttling, replay, changes, and provider failures. |
| 6 | Verification badges | Identity status and membership badge fields are distinct in models; `membership_plans.badge_label` includes “Gold Verified” and “Premium VIP”. | Display label can conflate a paid tier with identity/business trust. | **Ready with changes:** show separate factual claims and evidence-backed status. |
| 7 | Profile management | `MasterAccountPanels`, seller profile, account/user handlers. | Public profile/contact fields and privacy semantics vary by path. | **Partially implemented:** formalize public/private profile schema and API contract. |
| 8 | External social links | `users.custom_url`/`social_links`; product create/update sanitation; `ProductForm.tsx`. | Listing-level feature gating; no per-tier link count or verification state. | **Ready with changes:** account-level verified link records and count entitlement if required. |
| 9 | Public contact email | Email exists in account/order models and authenticated seller profile query. | No distinct verified public-contact email feature found; public product query does not select seller email. | **Missing:** add consent, verification, exposure, and revocation semantics before showing it. |
| 10 | Phone privacy | Public product responses redact phone; worktree adds preferences. | Preference/migration code is worktree-only and unapplied. Separate order flow still returns buyer phone to seller. | **Worktree-only / runtime not verified:** test all response and lead paths and confirm disclosure policy. |
| 11 | Contact requests | Worktree migration/API adds private/approval/public setting, decisions, expiry, rate limits, and audited phone retrieval. | Not deployed or integration-tested; no cancellation/block/report/notification lifecycle. | **Worktree-only, partial:** migration and authorization integration tests before release. |
| 12 | HUNTIQ messaging | Order request messages and notifications exist. | No end-to-end private conversation/inbox service or real-time messaging routes found. | **Missing:** scope separately; do not treat notifications as messaging. |
| 13 | Geographic visibility | Product filters include region/zone/subcity/woreda/kebele and hierarchy IDs; public listing API. | No audience-based geographic privacy policy; exact filter parameters remain usable while payload fields are redacted. | **Partially implemented:** define locality exposure and query policy, test inference/bypass. |
| 14 | Image-count quota | DB entitlement `max_images` per listing: normal 2, Gold 7, Premium 20, Ultra 35; service checks listing submissions. | Frontend tier defaults/settings duplicate policy; upload endpoint itself permits authenticated file storage before listing use. | **Ready with changes:** canonical server enforcement; define account and listing scopes separately. |
| 15 | Image-storage quota | None found. | No bytes ledger, reservation, reconciliation, or account-wide storage count. | **Missing / architectural work:** asset ownership and byte accounting required. |
| 16 | Image replacement | Product update replaces image references in repository. | Existing files are not deleted when references are replaced. | **Partial:** transactional reference replacement plus deferred physical cleanup. |
| 17 | Image deletion | Product/listing image rows can be updated/deleted with listing operations. | Physical object deletion and orphan reconciliation not found. | **Partial:** idempotent deletion state and cleanup worker. |
| 18 | Image compression | Browser `ImageCropperModal.tsx` optionally crops to WebP. | Client processing is optional and bypassable; original uploads remain raw. | **Partial:** authoritative server validation/re-encode/metadata policy. |
| 19 | Video storage | No listing-video lifecycle found; banner media may accept a media type/URL. | No user asset ownership, quota, object store, or playback controls evidenced. | **Missing / architectural work:** do not enable paid video allowances yet. |
| 20 | Video processing | No transcode/scan/thumbnail pipeline found. | No queue, worker, codec/profile policy, or processing state. | **Missing:** requires async media pipeline and operational budget. |
| 21 | Quota refresh | Membership expiration worker resets legacy buyer/seller tier fields hourly. | Unified membership tier/expiry not reset; no storage quota usage/refresh ledger. | **Defective / P0:** fix before pricing tier-bound capabilities. |
| 22 | Additional capacity purchases | Payment/membership products exist. | No separately purchased storage package or capacity ledger found. | **Missing:** wait until asset accounting and refunds/expiry semantics exist. |
| 23 | Payment verification | Payment orders, callbacks, adapters, idempotent fulfillment paths. | Provider configuration and callback signature/runtime behavior are not verified. | **Ready with changes:** isolate callback tests; single fulfillment authority and reconciliation. |
| 24 | Promotion campaigns | Admin-managed `hero_banners` and public platform-promotion settings. | These are banner/announcement controls, not advertiser campaign lifecycle. | **Missing for user campaigns:** reuse moderation/payment/admin primitives; add campaign domain. |
| 25 | Sponsored placement | No paid sponsored ranking or campaign status/label path found. | No budget, pacing, impression billing, labelling, or fairness controls. | **Missing:** blocked until campaign accounting and transparency design. |
| 26 | Organic recommendations | Search, filters, taxonomy, popularity/trending sorts and search analytics exist. | No validated personalized recommendation model or fairness/quality evaluation found. | **Partial:** reuse search signals after instrumentation and quality tests. |
| 27 | Promotion analytics | Product view/contact counters and search analytics exist. | No campaign-scoped impression, click, attribution, deduplication, or spend data. | **Partial for organic analytics; missing for campaigns.** |
| 28 | Following/subscriptions | No user-to-user follow relationship or route found. | No fanout or preference model. | **Missing:** P2 after privacy and notification preference foundations. |
| 29 | Saved searches | No saved-search entity/API found. | No expiry, notification preference, or query-version policy. | **Missing:** P2 after notification controls. |
| 30 | Notifications | Notification table/service and seller/buyer/admin inbox paths. | No unified interest fanout or user preference policy found; delivery provider state is runtime-unverified. | **Implemented, partial:** add preference, dedupe, delivery observability. |
| 31 | Moderation | Abuse reports, account appeals, product moderation, seller verification documents, admin permission gates. | Completeness and moderator audit coverage are not runtime-tested. | **Ready with changes:** reuse; add campaign/media moderation states. |
| 32 | Reporting and blocking | Abuse report and appeals structures; OTP blocked-phone logic. | No user-to-user contact block relation found; OTP phone blocking is not social blocking. | **Partial:** add scoped block/report controls before contact discovery/follow features. |
| 33 | Audit logging | Admin/audit logs, identity audit and worktree contact-request access audit. | No single asset/campaign event ledger; contact audit is worktree-only. | **Partial:** preserve domain audit events and actor/resource attribution. |
| 34 | Multilingual support | EN/AM/OR/TI JSON files and locale context. | Translation parity, fallback quality, and all new workflows are not validated. | **Implemented, insufficiently tested:** locale key parity and native review gates. |
| 35 | Mobile performance | Responsive Tailwind components and upload/crop UI. | No device/browser benchmark, image payload study, or slow-network test. | **Not verified:** measure before large media or feeds. |
| 36 | Rate limits and abuse prevention | Auth/OTP/search/AI/upload/contact middleware limiters; upload configured at 20/hour/user in route setup. | Some limiters are in-process; Redis is optional. Multi-instance global ceilings are not established. | **Partial:** shared/distributed controls and boundary tests before campaigns/media. |

## 5. Backend findings

### 5.1 Entry point, routes, middleware, and jobs

`backend/cmd/api/main.go` creates the PostgreSQL pool, invokes startup migration/seed logic, wires repositories/services/handlers, and starts in-process workers: expiry, unverified-user cleanup, OTP cleanup, and commission confirmation. `backend/cmd/api/routes.go` registers public, authenticated, seller, payment, identity, notification, and permission-gated admin paths. There is no evidence of a durable general-purpose queue or worker deployment separate from API processes.

`Middleware.RequireAuth` in `backend/internal/middleware/middleware.go` accepts bearer or session cookies. Marketplace JWT requests check account-active status through the configured callback; administrative JWT requests additionally validate an active server-side admin session and use the live DB role. This is a meaningful admin control. Ordinary marketplace JWTs are not checked against a server-side login-session record on every request; access revocation may therefore wait for token expiry (15 minutes per `SessionService` generation) unless the account is disabled. Whether that is intended is **NOT VERIFIED**.

**Single-session policy gap:** `SessionService.CreateSession` creates a fresh UUID family and `SessionRepo.CreateRefreshToken` inserts it. The path does not revoke prior active families. No active-family uniqueness invariant was found in the traced repository creation flow. The now-explicit HUNTIQ global single-active-session requirement is not enforced. This is a source-confirmed policy mismatch, not proof of an account takeover. Reconcile existing session rows before cutover.

### 5.2 Membership and entitlement findings

Migration `053_master_account_membership_national_id_and_ultra.sql` defines plans and entitlements, and the service/repository pair provides tier-level limits, rates, and boolean features. `membership_plans` seed labels include “Gold Verified” and “Premium VIP”; Gold/Premium/Ultra require National ID and payment. Current seeded `max_images` values are per listing: 2/7/20/35; active listing values are 5/30/150/1000.

**High — membership expiration correctness:** `MembershipRepo` and `PaymentRepo` fulfillment update `membership_tier`, `membership_expires_at`, legacy seller `tier`/`tier_expires_at`, and buyer equivalents together. `worker/expiry_job.go` updates only `buyer_tier`/`buyer_tier_expires_at` and `tier`/`tier_expires_at`. `EntitlementRepo.GetUserSnapshot` reads `membership_tier`; `EntitlementService.GetUserEntitlements` selects limits/features using that tier and does not test the membership expiration timestamp. `models.User.EffectiveTier` returns the highest tier among central and legacy fields. On the source path, clearing legacy tiers leaves the unified tier available to continue granting paid entitlements. Exact live effect and affected account count are **NOT VERIFIED**.

Two upgrade paths are visible: `/membership/upgrades` enters `MembershipService`; payment routes enter `PaymentService`; repositories separately fulfill payment/membership operations. Both source paths use transactions/locking in the portions reviewed, but a canonical fulfillment contract and end-to-end idempotency across all routes must be demonstrated. Do not add another tier source or UI-side policy table.

Image limits are additionally represented in frontend settings/components (`ImageUploader.tsx`, `ProductForm.tsx`, payment settings) and handler/service tier checks. The backend remains the security boundary, but duplicated client logic can become stale. External URL image import in `UploadHandler.ImportImageFromURL` permits Gold and Premium in the checked branch but does not include Ultra, despite Ultra existing in membership source. This should be reconciled against intended entitlement policy.

### 5.3 Authentication and authorization

Use of `RequireAuth`, `OptionalAuth`, admin session validation, and per-admin permission middleware is present, but the required global session authority is absent. The complete trace and bypass paths are in **Section 19, Global Single Active Session Requirement**. In brief: regular marketplace protected requests rely on JWT signature/expiry plus an account-active check and do not consult `user_refresh_tokens`; `OptionalAuth` places marketplace JWT claims into request locals without an account or session-state check; and admin sessions are individually validated but not replaced on login. API scope should still be checked for object ownership on each mutation; this reconnaissance did not execute an exhaustive IDOR matrix. Implemented middleware is not equivalent to a passing authorization test suite.

### 5.4 Listing and external-link handling

Products use `products` and `product_images`, with attributes and optional `custom_url`/`social_links`. Product service validates external URL schemes/host shape and gates custom links on sale/rental products by tier; announcements are treated differently. This prevents several unsafe schemes but does not prove destination identity or social-account ownership. External links should be considered unverified until HUNTIQ owns an independent verification challenge and shows the actual verified state.

## 6. Frontend findings

Next uses same-origin `/api` routing for the browser client (`frontend/src/lib/api/core.ts`) and backend/internal URL for server-side requests. Auth and locale contexts centralize some state, but tier values and image caps also appear in individual components and settings adapters. The frontend cropper uses a browser canvas and optional WebP output; clients can skip it and submit directly to API upload endpoints, so it is a UX/performance feature, not enforcement.

`ImageUploader`, `ProductForm`, profile pages, `MasterAccountPanels`, seller/buyer dashboards, and admin views cover the relevant current workflows. The seller order inbox renders buyer phone regardless of whether the call action is currently enabled; see contact policy finding below. No frontend automated test suite was found at the configured npm test path. Responsive classes are present, but mobile performance, accessibility, loading/error resilience on slow connections, and translation completeness remain **NOT VERIFIED**.

The frontend exposes membership identity state and membership badge preference, while plan badge text may call a paid plan “Verified.” Separate visual claims for identity, phone, business/professional credentials, and paid membership are required to avoid misleading users.

## 7. Database and migration findings

### 7.1 Source schema and reusable structures

Relevant migration-defined structures include `users`, `user_capabilities`, `user_refresh_tokens`, `membership_plans`, `membership_entitlements`, `products`, `product_images`, `payment_orders`, `identity_verification_sessions`, `identity_audit_logs`, `phone_reconciliation_sessions`, `seller_verification_documents`, `hero_banners`, `search_analytics`, `notifications`, `abuse_reports`, and `account_appeals`. These provide a meaningful base for entitlements, identity evidence, moderation, and organic analytics.

The live schema has **not** been introspected. Raw migration statement totals must not be presented as live distinct-object counts. Existing documentation contains a 61-table/22-view/20-trigger summary; those totals need a source-to-live reconciliation because later migrations and compatibility declarations make a raw text count non-equivalent to a catalog count.

### 7.2 Migration safety and rollout

`RunMigrations` validates SQL filenames and applies unapplied files in sorted filename order, with migration records keyed by filename. `AutoMigrateAndSeed` is called during normal API startup. This creates operational coupling between application rollout and schema rollout; a canary process or rollback may encounter a partially rolled-forward schema unless migrations remain backward-compatible and rollout order is controlled.

The worktree migration `067_contact_privacy_requests.sql` declares `user_contact_preferences` and `contact_requests` with foreign keys, check constraints, pending-request uniqueness, and expiry/owner/requester indexes. It is not evidence that the live database has these objects. Do not claim it is applied until the live migration ledger is checked using a read-only approved environment.

No separate quota/asset ledger, storage reservation, purchased-capacity ledger, campaign, campaign budget, campaign impression, follow, saved-search, or user-block relation was found in the migration source reviewed. Prefer adding only those structures required by approved policy, with explicit ownership, idempotency, and backward-compatible rollout.

### 7.3 Current worktree ER diagram (source-defined)

The diagram includes source-defined relationships and labels worktree-only contact tables. `membership_tier` is a checked text value on `users`; it is not shown as a foreign key to `membership_plans`.

```mermaid
erDiagram
  USERS ||--o{ PRODUCTS : owns
  PRODUCTS ||--o{ PRODUCT_IMAGES : has
  USERS ||--o{ USER_REFRESH_TOKENS : authenticates
  MEMBERSHIP_PLANS ||--o{ MEMBERSHIP_ENTITLEMENTS : defines
  USERS ||--o{ IDENTITY_VERIFICATION_SESSIONS : verifies
  USERS ||--o{ IDENTITY_AUDIT_LOGS : subject
  USERS ||--o{ PAYMENT_ORDERS : pays
  USERS ||--o| USER_CONTACT_PREFERENCES : configures_worktree_only
  USERS ||--o{ CONTACT_REQUESTS : owner_or_requester_worktree_only
  PRODUCTS o|--o{ CONTACT_REQUESTS : context_worktree_only
  USERS ||--o{ NOTIFICATIONS : receives
```

The diagram documents intended FK relationships in migration source, not a live PostgreSQL catalog snapshot. Check `001_schema.sql`, migrations `017`, `021`, `026`, `034`, `053`, and worktree `066` before any schema change.

## 8. Media, quota, and proposed allowance assessment

### 8.1 Observed lifecycle

`POST /api/upload/image` requires authentication and an upload limiter. `UploadHandler.UploadImage` checks size and JPEG/PNG/WebP magic prefixes, generates a random filename, and writes bytes to local disk. `main.go` constructs it with a hard-coded 20 MB maximum even though config exposes `MAX_UPLOAD_MB`. No full decoder, dimension/pixel limit, server re-encode, metadata stripping, ownership record, or quota reservation is present in the path reviewed. Public static serving is configured for `/uploads`.

URL import has a separate 10 MB limit and SSRF checks for private/reserved IPs, redirect destinations, and connection IPs. It stores the returned image in the same filesystem path. This is a useful control; it does not solve per-account storage limits or external content ownership.

Image references are stored in `product_images`; product update replaces relational image references, but the old physical files are not deleted. Uploads can complete without a successful product save, leaving unreferenced files. The browser cropper is optional. No video object pipeline or cleanup reconciler was found.

### 8.2 Proposed plan values

| Tier | Proposed active images | Proposed image bytes | Source comparison | Assessment |
|---|---:|---:|---|---|
| Normal | 4 | 20 MB | Current source allows 2 images per listing, 5 active listings; 20 MB max per file | Ambiguous whether proposed count is per account or per listing; 20 MB can be consumed by one accepted upload. |
| Gold | 10 | 80 MB | 7 images per listing; 30 active listings | Proposed count may be per account and materially differ from existing per-listing entitlement. No actual use data. |
| Premium | 20 | 200 MB | 20 images per listing; 150 active listings | Same scope conflict; no compression or byte accounting. |
| Ultra | 120 | 500 MB | 35 images per listing; 1,000 active listings | At 500 MB/120 images, mean allowance is about 4.17 MB per image before any extra variants. Current request cap is 20 MB/file. |

No image-size distribution, account-level stored-byte totals, listing-image count distribution, storage capacity/price, bandwidth, or request concurrency data were available. The policy values are therefore **NOT VERIFIED as technically or economically sustainable**. Do not adjust them by guessing. First agree on per-listing versus per-account semantics, measure current usage, define whether thumbnails count, and load-test enforcement.

Video amounts (200 MB/1 GB/5 GB) are not implementable as a policy without an asset ledger, object storage, processing/transcoding profiles, duration/resolution limits, playback delivery, retention/deletion, and provider cost inputs. No additional capacity purchase should be sold until quota reservations, payment fulfillment, expiration/refund, and reconciliation are designed.

### 8.3 Safe lifecycle design (proposed)

```mermaid
flowchart LR
  Submit[Authenticated upload] --> Reserve[Reserve account bytes and slots]
  Reserve --> Validate[Decode, inspect, malware and dimension checks]
  Validate --> Process[Re-encode image or transcode video asynchronously]
  Process --> Object[Private object storage]
  Object --> Publish[Attach processed asset to listing]
  Publish --> Deliver[CDN or signed/public policy delivery]
  Replace[Replace or delete reference] --> Tombstone[Mark asset pending deletion]
  Tombstone --> Cleanup[Idempotent physical cleanup]
  Cleanup --> Release[Release reserved and used bytes]
  Validate --> Reject[Reject and release reservation]
  Process --> Reject
```

**Proposed controls:** reserve quota atomically before accepting bytes; bind each asset to account and optional listing; keep immutable originals only if policy requires them; process to bounded renditions; expose only processed assets; model replacement and deletion as state transitions; release quota only after confirmed cleanup or a reconciliation rule; periodically compare ledger with objects. Use object/version IDs and idempotency keys so retries do not double-charge or double-release. Keep temporary uploads private until attached and moderation/processing is complete.

## 9. Identity and trust model

### 9.1 Existing foundation

`IdentityHandler.VerifyIdentity` requires explicit consent and a National ID input; `NIDPService` validates the request, encrypts FIN material via configured OTP cryptography, stores a hash/mask, creates provider sessions, and processes signed callback data. The migration defines session expiry, nonce/provider transaction uniqueness, audit records, and phone reconciliation sessions. Mock Fayda verification fails closed in its provider implementation. These are source-positive controls; external provider authorization and runtime interoperability are not established by the repository.

The adapter currently assembles its own initiate request and expects provider fields including transaction ID, redirect URL, status, and message. Do not infer that endpoint, auth header, legal basis, allowed attributes, or phone reconciliation scope are approved by the provider. Verify those against an authorized contract and test sandbox before production use. Identity session encryption keys, raw callback retention/deletion, and access to stored identity records need operational review; cleanup/retention behavior is **NOT VERIFIED**.

### 9.2 Separate trust claims

Current account identity status is distinct in data from phone verification and seller document review. Membership is also stored separately, but seeded display labels such as “Gold Verified” can imply that payment itself is evidence of identity. Replace ambiguous display semantics with independent, evidence-bearing claims:

1. **Membership:** paid tier and entitlement period.
2. **Identity:** provider-verified person claim, timestamp, provider reference, consent and revocation status.
3. **Phone:** verified number and verification timestamp, with visibility preference separate.
4. **Business/professional/organization:** reviewed credential, issuer, scope, expiry and reviewer evidence.
5. **Reputation:** transaction and moderation signals with explicit methodology; never an identity substitute.

### Verification lifecycle (source and proposed boundary)

```mermaid
flowchart LR
  User[User gives explicit consent] --> Start[Authenticated verification request]
  Start --> Session[Create expiring identity session and nonce]
  Session --> Provider[Authorized provider challenge]
  Provider --> Callback[Signed provider callback]
  Callback --> Verify[Validate signature, nonce, transaction and expiry]
  Verify --> Reconcile{Phone or identity conflict?}
  Reconcile -->|No| Claim[Record identity claim and audit event]
  Reconcile -->|Yes| Review[Reconciliation or manual review]
  Claim --> Entitlement[Independent membership decision]
  Review --> Claim
  Callback -->|Invalid or unavailable| Fail[Fail closed; preserve pending/rejected state]
```

This is an architecture recommendation. Provider, manual review and retention details require legal/privacy review and provider approval.

## 10. Contact privacy and geographic visibility

### 10.1 Contact paths and policy mismatch

The current product repository selects seller phone into product results; `ProductHandler.List` redacts phone, exact coordinates, hierarchy ID, kebele and specific area for public results. Public detail returns seller phone only for an explicit `public` preference in the worktree path; otherwise an approval flow returns it through the audited private endpoint. Those preference/API changes and migration `067_contact_privacy_requests.sql` are **worktree-only** and not known to be deployed.

An independent broker/order path behaves differently. `sqlListOrdersBySeller` selects buyer name, phone and email unconditionally, `/api/seller/orders` returns those records, and the seller order screen renders buyer phone before acceptance (the call action is separately gated by UI state). If the intended rule is to keep buyer contact mediated until seller acceptance, backend response data currently disagrees. If submitting the order form is explicit consent to share, document that consent and retention. This is a policy decision requiring an end-to-end test; hiding the phone only in the UI would not enforce it.

The account email is returned from an authenticated seller-profile query; no separate public-contact email consent/verification field was found. Current worktree contact requests cover phone only and do not provide in-app messaging, blocking, email sharing, or contact notifications.

### 10.2 API privacy boundaries

The worktree redaction helper strips precise location values and phone when not allowed. However, public product queries accept `kebele` and `location_hierarchy_id` filters. Even where the response omits those fields, success/count differences can reveal whether a listing exists at a guessed exact location. Treat this as a possible inference channel if locality must remain secret. Response body, detail cache headers, and phone retrieval are partly covered in the worktree code; HTML metadata, intermediary caches, logs, analytics payloads, database exports, screenshots, historical API versions, and all notification paths were not exhaustively verified.

### Contact lifecycle (worktree-only current flow)

```mermaid
flowchart LR
  Owner[Owner chooses private, approval or public] --> Policy[Persist owner contact preference]
  Visitor[Authenticated requester] --> Request[Submit phone access request]
  Request --> Gate[Check owner policy, verified status and rate limits]
  Gate --> Pending[Create expiring request and audit event]
  Pending --> OwnerInbox[Owner reviews request]
  OwnerInbox -->|Approve| Grant[Create time-limited approved access]
  OwnerInbox -->|Reject| Deny[Reject and audit]
  Grant --> Retrieve[Requester retrieves phone through authorized endpoint]
  Policy -->|Changed| Revoke[Revoke outstanding approvals]
  Grant -->|Expired| Expire[Expire access]
  Public[Public opt-in] --> Detail[Public listing detail returns phone]
```

This flow reflects local source only. Database application and multi-instance rate-limit behavior are **NOT VERIFIED**.

### Geographic policy

Location hierarchy and filters are present; there is no explicit audience policy for country/region/city/locality/exact coordinates in the source reviewed. Define visibility at the service/API boundary, including query responses, counts, map/metadata endpoints, seller previews, and staff access. Keep normalized broad area separate from precise coordinates and kebele. Add inference tests that vary filters and response counts, not just field-redaction tests.

## 11. Promotions and social distribution readiness

Current promotion-related capabilities are admin-managed `hero_banners`, public platform-promotion settings, product `view_count`/`contact_count`, sort/search signals, and `search_analytics`. These can support banner administration and organic discovery. They do not provide a paid campaign lifecycle, advertiser self-service, sponsored listing label/rank, campaign moderation, budget reservation, provider-verified campaign payment, delivery pacing, geographic/category targeting, impression deduplication, or campaign-scoped reporting.

No user follow relation or saved-search API/table was found. Notifications exist but are not a substitute for user interest subscriptions. Keep organic ordering and paid inventory separate, label sponsored placements at render and API layers, and never allow paid placement to bypass moderation, identity/access rules, geographic policy, or content safety.

### Promotion lifecycle (proposed)

```mermaid
flowchart LR
  Advertiser[Eligible advertiser] --> Draft[Create campaign draft]
  Draft --> Review[Moderation and policy review]
  Review -->|Approved| Payment[Verified campaign payment]
  Payment --> Reserve[Reserve budget in ledger]
  Reserve --> Deliver[Eligible sponsored auction or placement]
  Deliver --> Label[Return sponsored label and disclosure]
  Deliver --> Event[Deduplicated impression and click events]
  Event --> Report[Reconciled spend and analytics]
  Report --> Settle[Settle or release remaining budget]
  Review -->|Rejected| Refund[Reject and refund or release]
  Reserve -->|Pause, expiry, account block| Stop[Stop delivery]
```

Everything in this diagram is proposed. Reuse the existing admin permission/moderation system, payment-order verification and taxonomy/geographic filtering only after confirming ownership and idempotency contracts.

## 12. Security threat model

Severity reflects plausible impact from source evidence, not a claim that exploitation has occurred. “Existing protection” is limited to code actually traced.

| Threat | Evidence-based attack path | Existing protection | Severity | Recommended mitigation |
|---|---|---|---|---|
| Paid entitlement persists after expiry | Expiry job clears legacy fields while entitlement service uses unified tier. | Hourly legacy-tier reset; DB-backed entitlement source. | **High** | Make entitlement resolution expiry-aware and reset all representations atomically; regression tests for every tier/role. |
| Multiple refresh-token families despite mandatory single-session policy | Login calls `CreateSession`, inserts a new family; prior families are not revoked there. | Refresh rotation and reuse detection within family. | **High** | Atomically replace the common account session and revoke all older refresh/admin credentials; add concurrency tests. |
| Buyer phone disclosed before seller acceptance | Seller order query/API returns phone/email and UI prints phone. | Authenticated seller ownership path; UI gates call action only. | **Medium/High privacy** | Decide explicit lead-consent contract; redact at repository/handler until allowed; test all seller endpoints. |
| Upload storage exhaustion | Any authenticated caller can store files; max 20 MB per image and per-user route limiter, no account byte quota/owner ledger. | Magic-prefix/size checks, random names, upload limiter. | **High** | Quota reservation, stricter shared limit, private staging, abuse monitoring, cleanup. |
| Malformed/decompression-bomb image | Header-level checks accept formats without full decode or pixel/dimension cap. | Allowlisted JPEG/PNG/WebP headers and size limit. | **Medium** | Decode with bounded dimensions/pixels, re-encode, resource isolation, adversarial corpus. |
| Public media metadata leakage | Original bytes saved without metadata stripping and served publicly. | Random filename; basic type check. | **Medium** | Strip metadata, process assets server-side, expose only renditions; audit existing objects before changing delivery. |
| Orphaned assets consume disk | Upload succeeds before product reference; replacement changes DB rows without physical cleanup. | Random filenames; relational image rows. | **Medium/High operational** | Ownership state, reservation and reconciliation worker; monitor disk headroom. |
| Image entitlement bypass through direct upload | Upload route auth does not establish listing owner/tier; it stores unbound file, separate from product checks. | Product service validates image count per listing. | **Medium** | Separate temporary upload capability from attach-time account/listing authorization. |
| URL-import SSRF | URL importer fetches remote images. | Private/reserved IP checks, redirect validation, socket check, 10 MB/15 sec caps. | **Low/Medium residual** | Retain controls; test DNS rebinding, IPv6/mapped addresses, redirects and timeouts. |
| Phishing/external link misuse | User-controlled social/custom URLs are displayed. | URL sanitation and tier gate on sale/rent. | **Medium** | Verify domain ownership where “verified” is claimed; warn users and moderate reports. |
| Contact request harassment | Authenticated repeated requests or scraping of contact access. | Worktree rate limiter and DB per-user/daily controls; approval and audit. | **Medium** | Distributed limits, block/report, abuse review and owner notification. |
| Geographic access inference | Exact `kebele`/hierarchy filters can produce count/result differences despite redacted output. | Public response redacts exact location fields in worktree. | **Medium if locality is sensitive** | Coarsen/filter by policy, suppress low-count responses, test inference. |
| Payment callback forgery/replay | Forged or replayed provider callback could affect fulfillment. | Provider adapters, signature processing, idempotency/transaction code. | **High impact; exploitability not established** | Test invalid signatures, nonce/order binding, duplicate and out-of-order callbacks; reconcile gateway statements. |
| Membership race/duplicate fulfillment | Concurrent upgrades/webhooks target same user/order. | Row locks, fulfillment state, idempotency fields visible in service/repository. | **Medium residual** | Concurrency and callback replay integration tests; one canonical fulfillment path. |
| Fake identity verification | False callback or misconfigured adapter could assign verified status. | Signed callback, nonce/provider transaction fields, mock fails closed. | **High impact; exploitability not established** | Contract-backed signature test vectors, key rotation, replay tests, provider approval and audit alerts. |
| Stolen account abuse | Attacker uses valid account/session to create listings, requests, upload or spend. | Password/OTP/session checks, admin passkeys, rate limits. | **High** | Risk-based step-up for payment/contact mutations, session inventory/revocation, user alerts. |
| Privilege escalation or IDOR | Mutating endpoint accepts foreign object IDs or stale claims. | Route auth, admin permission middleware, service/repo ownership checks in some flows. | **High impact; exhaustive coverage not verified** | Automated negative authorization matrix for every object mutation and admin permission. |
| Admin misuse | Privileged user changes entitlements, content, users or payment status. | Live admin session/role and permission checks, admin audit tables. | **High impact** | Least privilege, dual control for payment/identity/entitlement overrides, immutable audit review. |
| Promotion fraud/fake impressions | Future campaign endpoint could accept replayed or automated delivery events. | No campaign billing system found. | **High if introduced without controls** | Signed/deduplicated server-side events, bot filters, budget caps, reconciliation and appeals. |
| Campaign budget manipulation | Client changes campaign budget/target/payment state. | No user campaign implementation found. | **High if introduced** | Server-priced campaigns, immutable ledger, row locking, refund/settlement invariants. |
| Multi-instance limiter/job inconsistency | In-process limits/jobs run separately on each API replica; Redis is optional. | Optional Redis and SQL idempotency patterns in some workers. | **Medium/High at scale** | Shared limiter state; worker leases/leader coordination; prove idempotency before replicas. |
| CSRF/cache privacy regression | Cookie-authenticated writes or contact responses cached/shared. | CSRF middleware and worktree private/no-store contact detail/phone paths. | **Medium** | API-level cache headers on all personalized PII responses; CSRF negative tests and cache integration tests. |

## 13. Performance, scalability, and operating cost

The repository does not include load-test results or a current production capacity report. “Millions of daily users” cannot be translated into throughput without concurrent users, request mix, bytes per session, geography, retention, and service-level targets.

| Area | Source evidence | Limit / next measurement |
|---|---|---|
| PostgreSQL pool | `backend/internal/config/config.go`: default max 25, min 5; compose uses a single DB service | Per-process pool multiplies by replicas. Measure active connections, p95/p99 queries, locks, and peak concurrent sessions; test PgBouncer/managed pooler if needed. |
| Search | PostgreSQL search/filter repositories and migrations with trigram/full-text/index support | No `EXPLAIN ANALYZE` or production cardinality available. Profile actual query plans before adding a separate search engine. |
| Upload throughput | Local disk writes and static serving; 20 MB configured handler cap | Measure accepted/rejected bytes, disk saturation, upload duration and public egress. No object-storage/CDN evidence. |
| Workers | Ticker goroutines created by each API process | Replica duplication and failure recovery need explicit idempotency/leases; measure job lag and dead-letter/retry needs. |
| Cache/rate limits | Redis optional for the cache abstraction; Fiber route limiters use local process storage | Route limiter state is not shared through Redis; replicas enforce independent counters. Verify any external gateway limits separately. |
| Frontend/media | Browser-side optional cropper, public original files | Measure mobile data size, LCP, image variants, slow-network retries, accessibility. No video cost/pipeline. |
| Analytics | View/contact counters, search event handling and search analytics | Campaign analytics should not synchronously overload listing reads; use bounded async pipeline after data-volume tests. |

**Cheapest reliable sequence:** capture current request/query/storage metrics; add missing correctness tests; make limits shared and observable where multiple replicas are expected; move user media to private object storage with CDN/processed renditions; isolate durable processing workers; add heavier search/recommendation infrastructure only if measurements justify it. Do not add Kafka, a separate search cluster, or ML ranking based solely on a daily-user aspiration.

### Cost model (no provider prices invented)

For a billing period, estimate:

- **Stored media:** `Σ retained original bytes + Σ rendition bytes + video renditions + backups`.
- **Object storage:** `stored GB-month × provider rate + request/operation charges`.
- **Delivery:** `egress GB × CDN/origin rate`, separated by image/video and cache-hit ratio.
- **Processing:** `image jobs × CPU seconds` plus `video minutes × codec/resolution profile rate`.
- **Database:** primary/replica compute, storage growth, backups, IOPS, connection pooling and analytics retention.
- **Campaign delivery:** billable impressions/clicks × fraud-adjusted delivery cost plus analytics retention.
- **Notifications:** `messages by channel × provider unit cost`, retries, and opt-out handling.

Required inputs are actual storage use by account and asset type, image size distribution, rendition multiplier, monthly upload/deletion volumes, average video duration/resolution, watch completion and egress, expected peak concurrency, retention/backups, provider prices/region, and support/moderation cost. The current source does not provide those inputs.

## 14. Documentation reconciliation

| Documentation file | Current accuracy against source | Missing topics or conflict | Required action |
|---|---|---|---|
| `02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/02_AUTHENTICATION/TOKEN_MANAGEMENT.md` | Rotation/family behavior is described; current creation path does not demonstrate one active family. | Mandatory global single-session policy, multi-family behavior and marketplace JWT revocation semantics. | Update to document the mandated architecture and only claim it after integration tests pass. |
| `05_FINANCIAL_AND_PAYMENT_SYSTEM/03_SUBSCRIPTION_AND_MEMBERSHIP_BILLING.md` | Billing concepts exist, but its subscription-row/JWT-tier narrative does not match the central DB entitlement snapshot path. | Unified fields, expiry worker mismatch, parallel upgrade services, provider status. | Reconcile with current membership service and verified migration/runtime state. |
| `02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/04_IDENTITY_VERIFICATION/` (all files) | Identity session, consent, phone and admin review foundations exist. | Provider contract authorization, retention/cleanup, distinct trust claims, production test evidence. | Add provider-specific verified/not-verified status and retention matrix. |
| `04_CENTRAL_BROKER_AND_OPPORTUNITY_SYSTEM/07_CONTACT_AND_CONNECTION_RULES.md` | Worktree contact API is described; listing redaction exists in current source. | Seller order endpoint returns buyer contact before status-based release; geo query inference and email policy. | Reconcile exact broker consent/release rules against API response and UI. |
| `04_CENTRAL_BROKER_AND_OPPORTUNITY_SYSTEM/01_BROKER_ARCHITECTURE.md` | Broker/order/listing model exists. | Contact visibility by order state and precise-location audience. | Add source-backed contact-field lifecycle and regression contract. |
| `08_SECURITY_AND_COMPLIANCE/03_THREAT_MODEL_AND_RISK_REGISTER.md` | Broad trust boundaries and major middleware/services are represented. | Membership expiration, session-family policy, storage accounting, pre-acceptance buyer contact, multi-instance workers, worktree-only privacy feature. | Add findings from this report after confirmation/triage. |
| `09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/TABLE_CATALOG.md` | Core entities listed; worktree contact tables are described. | Reconcile actual live catalog and source migration counts; identify worktree-only objects. | Mark source-only vs live-verified; refresh from read-only `pg_catalog` in an approved environment. |
| `11_INFRASTRUCTURE_AND_OPERATIONS/07_CACHING_AND_STORAGE.md` | PostgreSQL, Redis, filesystem upload concepts described. | Current local named volume, no upload cleanup/byte ledger, cache/limiter multi-replica posture; source object totals are not live counts. | Correct topology and add storage lifecycle/backup/restore verification. |
| `10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/ENDPOINT_REGISTER.md` | Route register covers current API and worktree privacy additions. | Seller order contact policy and external URL import Ultra discrepancy; runtime authorization proof. | Reconcile route inventory with 401 route declarations and add access-state matrix. |
| `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/02_TESTING_ARCHITECTURE/UNIT_TESTING.md` | Some focused Go tests now exist in worktree. | No broad API/database/frontend suites; npm configured test glob has no current tests. | Update evidence count/status and define minimal regression gates. |
| `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/UNVERIFIED_FEATURES_REPORT.md` | Accurately emphasizes runtime verification debt in general. | It predates current worktree privacy unit test and source changes; claims about test deletion/runtime smoke must be date-scoped. | Add audit date and reconcile only after repeatable CI evidence exists. |
| `.github/workflows/webpack.yml` (repository configuration, not pillar doc) | CI jobs and commands are explicit. | Calls missing `backend/scripts/validate_migrations.sh`. | Restore the intended safe validator or correct workflow path; confirm CI actually runs. |

Keep the report in the existing final-audit folder. Updating indexes/change logs or other existing docs is outside this reconnaissance-only artifact change and should be a documentation follow-up after review.

## 15. Proposed architecture and data model

Extend the existing Go domain layers rather than creating a second platform stack. Keep PostgreSQL authoritative for entitlement decisions, payments, privacy grants and moderation. Move user media to a dedicated asset service boundary with object storage and asynchronous processing. Keep delivery metadata and ownership in PostgreSQL; do not store raw video/image bytes in DB. Keep identity claims and membership entitlements separate. Add campaign services only after funds, moderation and event accounting are auditable.

```mermaid
flowchart LR
  Client[Next.js client] --> API[Go API and authorization]
  API --> Entitlement[Expiry-aware entitlement policy]
  API --> Privacy[Contact and geography policy]
  API --> Trust[Identity and certification claims]
  API --> Campaign[Campaign and sponsored inventory service]
  Entitlement --> PG[(PostgreSQL authority)]
  Privacy --> PG
  Trust --> PG
  Campaign --> PG
  API --> Asset[Asset service]
  Asset --> Reserve[Quota and asset ledger in PostgreSQL]
  Asset --> Queue[Durable processing queue]
  Queue --> Worker[Isolated media workers]
  Worker --> Object[(Private object storage)]
  Object --> CDN[Processed delivery through CDN]
  API --> Payments[Verified payment adapters]
  Payments --> PG
```

### Proposed data-model additions (conceptual, not implemented)

| Conceptual record | Purpose | Key invariant |
|---|---|---|
| `media_assets` | Account owner, object key, media type, processing/moderation state, checksum, byte size, retention state | Unique object identity; an asset has one accountable owner. |
| `media_asset_variants` | Processed outputs, dimensions/codec/bytes, parent asset | Only approved variants are deliverable; retry-safe generation. |
| `quota_reservations` / usage ledger | Atomic bytes/slot reservation and release | No over-quota concurrent uploads; idempotent transitions. |
| `verification_claims` | Claim type, issuer, evidence reference, status, verified/expiry/revocation timestamps | Membership is not an identity claim; every badge resolves to a claim. |
| `contact_grants` / `user_blocks` | Purpose/scope/expiry, requester-owner/product context, revocation | Access is subject/resource scoped, auditable and revocable. |
| `promotion_campaigns` / budget ledger | Advertiser, objective, moderation, schedule, budget, targeting and state | Server-side budget cannot be spent below zero; payment and delivery are reconciled. |
| `campaign_events` | Deduped impression/click and attribution | Idempotency key, source, timestamp and bot/risk disposition. |
| `saved_searches` / `user_follows` | User interest subscriptions | User consent, bounded fanout, notification preferences and deletion semantics. |

These are conceptual design names, not repository objects. Reuse `users`, `products`, `membership_plans`, `membership_entitlements`, `payment_orders`, `identity_audit_logs`, `notifications`, moderation and taxonomy where their ownership and invariants fit. Avoid duplicating records already represented by those structures.

```mermaid
erDiagram
  USERS ||--o{ MEDIA_ASSETS : owns_proposed
  PRODUCTS o|--o{ MEDIA_ASSETS : attaches_proposed
  MEDIA_ASSETS ||--o{ MEDIA_ASSET_VARIANTS : derives_proposed
  USERS ||--o{ QUOTA_RESERVATIONS : reserves_proposed
  USERS ||--o{ VERIFICATION_CLAIMS : holds_proposed
  USERS ||--o{ CONTACT_GRANTS : owner_or_requester_proposed
  PRODUCTS o|--o{ CONTACT_GRANTS : scopes_proposed
  USERS ||--o{ PROMOTION_CAMPAIGNS : advertises_proposed
  PROMOTION_CAMPAIGNS ||--o{ CAMPAIGN_BUDGET_LEDGER : accounts_proposed
  PROMOTION_CAMPAIGNS ||--o{ CAMPAIGN_EVENTS : measures_proposed
  USERS ||--o{ SAVED_SEARCHES : subscribes_proposed
  USERS ||--o{ USER_FOLLOWS : follows_proposed
```

All entities in this proposed diagram are new conceptual records unless an existing entity is named as `USERS` or `PRODUCTS`. The diagram is not a migration specification.

### Migration dependency graph (proposed)

```mermaid
flowchart TD
  A[Confirm policies and reconcile live data] --> B[Fix central membership expiry and session rule]
  B --> C[Add entitlement/session regression coverage]
  C --> D[Define asset ownership and quota semantics]
  D --> E[Add asset ledger and reservation migration]
  E --> F[Provision private object storage and processing workers]
  F --> G[Backfill, dual-read, reconcile and switch media delivery]
  C --> H[Reconcile phone, email and geo access rules]
  H --> I[Deploy contact grants, blocks and privacy API]
  C --> J[Verify identity provider contract and retention]
  J --> K[Separate identity/business trust claims and UI]
  F --> L[Campaign moderation, payment and budget ledger]
  I --> L
  K --> L
  L --> M[Sponsored delivery and deduped analytics]
  M --> N[Follows, saved searches and advanced ranking]
```

## 16. Main authorization and implementation lifecycle diagrams

### Request authorization flow

```mermaid
flowchart TD
  Req[API request] --> Token[Bearer token or session cookie]
  Token --> Parse{Valid JWT or session token?}
  Parse -->|No| Deny401[401]
  Parse -->|Yes| Active[Check account active]
  Active -->|No| Deny401
  Active -->|Yes| Admin{Admin request?}
  Admin -->|Yes| Session[Validate active admin session and live role]
  Session -->|Invalid| Deny401
  Session -->|Valid| Permission[Check named admin permission]
  Permission -->|Denied| Deny403[403]
  Permission -->|Allowed| Owner[Check resource owner and current entitlement]
  Admin -->|No| Owner
  Owner -->|Denied| Deny403
  Owner -->|Allowed| Service[Execute service with audit and transaction]
```

This is the recommended invariant sequence. Current code enforces parts in middleware/handlers/services; an exhaustive route-to-permission matrix is **NOT VERIFIED**.

## 17. Implementation readiness and dependency plan

| Capability | Verdict | Prerequisites and order | Main changes/tests/rollback considerations |
|---|---|---|---|
| Membership expiry and entitlement authority | **READY WITH CHANGES; P0** | First. Confirm duration/renewal/downgrade policy and reconcile unified/legacy rows. | Atomic expiry authority; test all paid actions just before/after expiry and concurrent renewal. Roll back policy code while retaining compatible data. |
| Global single-active-session security | **NOT IMPLEMENTED; P0** | Requirement is explicit; current marketplace and admin auth paths use separate session records without replacement. | Add one account-wide session authority, revoke all old families/rows atomically, and test login/refresh races and cutover. |
| Payment correctness | **READY WITH CHANGES; P0 prerequisite** | Provider contract/config and one fulfillment authority. | Signature, replay, amount/currency/order/user binding, duplicate/out-of-order webhook and reconciliation tests; safe pending behavior. |
| Contact privacy and seller/buyer lead policy | **BLOCKED BY POLICY / P0** | Decide consent at order submission vs post-acceptance disclosure; verify local migration rollout. | Backend field-level authorization for every query; privacy/cache/inference tests; rollback by keeping old API shape without exposing restricted fields. |
| Identity and certification claims | **BLOCKED BY EXTERNAL DEPENDENCY; P1** | Provider authorization, legal basis, retention schedule, test credentials and claims policy. | Verify callback cryptography/nonce/replay, phone conflict, deletion/access audit; badges must be revocable and distinct from membership. |
| Account-wide image quota | **REQUIRES ARCHITECTURAL WORK; P1** | Agree scope, usage accounting, storage provider and cleanup policy. | Add reservation ledger and backfill/reconciliation; dual-run counts before enforcement; avoid suddenly blocking current users. |
| Image processing and cleanup | **REQUIRES ARCHITECTURAL WORK; P1** | Asset ownership/ledger and object storage. | Processed renditions, EXIF removal, bounded decoder, idempotent cleanup, fail/retry monitoring; staged migration and restore test. |
| Video storage/processing | **BLOCKED BY DEPENDENCY; P1** | Provider, format/size/duration policy, moderation, transcoding cost, delivery and legal rights. | New async worker/queue and byte accounting; start behind feature flag for internal trial. |
| Geographic audience rules | **READY WITH CHANGES; P1** | Policy for broad area, exact location, role/admin and listing types. | Central access policy covering filters, counts, map/HTML/API, with inference tests. |
| Public email and external links | **READY WITH CHANGES; P2** | Define consent, verification and link-count policy. | Separate private login email from public contact; challenge ownership, sanitize, abuse/report/revoke. |
| Paid campaigns/sponsored placement | **BLOCKED BY DEPENDENCY; P2** | Moderation, verified payment, budget ledger, disclosure, event dedupe, targeting consent. | Separate sponsored inventory from organic rank; test budget race, refunds, impression replay and pause. |
| Follows and saved searches | **READY AFTER PRIVACY/NOTIFICATION FOUNDATIONS; P2** | User consent, preference/opt-out, block semantics and bounded fanout. | New relationship/query model and notification preference; deletion/retention and fanout load tests. |
| Advanced recommendations/fraud scoring | **NOT RECOMMENDED FIRST; P3** | Clean, consented events, evaluation metrics, fairness and human review. | Offline evaluation, holdouts, monitoring/rollback; no source evidence justifies model capacity claim today. |

### Safest implementation sequence

1. **P0 correctness:** fix and test tier expiry; implement the mandated singleton session authority; establish payment callback state-machine tests; resolve broker phone/email disclosure policy; ensure CI migration validator path works.
2. **P1 authority and privacy:** define entitlement ownership, account-level quota semantics, contact/geographic access rules, identity claim meanings and retention; introduce only backward-compatible schema changes.
3. **P1 media foundation:** collect usage/cost baselines; introduce asset ledger/reservations and private storage; test reprocessing, orphan cleanup, restore, quotas and moderation; then enforce allowances gradually.
4. **P2 growth:** verified social profiles/public email, follows/saved searches and campaigns after notification, moderation, budget and privacy controls are proven.
5. **P3 optimization:** recommendation/fraud models after consented events and measured quality; preserve organic fallback and operator rollback.

## 18. External requirements and unresolved questions

1. How should pre-existing regular and administrator session rows be handled during cutover, including accounts with multiple active token families or admin sessions?
2. Are the proposed image counts per listing, per active account, or simultaneous visible assets? Do thumbnails/originals count toward bytes?
3. What storage provider, region, CDN, backup retention, egress budget, and operational owner are available?
4. What are current asset bytes by user/listing/type, image-size distribution, upload/delete rates, orphan count, and largest account usage?
5. Is order-form submission explicit consent for a seller to receive buyer phone/email immediately? If not, what exact status releases each field?
6. Is exact kebele/location sensitive, and should public search support exact locality filters without revealing counts/results to arbitrary viewers?
7. What official Fayda/NIDP provider contract, API schema, callback signature, permitted attributes, credential, consent text, and data-retention/deletion terms apply?
8. Is phone matching mandatory for identity claims? How are duplicate identities, shared numbers, changed numbers, minors, and provider conflicts handled?
9. Which independently reviewable business/professional/organization credentials can be shown, who issues them, and how do expiry/revocation work?
10. Which payment providers are production-authorized and configured? Who reconciles failed/late/duplicate callbacks and disputes?
11. Who may buy sponsored placement, which content categories are excluded, and what sponsored label, targeting, budget, refund and frequency policies apply?
12. What are target peak concurrent users, read/write mix, p95/p99 targets, device/network profile, data residency, availability objective, and recovery point/time objectives?
13. Are analytics/search events consented, retained, anonymized and deletion-compatible? Who may access raw IP/user-agent records?
14. What is the expected number of API replicas? How should process-local limiter counters and in-process scheduled workers be coordinated at that scale?
15. Which existing uncommitted files are intended for eventual integration, and what review process should validate their migration and behavior before deployment?

## 19. Global Single Active Session Requirement

> **Implementation addendum (2026-12-17):** The original findings and verdicts in this section were recorded before the session-policy code changes below and are retained as a historical reconnaissance snapshot. Current implementation and test status are maintained in [Security Audit and Remediation Status](../../08_SECURITY_AND_COMPLIANCE/SECURITY_AUDIT_AND_REMEDIATION_STATUS.md) and [Single Session Policy](../../02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/06_SESSION_AND_DEVICE_MANAGEMENT/SINGLE_SESSION_POLICY.md). The repository now includes a PostgreSQL-backed shared session authority, session-bound JWTs, serialized replacement, fail-closed middleware checks, and automated tests. Migration and tests have **not** been executed/verified in this session; production acceptance remains pending.

### 19.1 Historical pre-implementation verdict

**FAIL — the required global `LAST SUCCESSFUL LOGIN WINS` rule is not implemented.** Source paths establish that two independently authenticated devices/browsers can each retain credentials that the server accepts at the same time. This applies to marketplace accounts and administrator/staff accounts. No mobile client is present, but future clients using current API tokens would share the same missing server-side session authority.

The strongest direct evidence is `backend/cmd/api/main.go`: `Middleware.WithSessionValidator` is wired to `adminAuthSvc.ValidateSession`, while the marketplace `SessionService` is not wired as a protected-request validator. `Middleware.RequireAuth` in `backend/internal/middleware/middleware.go` validates a regular JWT signature and account-active status, then accepts marketplace claims without checking a current session identifier or the corresponding refresh-token family. `OptionalAuth` also accepts regular JWT claims without checking active account/session state. An old, correctly signed, unexpired marketplace JWT therefore remains usable after refresh revocation, logout, password change, or a future session replacement unless it expires or the account-active check rejects it.

No database connection or concurrent-login test was run. The repository has no auth/session test files and no isolated session integration harness. The conclusions below are static source findings; concurrency outcomes are predicted from control flow and SQL, not runtime test results.

### 19.2 Historical end-to-end authentication path trace (before the implementation addendum)

| Area | Current path and evidence | Current result |
|---|---|---|
| Marketplace session creation | `SessionService.CreateSession` in `backend/internal/service/session_service.go` issues a 15-minute access JWT, creates a 32-byte cryptographic refresh secret (hex encoded), makes a UUID refresh-family ID, hashes the refresh secret with SHA-256, and inserts a row. | The refresh secret has 256 bits of random input. There is no separate marketplace session ID in the JWT and no singleton current-session record. `family_id` is UUID lineage, not the current account-wide session authority. |
| Login entry points | `/api/auth/login`, `/api/seller/login`, `/api/buyer/login`, and `/api/auth/otp/login` in `backend/cmd/api/routes.go` call handlers which make new refresh families. Unified registration and capability activation also call `CreateSession`. | None of these flows revokes the previous marketplace token family. Role/capability changes can mint another family too. |
| Session creation failure | `AuthHandler.loginAsRole`, `OTPLogin`, `UnifiedRegister`, `UnifiedLogin`, and `ActivateCapability` keep the AuthService-issued JWT if `CreateSession` errors; they do not fail the login response. | A valid 15-minute JWT can be returned with no refresh-token row/cookie and no session linkage. This is a fail-open issuance path. |
| Marketplace access-token validation | `RequireAuth` calls `security.ParseJWT`; for non-admin users it calls the active-account checker and then copies JWT role/capability/tier claims to request locals. `SessionService`/`user_refresh_tokens` are not consulted. | Any still-valid signed marketplace access JWT is accepted independently of refresh-token revocation or a newer login. Role/capability claims can remain stale up to JWT expiry. |
| Optional authentication | `api.Use(d.MW.OptionalAuth)` applies broadly in `registerRoutes`; `OptionalAuth` parses a standard JWT and populates user/role/tier locals without invoking the active-account checker or current-session validation. Public endpoints include product discovery/detail/attributes and order creation. | Stale or revoked-account marketplace JWT claims may still influence public/optional behavior, including tier-gated content. This is a separate bypass that must be closed along with `RequireAuth`. |
| Refresh rotation | `RotateSession` hashes and loads the refresh token; creates a new access JWT and refresh token; `SessionRepo.RotateRefreshToken` transactionally marks the old row revoked and inserts the successor. | Rotation is atomic within one token lineage, but does not check that its family is the account's currently active login. A prior login's refresh token remains eligible after a later login. |
| Refresh replay | Reuse outside the 10-second grace invokes `RevokeFamily` only for that UUID family. | The handler error says “all sessions revoked,” but the repository SQL revokes one family. Other families for that user remain valid. During grace, a consumed token is accepted and returns a new access JWT plus the same already-revoked refresh token. |
| Concurrent refresh in tabs | Frontend `core.ts` has an in-module `isRefreshing` promise; it does not coordinate independent tabs. Server grace exists in `RotateSession`. | Same-runtime requests coalesce. Separate tabs can race. Depending on read/commit order, one refresh can fail; a later reader in the 10-second grace can receive the consumed refresh token, and a subsequent replay after grace revokes that family. Tab behavior is not reliably established. |
| Refresh row concurrency | `RotateRefreshToken` uses a transaction and conditional `UPDATE ... WHERE is_revoked = FALSE`; a concurrent second updater seeing zero rows returns `ErrSessionRevoked`. | This prevents two successor inserts for the same refresh token. It does not serialize separate login families or enforce one current family per user. |
| Administrator login/session | Password+email OTP through `AdminLoginStep1/2` and passkey `AdminAuthHandler.FinishLogin` call `CreateAdminSession`. That creates a 32-byte random token, hashes it, and inserts a row in `admin_sessions`; admin JWT includes the row's serial `SessionID`. | Each admin request validates its associated admin session in PostgreSQL, so explicit admin-session revocation is effective at the backend validation point. However, each login inserts another active row; there is no create-time revoke or one-active-session constraint. Multiple admin devices remain authenticated. |
| Administrator access token | Admin JWT lifetime is 12 hours (`GenerateAdminJWT`); `RequireAuth` validates `SessionID` via `ValidateSessionByID`, and reads live admin role/user. The JWT also carries a `session_token` claim although request validation uses the session ID. | Better revocation semantics than marketplace JWTs, but still per-session rather than one global active session. The 12-hour access JWT exceeds the requested ~15-minute target; server validation mitigates but does not remove that exposure. Existing admin session idle/absolute timeouts are 30 minutes/12 hours, or 15 minutes/4 hours for executive/owner contexts. Do not duplicate the raw session secret inside an access JWT. |
| Database/session schema | `034_user_session_tables.sql` has `user_refresh_tokens` with unique `token_hash`, per-user and family indexes; per-user index is non-unique. `admin_sessions` is a distinct table. | No cross-client `active_session` row with unique `user_id`, generation counter, or constraint joins marketplace and admin auth. |
| Identity inputs | `ip_address` and `user_agent` are stored on refresh/admin session records. Admin device registration exists separately. | Neither IP, user-agent, nor device fingerprint is used as the authority for regular session validity. Preserve that property; metadata can support display/audit only. |

### 19.3 Replacement, logout, account events, and bypasses

**Session replacement and concurrent login:** `CreateSession` calls `CreateRefreshToken`, which performs a single `INSERT`; it has no transaction that locks an account row, revokes prior families, or updates a singleton current-session record. `CreateAdminSessionWithDevice` similarly inserts an admin session without revoking earlier ones. Two independent logins can therefore produce two active refresh families or admin rows. No server ordering defines which one is “last.”

**Immediate access invalidation:** ordinary access JWTs have a 15-minute expiration but no marketplace `session_id`/`jti` claim linked to a server row. Revoking a refresh token or family does not change that JWT. `/api/auth/logout` and `/api/auth/logout-all` revoke refresh rows, ignore revocation errors, and clear cookies; they do not revoke already issued marketplace access JWTs. A protected request carrying such a JWT can still pass until expiry while the account is active. `logout-all` revokes regular refresh rows only; there is no global common session row spanning the separate admin-session table.

**Password changes and resets:** `AuthService` is wired to `SessionService.RevokeAllUserSessions`, which revokes `user_refresh_tokens`. Service methods ignore revoker errors. Marketplace access JWTs remain accepted because middleware does not check those rows. The buyer password handler does not clear current cookies. Admin password change/reset also calls the same marketplace refresh-token revoker but does not revoke the administrator's separate `admin_sessions`; an already issued passkey/admin session can remain active after password change. Seller password change clears current cookies, but cannot invalidate another device's already-issued JWT.

**Account disable/suspension:** `RequireAuth`'s active-account cache has a 10-second per-process TTL; after that, a standard protected JWT should fail while the user remains inactive. Admin session validation loads the current user and rejects inactive/demoted admins. However, the `AdminService` revoker injected in `main.go` revokes `admin_sessions` only, not `user_refresh_tokens`; its errors are ignored by suspend/ban/role-change callers. Regular refresh checks the current account state and rejects while disabled, but old refresh rows are not necessarily revoked, so reactivation can make them usable again. This is not immediate, global session revocation.

**Role and permission changes:** admin role changes call the admin-session revoker, but ignore errors; if the DB revocation succeeds, old admin JWTs fail server-side session validation. For regular marketplace JWTs, `RequireAuth` uses role/capability claims from the token and does not reload the current role. A seller/buyer/capability change can leave old authorization claims effective until JWT expiry. Role/status changes must revoke or rotate the common session state and protected requests must use current authorization state.

**Logout and cached client state:** `AuthContext.logout` removes `huntiq_token`, `huntiq_user`, and `sessionStorage`, resets React auth/admin state, calls backend logout, then deletes browser cookies through the Next session route. The server admin-specific `/api/admin/logout` revokes only the presented admin session (and ignores errors) and clears the admin-session/CSRF cookies; it is not a global account logout. No WebSocket/SSE forced logout path was found. No explicit IndexedDB/Cache Storage private-data purge was found in the traced logout path; other application/service-worker caching behavior was not comprehensively verified.

**WebSocket/push:** no WebSocket, Socket.IO, or SSE session-notification implementation or route was found. There is no forced-logout signal. This is a UX gap; it does not excuse missing server-side validation.

**Cookie, CSRF, and BFF/SSR:** backend cookies are `HttpOnly`, `Secure` outside development, `SameSite=Lax`, and path `/`; the CSRF cookie is intentionally script-readable and uses a double-submit header. `CSRFProtect` checks allowed Origin when present and requires a matching token for ordinary cookie-authenticated mutations, but its public-auth exemptions include login/refresh/logout/logout-all paths. The Next `/api/auth/session` POST checks same-origin/fetch-site, then accepts a JWT-shaped, unexpired token without signature/session verification and sets `hm_token`/`huntiq_session`; backend must remain authoritative. Its GET decodes claims without signature verification for non-secret UI profile hydration. `frontend/src/lib/api/core.ts` uses `BACKEND_URL` directly during server execution and does not explicitly forward the incoming SSR request cookie; correct SSR credential propagation is **NOT VERIFIED**. The BFF route itself does not set `huntiq_refresh`; successful refresh-cookie propagation through the configured API rewrite needs deployment-level verification.

**Offline devices:** the browser client aborts requests when offline. No server revocation message can reach a disconnected device. Currently its 7-day refresh token is not invalidated by a later login, so it can reconnect and refresh while the account remains active. Under the target design, the server must reject old `sid` on the first reconnect request, then the client must clear credentials and private caches. Local cached content cannot be remotely erased while a device is offline; minimize persistent sensitive data and clear it on logout/revocation notification/reconnect.

### 19.4 Required target architecture

Use a PostgreSQL-authoritative, account-wide active-session record shared by marketplace, admin/staff, web, and future mobile authentication. Do not use IP, user-agent, or device fingerprint as an active-session decision.

1. **One row per account:** add a canonical session record keyed/uniquely constrained by `user_id`, with a cryptographically random 32-byte (256-bit) session identifier stored hashed, generation, refresh-family binding, creation/expiry, revoked/replaced timestamps, and non-authoritative client metadata. Bind any retained `admin_sessions` row to this same account session or fold its portal/idle metadata into the common session model.
2. **Atomic login replacement:** after credentials/MFA/passkey verification, begin a transaction, lock the account/session authority row (`SELECT ... FOR UPDATE`), revoke the old active session and all its refresh tokens/admin grants, create the new single active record and initial hashed refresh token, then commit. Return/set credentials only after commit. If the transaction fails, report login failure and do not return an unbound AuthService JWT; rollback leaves the previous session as the sole active session. For simultaneous logins, the later successful replacement transaction/commit becomes authoritative; a response that arrives later with a superseded credential must fail.
3. **15-minute access JWT binding:** include the current session identifier/generation in the signed access JWT; use an approximately 15-minute lifetime for admin and marketplace access tokens. On every protected request, compare it to the current PostgreSQL active-session row and current account status/role. A valid signature alone is insufficient. Do this in `RequireAuth` and `OptionalAuth`; invalid old sessions must not populate identity/tier locals on public paths. Avoid a stale per-process cache for this check if immediate invalidation is required. Keep the raw refresh secret out of access-token claims.
4. **Refresh tokens:** continue using at least 256-bit random secrets, store only a cryptographic hash, rotate transactionally, and bind every token to the current session ID/family. On refresh, lock/check the canonical active session and refresh row in one transaction. Replaced-session tokens must fail. Replay detection should invalidate the compromised lineage and never revive a prior session. Preserve tab safety with cross-tab coordination or a deliberate idempotent refresh protocol that never returns a consumed token as current.
5. **All issuance paths:** route password login, OTP login, registration auto-login, capability activation, admin password+OTP, admin passkey, and future mobile login through one session-creation service. Delete fail-open fallbacks that return pre-session JWTs. A direct JWT issuer must not be usable as an authenticated credential without the current `sid` check.
6. **Logout/security events:** logout revokes the active row and refresh family transactionally; logout-all becomes the same global revocation under the one-session rule. Password change/reset, account disable/ban/suspension, admin/staff role or permission removal, and passkey revocation must revoke the canonical account session in the same successful security operation. Do not report success if revocation failed. Preserve step-up/passkey and CSRF checks.
7. **Forced logout and client clearing:** after committed replacement/revocation, publish an outbox event for WebSocket/SSE/web-push delivery across instances. Clients clear in-memory auth, cookies, local/session storage, service-worker/IndexedDB private data, then redirect. Event delivery improves UX only; protected API checks are the security boundary.
8. **Browser and mobile contract:** web uses HttpOnly Secure Lax cookies plus CSRF for cookie-auth mutations; Android/iOS use the same auth/session/refresh/revocation endpoints and send the same session-bound bearer token. Both clients receive the same 401 for superseded sessions. Offline clients are rejected on reconnect.

### 19.5 Historical concurrency/race assessment; dynamic tests pending

These scenarios were **not dynamically executed** in reconnaissance: there is no auth/session test suite or isolated database harness, and the API's normal startup applies migrations. Current result column is a static code-path assessment. Each case must be implemented as an integration test against an isolated PostgreSQL instance before acceptance.

| Required scenario | Current source assessment | Required post-implementation assertion |
|---|---|---|
| Two simultaneous successful logins | **Fails by design evidence:** each login inserts an independent family; no account lock/current-session row. | Exactly one committed `sid` remains current; credentials from the superseded transaction receive 401. |
| Chrome login followed by Firefox | **Fails:** independent cookies and refresh families are accepted. | Firefox's committed login replaces Chrome; Chrome protected and refresh requests fail. |
| Two different devices | **Fails:** no global session state joins devices. | Device B login makes all Device A protected/refresh requests fail. |
| Web login followed by mobile login | **Not implemented/tested:** no mobile app, and API has no common session singleton. | Mobile login replaces web session using the same server authority. |
| Refresh racing with a new login | **Fails:** refresh rotates its family; login inserts another family without locking/revoking it. | A refresh transaction serialized before replacement cannot authorize after replacement commit; refresh after replacement is rejected. |
| Old access-token request after replacement | **Fails:** marketplace `RequireAuth` does not check a session row. | Every request beginning after replacement commit receives 401, even with a valid signature/expiry. |
| Old refresh-token replay after replacement | **Fails:** prior family remains active after new login. | Replaced family cannot refresh; replay cannot revive it or invalidate the newer valid session. |
| Offline device reconnect | **Fails:** prior 7-day refresh token is not revoked by later login. | First reconnect protected/refresh request is rejected and client purges private credentials/data. |
| WebSocket disconnection | **Missing:** no WebSocket/SSE channel or route found. | Connected old client receives a best-effort revocation event; independently verify its next API call is denied if event is dropped. |
| Database failure during replacement | **Fails closed requirement:** session-creation errors are ignored by several handlers and the original JWT is returned. | Login returns failure/no new credential; transaction rollback leaves at most the old session active. |
| Multiple concurrent protected API requests | **Fails for old token:** each marketplace request independently accepts old signed JWT while active. | Old `sid` is rejected across all routes; sensitive writes recheck session in their transaction if replacement races execution. |
| Two tabs refreshing together | **Not reliable:** mutex is per JS module/tab; server grace can return the consumed token and later treat it as replay. | Same browser session survives concurrent refresh without creating another session, losing the valid refresh cookie, or weakening replay detection. |

The first acceptance proof should use two independent cookie jars and a bearer/mobile client: log in A, verify protected request A succeeds, log in B, then verify A's protected request and refresh both return 401 while B succeeds. Repeat for password/OTP/passkey/admin paths and for failure injection during the replacement transaction. No IP or user-agent variation should be necessary for the result.

### 19.6 Historical global-session acceptance decision

At the time of this reconnaissance snapshot, the acceptance criterion was not met. After the implementation addendum, source code has been changed, but full acceptance is **NOT YET DEMONSTRATED**: migration application, automated test execution, PostgreSQL integration, independent browser/device flows, and performance verification remain pending. No claim of production verification is made.

## 20. Final readiness verdict and checklist

### Verdicts

| Major capability | Verdict | Reason |
|---|---|---|
| Central membership entitlements | **READY WITH CHANGES** | DB-driven foundation exists; expiry authority is inconsistent and needs a P0 fix. |
| Upgrade and payment fulfillment | **READY WITH CHANGES** | Transactional/idempotency building blocks exist; multiple paths and live provider behavior need conformance tests. |
| Global single-active-session authentication | **IMPLEMENTED IN SOURCE; VERIFICATION PENDING** | PostgreSQL authority and shared middleware/replacement code were added. Migration, test execution, browser/device race tests, and performance verification remain pending; see the implementation addendum and current security remediation report. |
| National-ID identity | **BLOCKED BY DEPENDENCY** | Source has consent/session/callback structure; provider authorization and runtime interoperability are not established. |
| Verification/certification badges | **READY WITH CHANGES** | Identity fields exist; paid-tier label “Gold Verified” risks claim confusion; no general certification evidence model. |
| Contact privacy | **READY WITH CHANGES / WORKTREE-ONLY** | Product redaction and a local phone-request implementation exist; DB application, all endpoints, and lead consent policy are not verified. |
| Geographic audience controls | **READY WITH CHANGES** | Hierarchical filters exist; explicit audience and inference controls do not. |
| Image quota/storage lifecycle | **REQUIRES ARCHITECTURAL WORK** | Per-listing count exists; no account bytes ledger, ownership, processing or cleanup. |
| Video | **BLOCKED BY DEPENDENCY** | No asset/transcoding/delivery/cost foundation. |
| Promotions and sponsored inventory | **REQUIRES ARCHITECTURAL WORK** | Admin banners and organic metrics exist; no campaign payment, budget, labeling, delivery or analytics lifecycle. |
| Follows/saved searches | **READY AFTER DEPENDENCY** | Not present; build only after privacy/block and notification-preference foundations. |
| Scale to millions of daily users | **NOT VERIFIED** | No throughput benchmarks, concurrency profile, production topology, provider limits or load-test results. |

### Direct answers

1. **Can the advancement fit the current architecture?** Yes, as extensions to the Go services, PostgreSQL authority, Next.js app and current admin/moderation/payment foundations. Media processing and campaign delivery need new infrastructure boundaries.
2. **What should be reused?** `EntitlementService` after expiry correction; membership/payment order state machine after unification; existing identity session/audit foundations; product/taxonomy/location models; permission-gated admin and moderation; notification infrastructure after preference controls.
3. **Which services should be extended?** Membership and payment fulfillment, upload/product image handling, contact/privacy authorization, identity claim handling, notification preferences and search analytics.
4. **Which new services are justified?** Asset/quota ledger and asynchronous media processing; later campaign/budget/event accounting. A general message broker or separate recommendation/search platform is not justified until measured need exists.
5. **Which schema changes are unavoidable?** For account-wide byte quotas/video, an asset ownership/variant/usage model; for certification, evidence-bearing claim records; for campaigns, campaign/budget/impression records; for follows/saved searches, user relationship/query records. Do not add them before approved invariants and migration plan.
6. **Highest security risks?** Old marketplace JWTs bypass any replaced/revoked refresh state; multiple regular/admin sessions remain independently valid; session-creation failure can return an unbound JWT; password/logout revocation does not invalidate marketplace access JWTs immediately; paid entitlement can continue after expiry; plus upload/storage exhaustion, buyer contact release ambiguity, and unverified external callback deployment.
7. **What can break existing functionality?** Reinterpreting per-listing limits as account-wide caps, changing tier fields, revoking sessions, hiding broker contact fields, moving public upload URLs, altering identity requirements, and enforcing new privacy defaults without migration/backfill planning.
8. **Which proposed quotas should change?** No numeric replacement can be justified without actual use and provider costs. First resolve scope and measure; align 20 MB per-file requests with total byte limits using server-side processing. The 120-image/500 MB Ultra pair needs rendition/storage modeling before approval.
9. **What must precede implementation?** P0 policy decisions and fixes, live schema/usage read-only inventory in an approved environment, external provider contracts, CI validation repair, isolated integration test environment, cost inputs, rollback/backfill plans, and a staged feature-flag rollout.
10. **Safest order?** P0 correctness and payment/privacy policy; P1 trust/privacy/quota authority; P1 asset processing/storage; P2 follows/social/campaign growth; P3 ranking/fraud optimization.

### Implementation-readiness checklist

- [ ] Implement exactly one current session for each account across web, admin/staff and future mobile clients; reject old access and refresh credentials immediately after replacement.
- [ ] Make unified membership expiry authoritative and prove paid feature revocation at expiry.
- [ ] Establish one payment fulfillment authority with signature, replay, idempotency and reconciliation tests.
- [ ] Decide buyer/seller contact release rules and enforce them in the API response, not only the UI.
- [ ] Verify current DB migration ledger/schema and current user/media usage in an approved read-only environment.
- [ ] Repair or replace the missing CI migration-validation script path; record a passing CI run.
- [ ] Define account vs listing quota, originals/variants accounting, retention and purchased capacity policy.
- [ ] Select storage/CDN/video processing providers and calculate costs from measured workload and actual price sheets.
- [ ] Add asset ownership/reservation/cleanup design and test orphan/retry/race/restore cases before enabling new caps.
- [ ] Obtain provider authorization and test vectors for National-ID verification; approve consent, retention and deletion rules.
- [ ] Separate membership, identity, phone, business/professional certification and reputation claims in API and UI.
- [ ] Define geographic visibility and run filter/count inference tests.
- [ ] Add shared rate limits, worker coordination and multi-instance idempotency tests for target deployment topology.
- [ ] Add campaign moderation, verified payment, budget ledger, sponsored labels and deduplicated analytics before accepting ad spend.
- [ ] Validate all changed user journeys in EN/AM/OR/TI, mobile/slow-network, accessibility, security and performance suites.
- [ ] Publish updated source-to-live schema, endpoint, threat and operational runbooks after implementation review.

**Final assessment:** The core platform is extendable, but the proposed advancement is **not implementation-ready as one broad release**. Complete the P0 entitlement, session-policy, payment and contact-authorization work first. Then build and measure the media accounting foundation before committing to allowance values or video. Promotions and recommendation features should follow only after trust, moderation, privacy, payment and event-ledger controls are operational.
