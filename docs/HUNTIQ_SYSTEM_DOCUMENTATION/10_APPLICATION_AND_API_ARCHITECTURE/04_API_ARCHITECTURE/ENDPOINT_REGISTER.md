# Endpoint Register

**Source:** `backend/cmd/api/routes.go`

This register summarizes every route family registered in `routes.go`. Counts are approximate families/paths; the authoritative list is the source file.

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
| GET | `/api/locations/regions|zones|subcities|woredas|tree|children|search|search-hierarchy` | `LocationHandler` |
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
| POST | `/api/membership/otp/send|verify` | `PaymentHandler` |
| GET | `/api/wallet`, `/api/wallet/ledger` | `WalletHandler` |
| GET | `/api/referrals/token-link`, POST `/api/referrals/click` | `WalletHandler` |
| POST | `/api/telebirr/webhook`, `/api/telebirr/orders` | `TelebirrHandler` |
| GET | `/api/telebirr/orders/:outTradeNo`, `/api/telebirr/my-orders` | `TelebirrHandler` |
| POST | `/api/upload/image`, `/api/upload/image-url` | `UploadHandler`, `handlers.UploadImage` |
| POST | `/api/transactions` | `TransactionHandler.Create` |

## Admin Routes (RequireAuth + role "admin", most gated by permission)

Account/me/password; device register/list/revoke; products pending/list/review/delete; sellers list/active; locations CRUD + hierarchy CRUD + import + test-geocode; analytics overview/heatmap/monthly/gantt/fee-revenue; transactions list/status; profit summary/by-tier/monthly/weekly/annual; finance forecast/scenarios/capacity-20m/tax-rules/actuals/audit-logs/assumptions(put/reset)/export; fee-payments pending/verify/reject; settings get/put/with-reason/log; user warn/ban; system health + repair; notifications; categories + category-hierarchy CRUD/stats; plus console-scoped routes registered further in `routes.go` (trust-safety, verification, appeals, refunds, operations pages' backing endpoints).

## Dev-Only Routes

`GET /api/dev/otp`, `GET /api/dev/otp/unblock`, `GET /api/dev/otp/decrypt` — registered only when `Config.DevMode` is true.
