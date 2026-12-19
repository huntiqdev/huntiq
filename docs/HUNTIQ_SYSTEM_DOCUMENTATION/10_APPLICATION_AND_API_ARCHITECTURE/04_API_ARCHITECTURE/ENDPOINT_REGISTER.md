# Endpoint Register

**Source:** `backend/cmd/api/routes.go` and referenced route-registration methods. Reviewed 2026-12-19. Conditional routes and inherited group middleware are called out where relevant.

This register summarizes the route families and important endpoints found in source. It is not a generated exhaustive OpenAPI contract. The authoritative method, path, middleware, and conditional registration are the source files. A route name does not establish provider availability or successful workflow execution.

## Public Catalog Routes

| Method | Path | Handler |
|--------|------|---------|
| GET | `/api/products` | `ProductHandler.List` |
| GET | `/api/products/search` | `ProductHandler.List` |
| GET | `/api/products/:id` | `ProductHandler.Get` |
| GET | `/api/fee-options` | `ProductHandler.FeeOptions` |
| GET | `/api/categories` | `ProductHandler.ListCategories` |
| GET | `/api/categories/roots` | `CategoryHandler.GetRoots` |
| GET | `/api/categories/tree` | `CategoryHandler.GetCategoryTree` |
| GET | `/api/categories/search` | `CategoryHandler.SearchCategories` |
| GET | `/api/categories/catalog` | `CategoryHandler.BrowseCatalog` |
| GET | `/api/categories/resolve` | `CategoryHandler.ResolveCategory` |
| GET | `/api/categories/intent` | `CategoryHandler.ResolveCategoryIntent` |
| GET | `/api/categories/popular` | `ProductHandler.PopularCategories` |
| GET | `/api/categories/check-slug` | `CategoryHandler.CheckSlug` |
| GET | `/api/categories/slug/:slug` | `CategoryHandler.GetCategoryBySlug` |
| GET | `/api/categories/:id` (+ aliases/children/related/ancestors/attributes) | `CategoryHandler`, `AttributeHandler` |
| GET | `/api/classification/*` (classify, schemes, placements, concepts, relationships, search) | `ClassificationHandler` |
| — | Universal entity routes registered via `EntityHandler.RegisterRoutes(api)` | `EntityHandler` |
| GET | `/api/attributes` | `AttributeHandler.ListAttributeDefinitions` |
| GET | `/api/products/:id/attributes` | `AttributeHandler.GetProductAttributes` |
| GET | `/api/locations/cities?q=&lang=&limit=` | `LocationHandler.SearchCities` — active canonical city autocomplete; bounded response |
| GET | `/api/locations/regions|zones|subcities|woredas|tree|children|search|search-hierarchy` | `LocationHandler` — legacy cascades retained; city-first selection uses canonical hierarchy |
| POST | `/api/locations/reverse-geocode` | `LocationHandler.ReverseGeocode` |
| GET | `/api/banners` | `BannerHandler.ListPublic` |
| GET | `/api/public/payment-settings`, `/api/public/settings`, `/api/public/promotion` | `AdminHandler` |
| POST | `/api/reports` | `BuyerHandler.CreateAbuseReport` |
| POST | `/api/appeals` | `BuyerHandler.CreateAccountAppeal` |
| POST | `/api/contact` | `BuyerHandler.SubmitContactMessage` |
| POST | `/api/orders` | `SellerHandler.CreateOrder` |

## AI Routes

| Method | Path | Handler | Limiter |
|--------|------|---------|---------|
| POST | `/api/ai/chat` | `AIHandler.Chat` | 30/min/IP |
| POST | `/api/ai/translate` | `AIHandler.Translate` | 30/min/IP |
| GET | `/api/ai/health` | `AIHandler.Health` | none |

## Auth, Identity, Membership, ULTRA, Organizations

