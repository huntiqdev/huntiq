# HUNTIQ Trust, Entitlements, Media, Privacy and Distribution Audit

**Document ID:** AUDIT-TRUST-001  
**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** Source audit updated after the first implementation increment
**Audit date:** 2026-12-17  
**Scope:** Attached “HUNTIQ — Master Implementation Prompt”  
**Source:** Repository source, migrations, routes, frontend and existing verification artifacts

> **Historical snapshot:** This audit records the 2026-12-17 worktree and its verification run. The repository now has migrations through 077; its test-inventory claims below describe the dated snapshot only. Use the [current implementation register](../10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md) and [final audit](FINAL_COMPLETENESS_REPORT.md) for current status.

## Audit limits

This audit traces the checked-in execution paths. It does not connect to PostgreSQL, a payment provider, Fayda/NIDP, or deployed object storage, so it does not claim those runtime systems are configured or that migrations have been applied. Existing `verification/*.json` reports are historical artifacts dated 2026-11-23; they are not fresh test evidence for this audit.

## Existing architecture and reuse points

HUNTIQ is already a Go 1.26 / Fiber v2 API, Next.js 16 / TypeScript frontend, and PostgreSQL migration-based application. The API is composed in `backend/cmd/api/main.go` and routes are registered in `backend/cmd/api/routes.go`. The established handler → service → repository layering, JWT/session middleware, payment adapters, four-language dictionary, hierarchical taxonomy, and 65 additive migrations are the compatibility baseline. The worktree contained one pre-existing untracked file, `ADMIN_CREDENTIALS.md`; it was not opened or changed.

| Capability | Source-traced implementation | Audit classification |
|---|---|---|
| Membership entitlements | `membership_plans` and `membership_entitlements` in migration 053; `EntitlementRepo` and cached `EntitlementService`; `MembershipHandler.GetMyEntitlements`; admin plan/entitlement routes and `frontend/src/app/admin/upgrades/page.tsx` | Implemented for tier features and limits. No account-wide media quota accounting. |
| Membership and payment | `PaymentService.VerifyAndActivatePayment`; payment orders/provider adapters; checkout, webhook, verify and demo-simulation routes | Existing membership fulfillment exists. Demo mode and provider configuration remain runtime-dependent. No capacity-package catalog or verified capacity fulfillment exists. |
| Identity and phone verification | `identity_verification_sessions`, `identity_audit_logs`, National-ID OTP sessions and phone reconciliation in migration 053; `NIDPService`, `NIDPRepo`, `IdentityHandler`, signed callback route, admin review routes, and `TierUpgradeKYCGate.tsx` | Partially implemented. Identity status and paid membership are represented separately. No unified claim/badge model for business, profession, organization and government claims. |
| Fayda/NIDP provider | `OfficialEthiopianNIDPAdapter` and `NIDPService` enforce consent, encrypted FIN session storage, OTP separation, signed callbacks, replay/nonce checks and fail-closed unavailable status. `fayda_service.go` also has a provider stub that returns unavailable. | External dependency / not verified. The adapter currently assumes `/verify/initiate` and a payload contract that has not been established by provider evidence in this repository. Do not represent production integration as working. |
| Image upload and crop | `UploadHandler.UploadImage` validates declared size and leading magic bytes, then writes the original bytes to local `UPLOAD_DIR`; `ImageCropperModal` and listing/profile flows call `/api/upload/image`. Product images are stored by URL in `product_images`. | Implemented but partial. No safe image decode/re-encode, dimension or pixel limit, account ownership registry, aggregate quota, processing reservation, physical-storage ledger or replacement/delete lifecycle. |
| Per-listing image entitlement | `ProductService.CreateForSeller` checks minimum images and calls `maxImagesForTier`; that resolves `max_images` through `EntitlementService` (with settings fallback). | Implemented per listing; it does not meet the requested account-wide active-image and storage limits. |
| Video | `hero_banners` can hold image/video URLs for administrator banners. No user-owned video asset, processing, quota or playback pipeline was found. | Missing for user media; banner video is not equivalent. Requires verified storage/transcoding infrastructure. |
| Social links and email | Product records have a `social_links` JSON field and `custom_url`; user schema includes social-link data. Seller profile update currently handles name, business name, email, phone list and avatar. | Partial, not an account-level portfolio entitlement system. No central URL-safety policy or public-email visibility/verification controls were found. |
| Contact privacy | Initial audit found that `ProductHandler.Get` returned seller phone and precise location. This increment adds public response redaction, owner visibility settings, approved access requests, audit logging and localized profile controls. | Partially implemented. Public phone opt-in can appear on detail; approval-based phone is available through the audited request endpoint. Exact-location redaction covers listing discovery/detail; email privacy, geographic audience controls, messaging and notifications are not implemented. Migration 066 is not applied to a database. |
| Geographic discovery | `location_hierarchy`, location repositories/services and product search filters support normalized location identifiers and localized names. Product records have location and precise location fields. | Discovery is implemented; audience visibility is missing. No server-enforced nationwide/region/city/private visibility policy was found. |
| Promotion | Admin-managed `hero_banners` and public promotion settings are present. Product promotion text/settings are not a paid campaign lifecycle. | Partial for platform banners; missing user campaigns, payment-backed budgets, approval, sponsored labeling and campaign analytics. |
| Following and saved interests | User notifications, seller/buyer/admin notification APIs and order/contact events exist. No follow/subscription or saved-interest relationship and feed fan-out were found. | Missing. |
| Moderation and administration | Existing role/permission middleware, seller verification document review, identity review, abuse reports, appeals, audit logs and admin operation routes are present. | Reuse available; media cleanup, quota adjustment, capacity reconciliation and campaign moderation workflows are absent. |
| Localization | `frontend/src/lib/i18n.ts` provides English, Amharic, Afan Oromo and Tigrinya dictionaries; taxonomy/location data also carry localized values. | Infrastructure implemented. New UI must use these dictionaries; existing components also contain inline strings, so coverage needs validation. |
| Background work and storage | Existing workers cover expiry, unverified-user cleanup, OTP cleanup and commission confirmation. Upload configuration points to local disk; no user-media processing or object-store adapter was found. | Partial. Media processing/cleanup and production storage capability need infrastructure and operations decisions. |
| Tests and verification | `backend/Makefile` exposes `go test ./...`; no checked-in Go `_test.go` files or frontend `*.test.*` / `*.spec.*` files were found in the initial inventory. `frontend/package.json` points `npm test` at `tests/**/*.test.mjs`, but no matching test files were found. | Existing verification JSON is stale relative to this change and cannot validate these requirements. Fresh build/type/lint/docs checks are still required. |

