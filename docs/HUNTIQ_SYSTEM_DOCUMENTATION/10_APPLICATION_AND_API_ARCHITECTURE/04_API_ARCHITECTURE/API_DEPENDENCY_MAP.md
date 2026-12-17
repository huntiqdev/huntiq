# API Dependency Map

**Source:** `backend/cmd/api/routes.go`, `backend/cmd/api/main.go`

## Handler → Service → Repository → Table Dependencies

Every route resolves through the same layer chain. The map below links each handler family to its downstream storage domains.

| Handler | Service Layer | Repository/Storage | Primary Tables |
|---------|---------------|--------------------|---------------|
| `AuthHandler` | `AuthService`, `SessionService` | `UserRepo`, session repos | `users`, `otp_codes`, `user_refresh_tokens` |
| `AdminAuthHandler` | admin auth service | `AdminRepo` | `admin_sessions`, `admin_passkeys`, `admin_auth_attempts`, `admin_auth_challenges`, `admin_reauth_tokens`, `admin_permissions` |
| `ProductHandler` | `ProductService` | `ProductRepo` | `products`, `product_images`, `product_attributes`, `category_hierarchy`, `location_hierarchy` |
| `CategoryHandler` | `CategoryHierarchyService` | `CategoryHierarchyRepo` | `category_hierarchy`, `category_aliases`, `category_redirects`, `taxonomy_audit_logs` |
| `AttributeHandler` | `AttributeService` | `AttributeRepo` | `attribute_definitions`, `category_attributes`, `product_attributes` |
| `ClassificationHandler` | classification service | classification repo | classification engine tables (migrations 042–049, 059–064) |
| `EntityHandler` | entity service | entity repo | universal entity tables (migration 043, canonical entities from 055) |
| `LocationHandler` | location service | location repo | `location_hierarchy`, `locations` |
| `SearchHandler` | search service | `SearchRepo` | `products`, `search_analytics` |
| `AIHandler` | `AIService` (+ `PythonSupervisor`) | `ProductRepo`, `SearchRepo` (via tools) | `products`, `search_analytics` |
| `SellerHandler` | seller services | `SellerRepo`, notification repo | `users`, `order_requests`, `notifications`, `seller_verification_documents`, `refund_requests` |
| `BuyerHandler` | buyer services | buyer repos | `users`, `order_requests`, `abuse_reports`, `account_appeals`, `refund_requests` |
| `TransactionHandler` | transaction service | `TransactionRepo` | `transactions`, `order_requests` |
| `PaymentHandler` | payment service | payment repos | unified payment tables (migration 046), `upgrade_requests`, `buyer_tier_payments` |
| `TelebirrHandler` | Telebirr service | Telebirr repo | payment/Telebirr tables (migration 046) |
| `WalletHandler` | wallet service | wallet/referral repos | wallet ledger tables, referral tables, `referral_commissions`, `referral_withdrawals` |
| `MembershipHandler` | membership service | membership repos | `users`, `upgrade_requests`, invitation tables, NIDP identity tables |
| `IdentityHandler` | identity service | identity repo | NIDP/KYC tables (migration 053) |
| `OrganizationHandler` | organization service | organization repo | organization tables |
| `UltraHandler` | ultra service | ultra repo | ULTRA tables (migrations 052–053) |
| `BannerHandler` | banner service | `BannerRepo` | `hero_banners` |
| `ReferralHandler` | referral service | `ReferralRepo` | referral tables |
| `UploadHandler` | upload logic | filesystem + product image repo | `product_images`, `UPLOAD_DIR` files |
| `AdminHandler` | admin services | `AdminRepo`, `SettingsRepo` | `users`, `products`, `transactions`, `platform_settings`, `settings_change_log`, `admin_logs`, `admin_notifications` |
| `AdminFinancialHandler`/`FPAHandler` | FPA services | `FPARepo` | `financial_*` tables |
| `MasterDataHandler` | master data service | master data repos | seed/master data tables |
| `Middleware` (`MW`) | — | settings/session reads | `platform_settings` (maintenance), `users` (auth) |

## Cross-Handler Dependencies

- Product listing flow touches three handler families: `ProductHandler` (create/update), `AttributeHandler` (attributes), `PaymentHandler`/`SellerHandler` (listing fee gate), then `AdminHandler` (review).
- Membership upgrades coordinate `MembershipHandler`, `PaymentHandler`, `TelebirrHandler` (webhook), and `WalletHandler`.
- AI chat depends on `ClassificationHandler`-adjacent logic conceptually, but technically performs its own classification via the Python engine and reuses `ProductRepo`/`SearchRepo` directly through `ProductSearchTool`/`TrendTool`.

## External Process Dependency

`AIHandler` → `AIService` → `PythonSupervisor` → Python subprocess → Google Gemini API. If the Python subprocess dies, AI endpoints fail (health excepted) until the Go process restarts — there is no automatic restart loop.