| Method | Path | Handler |
|--------|------|---------|
| POST | `/api/auth/otp/send|verify|login` | `AuthHandler` |
| POST | `/api/auth/register|login|refresh|logout|logout-all|forgot-password|verify-recovery-otp|reset-password` | `AuthHandler` |
| GET | `/api/auth/me`, `/api/auth/capabilities` | `AuthHandler` |
| POST | `/api/auth/capabilities/activate`, `/api/auth/demand` | `AuthHandler` |
| PUT | `/api/auth/change-password` | `AuthHandler.SellerChangePassword` |
| POST | `/api/identity/verify`, GET `/api/identity/status` | `IdentityHandler` |
| POST | `/api/identity/callback|otp/verify|reconciliation/verify` | `MembershipHandler` |
| GET | `/api/membership/plans`, `/api/membership/upgrades` | `MembershipHandler` |
| POST | `/api/membership/upgrades`, `/api/membership/upgrades/:uid/cancel` | `MembershipHandler` |
| GET | `/api/entitlements/me` | `MembershipHandler` |
| PUT | `/api/profile/display-name`, `/api/membership/badge-visibility` | `MembershipHandler` |
| GET/PUT | `/api/contact-preferences` | `ContactPrivacyHandler` — authenticated owner settings |
| POST | `/api/contact-requests` | `ContactPrivacyHandler.RequestPhone` — authenticated, rate limited |
| GET | `/api/contact-requests/incoming|mine` | `ContactPrivacyHandler` — authenticated request lists |
| PUT | `/api/contact-requests/:id/decision` | `ContactPrivacyHandler.Resolve` — authenticated, rate limited, owner scoped |
| GET | `/api/contact-requests/:id/phone` | `ContactPrivacyHandler.Phone` — authenticated, rate limited, audited, no-store |
| ULTRA | `/api/ultra/workspaces` CRUD + domains, staff, api-keys, webhooks, payment-requests, delivery-integrations, crm, automations, audit-logs | `UltraHandler` |
| Orgs | `/api/organizations` register/me/members CRUD | `OrganizationHandler` |

## Legacy Portal Auth Routes

| Method | Path |
|--------|------|
| POST | `/api/seller/register|login|check|forgot-password|reset-password` |
| POST | `/api/buyer/register|login|check|forgot-password|reset-password` |
| POST | `/api/admin/login`, `/api/admin/login/verify`, `/api/admin/forgot-password`, `/api/admin/reset-password` |

## Passkey and Admin Session Routes

| Method | Path |
|--------|------|
| POST | `/api/admin/passkeys/login/begin|finish` and `/api/admin/auth/passkey/login/begin|verify` |
| POST | `/api/admin/passkeys/register/begin|finish` and `/api/admin/auth/passkey/register/begin|verify` |
| GET/DELETE | `/api/admin/passkeys`, `/api/admin/passkeys/:id` (and `/api/admin/auth/passkey/*` aliases) |
| POST | `/api/admin/reauth/begin|finish`, `/api/admin/auth/reauth` |
| POST | `/api/admin/logout`, `/api/admin/auth/session/revoke` |

## Seller Routes (RequireAuth + role "seller")

`GET /stats`, `GET /fee-preview`, `GET /upload-eligibility`, `GET|POST /products`, `PUT /products/:id`, `PUT /products/:id/availability`, `DELETE /products/:id`, `GET /products/detailed`, `POST /products/:id/attributes`, tier-gated (`RequireSellerTier("gold")`) `GET /transactions`, `GET|PUT /orders`, profile/preference/password updates, `POST /listing-fee`, `GET|POST /upgrade-tier`, notifications, referral stats/commissions/accept/balance/withdraw/withdrawals, verification documents, refunds.

## Buyer Routes (RequireAuth + role "buyer")

`POST /upgrade-tier`, `GET /upgrade-tier`, profile/password updates, orders (+cancel), notifications, referral mirrors of seller routes, `POST /refunds`.

## Payment, Wallet, Telebirr Routes