## Dependency map

```mermaid
flowchart TD
    UI[Next.js pages and API client] --> ROUTES[Fiber routes and middleware]
    ROUTES --> ENT[EntitlementService]
    ENT --> ENTDB[membership_plans and membership_entitlements]
    ROUTES --> PRODUCT[ProductHandler and ProductService]
    PRODUCT --> PRODUCTDB[products and product_images]
    ROUTES --> IDENTITY[IdentityHandler and NIDPService]
    IDENTITY --> IDDB[verification_sessions and identity_audit_logs]
    IDENTITY --> PROVIDER[Authorized Fayda or NIDP contract]
    ROUTES --> PAYMENT[PaymentService and provider adapters]
    PAYMENT --> PAYDB[payment_orders and accounting tables]
    ROUTES --> UPLOAD[UploadHandler]
    UPLOAD --> LOCAL[Local UPLOAD_DIR]
    PRODUCT --> CONTACT[No contact policy service found]
    PRODUCT --> VISIBILITY[No geographic audience policy found]
    PROMO[Admin banners only] --> BANNERS[hero_banners]
```

## Security, privacy and compatibility findings

1. Initial audit: public `GET /api/products/:id` selected seller phone and precise location without redaction. Current source now redacts exact location for non-owner/non-admin detail callers; detail exposes the seller phone only for public opt-in, while approval-based access goes through the audited contact-request phone endpoint. Listing results always omit exact coordinates and seller phone. These response rules have unit coverage for the redaction helper; they have not been integration-tested against PostgreSQL.
2. `/api/upload/image` is authenticated, but the uploaded object is not registered against the caller or a content record. Product creation stores client-supplied image URLs. This prevents reliable owner checks, account-wide accounting, atomic replacement and deletion-safe quota release.
3. `detectImageType` checks a short signature only. Upload handling does not decode, resize or re-encode the image, and has no pixel/dimension bound. A quota implementation must not count original upload bytes as the canonical optimized-image allowance without a processing layer.
4. Product updates replace `product_images` rows transactionally, but physical files are not coupled to those rows. Deleting/replacing rows cannot prove that an object was removed from disk. Do not implement quota release from row deletion alone.
5. Existing membership limits are database-backed and central, so extend that authority rather than adding frontend tier tables. However, membership tables express feature/limit values, not usage reservations or purchased capacity.
6. Do not claim Fayda integration is active. The runtime adapter is fail-closed when missing configuration, but the checked-in request path and provider contract have not been authenticated against an official integration specification.
7. Keep the pre-existing single-session/authentication and administrator security gates. No schema migration should rewrite/delete existing user, listing, payment or identity data.

## Database and API impact assessment

Existing relevant objects include `users`, `membership_plans`, `membership_entitlements`, `membership_upgrade_transactions`, `verification_sessions`, `identity_audit_logs`, `identity_verifications`, `product_images`, `products`, `order_requests`, `notifications`, `hero_banners`, `payment_orders`, and audit/payment ledgers. Existing migrations are under `backend/internal/database/migrations/` and run from `backend/internal/database/migrate.go`.

