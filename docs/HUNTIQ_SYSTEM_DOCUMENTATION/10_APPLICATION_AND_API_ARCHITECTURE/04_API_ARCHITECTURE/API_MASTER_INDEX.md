# API Master Index

**Source:** `backend/cmd/api/routes.go` and route-registration methods; reviewed 2026-12-19. No fixed route total is maintained.

## API Topology

All endpoints live under the single `/api` prefix on the Go Fiber server. There is exactly one API surface; no separate public/private hostnames.

## Top-Level Route Families

| Family | Prefix | Auth | Route Group Source |
|--------|--------|------|--------------------|
| Products and search | `/api/products`, `/api/products/search`, `/api/products/:id` | Public (OptionalAuth) | `ProductHandler` |
| Categories | `/api/categories/*` | Public | `ProductHandler`, `CategoryHandler` |
| Classification | `/api/classification/*` | Public | `ClassificationHandler` |
| Universal entity | registered by `EntityHandler.RegisterRoutes(api)` | Public | `EntityHandler` |
| Locations | `/api/locations/*` | Public | `LocationHandler` |
| Attributes | `/api/attributes`, `/api/products/:id/attributes` | Public | `AttributeHandler` |
| Auth | `/api/auth/*` | Mixed (login public; `/me`, `/logout-all` require auth) | `AuthHandler` |
| Legacy portal auth | `/api/seller/*`, `/api/buyer/*`, `/api/admin/login*` auth paths | Public + rate limited | `AuthHandler` |
| Identity (NIDP) | `/api/identity/*` | RequireAuth (callback exempt) | `IdentityHandler`, `MembershipHandler` |
| Membership | `/api/membership/*`, `/api/entitlements/me`, `/api/profile/display-name` | Mixed | `MembershipHandler` |
| Organizations | `/api/organizations/*` | RequireAuth | `OrganizationHandler` |
| ULTRA | `/api/ultra/workspaces/*` | RequireAuth | `UltraHandler` |
| Seller | `/api/seller/*` | RequireAuth + role "seller" | `SellerHandler`, `ProductHandler`, `AttributeHandler`, `ReferralHandler` |
| Buyer | `/api/buyer/*` | RequireAuth + role "buyer" | `BuyerHandler`, `ReferralHandler` |
| Admin | `/api/admin/*` | RequireAuth + role "admin" (+ permission gates) | `AdminHandler`, `AdminAuthHandler`, `CategoryHandler`, `LocationHandler`, `TransactionHandler`, `FPAHandler` |
| Payments | `/api/payments/*` | Mixed | `PaymentHandler` |
| Telebirr | `/api/telebirr/*` | Mixed | `TelebirrHandler` |
| Wallet and referrals | `/api/wallet`, `/api/wallet/ledger`, `/api/referrals/*` | RequireAuth | `WalletHandler` |
| Transactions | `/api/transactions` | RequireAuth + role "seller" | `TransactionHandler` |
| Orders | `/api/orders` | Public limiter + OptionalAuth | `SellerHandler` |
| Uploads | `/api/upload/*` | RequireAuth + upload limiter | `UploadHandler` |
| AI | `/api/ai/chat`, `/api/ai/translate`, `/api/ai/health` | Optional/none | `AIHandler` |
| Public misc | `/api/banners`, `/api/public/*`, `/api/fee-options`, `/api/reports`, `/api/appeals`, `/api/contact` | Public | `BannerHandler`, `AdminHandler`, `ProductHandler`, `BuyerHandler` |
| Dev-only admin tools | `/api/admin/development/otp*`, `/api/admin/development/payments*` | Conditionally registered by development flags; admin passkey session, test database/account, and permission gates | `AuthHandler`, `PaymentHandler` |

## Cross-References

- Full endpoint table: `ENDPOINT_REGISTER.md` in this directory
- Auth scheme details: `API_AUTHENTICATION.md`
- Rate limits: `API_RATE_LIMITS.md`
- Payload contracts: `REQUEST_AND_RESPONSE_SCHEMAS.md`
- Error contracts: `API_ERROR_CONTRACTS.md`


Payment provider paths are not evidence of a working production provider. The current Telebirr and CBE adapters fail closed; the development simulator is explicitly test-only. See the payment status register and endpoint register.