| Method | Path | Handler |
|--------|------|---------|
| GET | `/api/payments/pricing`, `/api/payments/upgrade-requirements` | `PaymentHandler` |
| POST | `/api/payments/checkout`, `/api/payments/verify/:orderId`, `/api/payments/demo/simulate`, `/api/payments/webhook/:provider` | `PaymentHandler` |
| GET | `/api/payments/orders/:orderId` | `PaymentHandler` |
| POST, GET | `/api/payments/orders/:orderId/verification-reference` | `PaymentHandler` — authenticated owner submits or reads an unverified reference claim |
| POST | `/api/membership/otp/send|verify` | `PaymentHandler` |
| GET | `/api/wallet`, `/api/wallet/ledger` | `WalletHandler` |
| GET | `/api/referrals/token-link`, POST `/api/referrals/click` | `WalletHandler` |
| POST | `/api/telebirr/webhook`, `/api/telebirr/orders` | `TelebirrHandler` |
| GET | `/api/telebirr/orders/:outTradeNo`, `/api/telebirr/my-orders` | `TelebirrHandler` |
| POST | `/api/upload/image`, `/api/upload/image-url` | `UploadHandler`, `handlers.UploadImage` |
| POST | `/api/transactions` | `TransactionHandler.Create` |

## Admin Routes (RequireAuth + role "admin", most gated by permission)

Account/me/password; device register/list/revoke; products pending/list/review/delete; sellers list/active; locations CRUD + hierarchy CRUD + import + test-geocode; analytics overview/heatmap/monthly/gantt/fee-revenue; transactions list/status; profit summary/by-tier/monthly/weekly/annual; finance forecast/scenarios/capacity-20m/tax-rules/actuals/audit-logs/assumptions(put/reset)/export; fee-payments pending/verify/reject; payment exception cases (`GET /payments/verification-cases`, evidence record, independent decision) gated by `finance.payment.investigate` and `finance.payment.verify`; settings get/put/with-reason/log; user warn/ban; system health + repair; notifications; categories + category-hierarchy CRUD/stats; plus console-scoped routes registered further in `routes.go` (trust-safety, verification, appeals, refunds, operations pages' backing endpoints).

## Dev-Only Routes

Development-only routes are under `/api/admin/development/otp*` and `/api/admin/development/payments*`. They register only when the matching development mode and feature flag are enabled. The admin route group enforces an authenticated passkey session and scope; handlers/services additionally check isolated test-database state, allowlisted test accounts, and the specific `development.otp.generate` or `development.payment.approve` permission. These are not production OTP inspection or payment verification APIs.


## Current admin approval and payment investigation routes

The following routes are part of the current worktree and inherit the `/api/admin` group checks: authenticated admin, passkey session, admin scope/geographic authorization, plus the listed permission.

| Method | Path | Additional permission | Effect |
|---|---|---|---|
| GET | `/api/admin/approval-policies` | `admin.approvals.view` or `admin.approvals.request` | Reads server-side action policies. |
| GET | `/api/admin/approvals` | `admin.approvals.view` or `admin.approvals.request` | Lists visible approval requests. |
| POST | `/api/admin/approvals` | `admin.approvals.request` | Creates an approval record with action, target, reason, and evidence references. |
| POST | `/api/admin/approvals/:id/decisions` | `admin.approvals.decide` | Records an approver decision; requester self-approval is rejected by service/database safeguards. |
| GET | `/api/admin/payments/verification-cases` | `finance.payment.investigate` or `finance.payment.verify` | Lists payment-reference investigation cases. |
| POST | `/api/admin/payments/verification-cases/:caseID/evidence` | `finance.payment.investigate` | Records investigation evidence. |
| POST | `/api/admin/payments/verification-cases/:caseID/decision` | `finance.payment.verify` | Records a separate review decision. |

Approval records are authorization evidence only. Only a domain handler that validates and consumes the exact approval can execute its target operation. The payment investigation case does not automatically query a provider.