The media requirement needs a new ownership-aware asset/reservation/ledger model and an explicit transition from upload URL to referenced content. The privacy requirement needs owner-managed contact policy and a request/approval state machine, plus response redaction. Geographic visibility needs a separate audience policy enforced in search and detail reads; location IDs alone do not encode private/audience access. Campaigns and following need new domain state and indexes. These are additive migrations; none should be applied to a live database as part of repository editing.

## Implementation sequence proposed after audit

1. **Completed in source:** Close the public contact/precise-location exposure and add owner-controlled phone visibility and access requests. Migration 066 remains unapplied pending deployment validation.
2. Define an additive media asset lifecycle compatible with current upload URLs, then add transactional count/storage reservations and safe replacement/cleanup. Do not advertise proposed capacity limits until operational storage capacity is verified.
3. Add independently modeled verification claims and badges, preserving existing Fayda/NIDP sessions and explicitly leaving provider transport unavailable until its official contract and credentials are supplied.
4. Extend central plan entitlements with configurable media, external-link, video and promotion dimensions; add verified payment fulfillment before selling capacity or campaigns.
5. Add geographic visibility, campaigns, saved interests and notifications only with backend policy enforcement and the existing location taxonomy.
6. Add localized frontend controls/dashboard, admin recovery/moderation tools, migration and operational documentation, then run fresh source checks and integration tests where infrastructure is available.

## External dependencies and unresolved product inputs

- Authorized Fayda/NIDP endpoint specification, credentials, callback signature contract, approved claims and retention policy.
- Verified object storage and media-processing/transcoding infrastructure, plus physical storage and lifecycle limits.
- Approved pricing, validity, refund/cancellation and tax rules for extra capacity and promotions; existing payment providers must be configured and verified in a deployed environment.
- Product policy for contact defaults/eligibility, geographic audience defaults, promotion approval and any verified-organization claims.
- A running PostgreSQL environment and test provider credentials for migration/integration/concurrency validation.

No provider, payment success, storage capacity, migration application or production verification is inferred from source presence alone.

## First implementation increment

The repository now contains the first, deliberately scoped implementation slice:

| Area | Source changes | Current state |
|---|---|---|
| Public listing privacy | `backend/internal/handler/product_privacy.go`, `product_handler.go` | Search/list responses omit exact coordinates, precise hierarchy ID, kebele, specific area and seller phone. Public detail omits exact location and returns phone only under the owner's public policy; approval-based phone is retrieved from the audited endpoint. Detail responses are `private, no-store`. |
| Owner phone controls | `backend/internal/database/migrations/067_contact_privacy_requests.sql`, `backend/internal/repository/contact_privacy_repo.go`, service and handler | Private by default; public opt-in or seven-day approval workflow; verified-requester option; requester and phone-access rate controls; audit records; preference changes revoke active approvals. Migration is additive and has not been applied. |
| Frontend | `frontend/src/components/shared/ContactPrivacyCard.tsx`, `frontend/src/components/public/ContactOwnerButton.tsx`, buyer/seller profiles and four language dictionaries | Owner settings and pending request review are available on both profile types; listing detail offers public phone or request flow. No push notification or messaging workflow is present. |
| Automated checks | `backend/internal/handler/product_privacy_test.go` plus repository checks listed below | Redaction helper tests exist. No live database, migration execution or provider verification was performed. |

The contact request policy is intentionally distinct from existing broker/order requests. It covers phone disclosure only and does not alter existing lead acceptance, email sharing, or off-platform contact rules.

### Source-check evidence (2026-12-17)

| Check | Result |
|---|---|
| `GOCACHE=/tmp/huntiq-go-cache go test ./...` | PASS; handler privacy unit tests run, most packages report no test files |
| `GOCACHE=/tmp/huntiq-go-cache go vet ./...` | PASS |
| `npm run typecheck` | PASS |
| `npm test` | Exit 0, but discovers zero frontend tests/suites |
| Focused ESLint on changed frontend files | PASS with no errors; two existing `<img>` optimization warnings in seller/buyer profile pages |
| `npm run lint` | Exit 0; 134 warnings and no errors across frontend source |
| `validate_docs.py` | PASS; 353 Markdown files across 12 pillars; Mermaid rendering remains not validated |
| Language JSON parse and `git diff --check` | PASS |

These checks validate repository source only. No PostgreSQL migration was applied, and no live API, Fayda/NIDP provider, payment provider, storage, or browser workflow was exercised.

## Remaining master-prompt scope

Account-wide optimized media quotas, storage reservations and asset ownership; safe image processing and video/transcoding; verified Fayda/NIDP provider integration; claim/badge modeling; paid capacity and promotion fulfillment; geographic audience policies; follows/saved interests; campaign moderation/analytics; and operational reconciliation remain unimplemented. Their contracts and infrastructure dependencies recorded above are unresolved. The historical `verification/*.json` files were not regenerated or treated as evidence for this change.
