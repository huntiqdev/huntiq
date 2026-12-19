# Implementation Status Register

**Review date:** 2026-12-19
**Source:** Current worktree source, route registrations, migration files through 078, test files, and related audit reports.
**Boundary:** No live database, production deployment, provider account, or production administrator roster was inspected.

Use the status vocabulary in the [reader guide](../../00_DOCUMENTATION_README.md). A feature may have source code but remain only partial or unverified as an end-to-end business capability.

| Capability | Status | Source evidence | Verification evidence and limitations |
|---|---|---|---|
| Registration, password login, account recovery | `PARTIALLY_IMPLEMENTED` | `internal/handler/auth_handler.go`, `internal/service/auth_service.go`, auth routes | Source and tests cover portions; email delivery and all recovery paths are not verified end to end. |
| OTP generation, verification, session revocation | `PARTIALLY_IMPLEMENTED` | OTP/SMS/session services; migrations 023, 045, 068 | Legacy and dual OTP paths coexist; live SMS delivery and deployed migration state are unverified. |
| Admin passkeys and restricted enrollment | `PARTIALLY_IMPLEMENTED` | `admin_auth_service.go`, `admin_auth_handler.go`, admin middleware; migrations 007, 072 | Unit tests exist; production rollout, browser ceremonies, and recovery are not verified. |
| Global last-login-wins session authority | `PARTIALLY_IMPLEMENTED` | `session_service.go`, middleware; migration 068 | Source-level tests exist; PostgreSQL-backed concurrency and deployment behavior are unverified. |
| User profile and contact privacy | `PARTIALLY_IMPLEMENTED` | Membership/contact privacy services, API routes, frontend contact control; migration 067 | Current migration and public response behavior need PostgreSQL/browser verification; no general messaging system. |
| Product listings and listing administration | `PARTIALLY_IMPLEMENTED` | Product/seller/admin handlers, frontend forms, migrations 027 and 051 | Core routes exist; listing fee, moderation, media, and production workflow coverage are incomplete or unverified. |
| Rental, service, job, and announcement listing | `PARTIALLY_IMPLEMENTED` | Shared product/classification model and category data | Category existence does not establish specialized lease, hiring, gig, or service-fulfillment workflows. |
| Search and classification | `PARTIALLY_IMPLEMENTED` | Product/category/classification handlers and migrations 039–064 | Seed/live data completeness, relevance, and performance have no production measurement. |
| City-first locations and geographic scope | `PARTIALLY_IMPLEMENTED` | Location services; migrations 020, 069, 070; admin scope handlers | Recent source changes and tests exist; migration application, coordinate coverage, and every scoped query remain unverified. |
| Buyer/seller enquiries and broker tracking | `PARTIALLY_IMPLEMENTED` | Buyer/seller handlers, `order_requests`, migration 022 | Enquiry and declared outcomes do not prove a transaction, payment, escrow, or payout. |
| Membership tiers and entitlements | `PARTIALLY_IMPLEMENTED` | Membership/identity/payment services; expiry-aware tier reads in `entitlement_repo.go`, `user_repo.go`, `seller_repo.go`, membership/payment repositories; expiry worker | Expired tiers now resolve to Normal in source entitlement, quota, and upgrade reads, and the worker clears unified and legacy tier columns. No fresh Go checks or PostgreSQL-backed expiry/renewal verification were run; genuine paid activation still depends on independently verified payment. |
| Development payment simulator | `IMPLEMENTED` within development/test boundary | Demo adapter, simulator service/routes, migration 074 | Test decisions move no money; runtime test-database and allowlist isolation must be verified per environment. |
| Manual payment-reference investigation | `PARTIALLY_IMPLEMENTED` | Payment verification service and migration 076 | User reference remains an unverified claim; independent evidence is reviewed outside a provider connector; PostgreSQL rollout unverified. |
| Telebirr production payments | `BLOCKED` | Adapter/provider boundary in `internal/payment/telebirr_adapter.go` | Adapter fails closed pending official merchant flow, credentials, callbacks, and end-to-end verification. No live payment is supported. |
| CBE payments | `BLOCKED` | `internal/payment/cbe_adapter.go` | Explicit pending adapter; no official merchant API agreement or live integration verified. |
| AfroMessage SMS | `PARTIALLY_IMPLEMENTED` | `internal/service/sms_service.go`, config and migration 075 | Adapter sends provider requests when configured; merchant account, external connectivity, delivery, and production credentials are unverified. |
| Fayda/NIDP identity | `PARTIALLY_IMPLEMENTED` | Identity services/handlers and callback routes | Provider-facing scaffolding and review flows exist; official provider access and end-to-end verification are unverified. |
| Referrals and wallet records | `PARTIALLY_IMPLEMENTED` | Referral/wallet handlers and migrations 028/046 | Source exists; reward correctness under concurrency and money payout are not established. |
| Finance, refunds, transaction records | `PARTIALLY_IMPLEMENTED` | FPA/admin/payment services; migrations 016, 029, 033, 046, 073, 076 | Not a complete ledger or settlement system. A refund status/reference does not prove provider refund execution. |
| Six admin consoles and Finance workspace | `PARTIALLY_IMPLEMENTED` | `frontend/src/app/*console`, `/admin`, admin API and permissions | One UI/auth system. Role inventory, live assignment, full regional operation coverage, and rollout remain unverified. |
| High-risk admin approval records | `PARTIALLY_IMPLEMENTED` | Approval service/handler/repository; migration 073; `/admin/approvals` | Refund processing consumes its bound approval; many other high-risk operations are not wired to consume approvals. |
| Central task assignment and automation center | `NOT_IMPLEMENTED` | No central task/SLA/automation control service found | Individual queues/pages do not establish a common assignment or automation engine. |
| Moderation and account appeals | `PARTIALLY_IMPLEMENTED` | Admin handlers/routes and migrations 002, 003, 032 | Several decisions exist; full case lifecycle, staffing, and audit coverage are not verified. |
| AI assistant and classification | `PARTIALLY_IMPLEMENTED` | `internal/ai/`, `backend/ai/`, AI handler | Provider key, runtime behavior, safety evaluation, and availability were not verified. |
| LinkedIn login/import | `NOT_IMPLEMENTED` | No LinkedIn OAuth route/client flow found | Social/profile fields do not constitute provider integration. |
| Email, push, and in-platform messaging delivery | `UNVERIFIED` / `NOT_IMPLEMENTED` by channel | Notification records and interfaces exist; no complete delivery/chat path established | Persisted notification records do not prove delivery; WebSocket messaging is absent. |
| Backups, production metrics, traces, alerting, and load capacity | `UNVERIFIED` or `NOT_IMPLEMENTED` as operational capability | Documentation and some health/logging code exist | No restore exercise, deployed telemetry pipeline, or load-test result was available. |

## Interpretations

- `IMPLEMENTED` is deliberately narrow and is used only for the isolated development simulator behavior, not for live payments.
- A migration file proves intended schema change, not applied database state.
- A registered route proves registration, not successful business execution.
- A provider adapter or credential field proves neither merchant access nor production integration.
- Approved future designs remain distinct from the current status in the [functional requirements](../../01_BUSINESS_AND_PRODUCT_ARCHITECTURE/04_BUSINESS_REQUIREMENTS.md) and [business rules](../../01_BUSINESS_AND_PRODUCT_ARCHITECTURE/05_BUSINESS_RULES_AND_CONSTRAINTS.md).
