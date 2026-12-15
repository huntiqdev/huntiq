# HUNTIQ API Reference
> All endpoints extracted from `backend/cmd/api/routes.go` on 2026-12-10.  
> Base URL: `http://localhost:8080/api` (dev) | Production URL not configured.

---

## Public Endpoints (No Authentication Required)

### Authentication
| Method | Path | Purpose |
|--------|------|---------|
| POST | `/auth/register` | Unified user registration |
| POST | `/auth/login` | Password-based login |
| POST | `/auth/otp/send` | Send OTP to phone |
| POST | `/auth/otp/verify` | Verify OTP code |
| POST | `/auth/otp/login` | OTP-based login |
| POST | `/auth/refresh` | Refresh JWT access token |
| POST | `/auth/logout` | Logout and revoke session |
| POST | `/auth/logout-all` | Revoke all sessions (requires auth) |
| GET | `/auth/me` | Get current user (requires auth) |
| GET | `/auth/capabilities` | Get user capabilities (requires auth) |
| POST | `/auth/capabilities/activate` | Activate a new capability (requires auth) |
| POST | `/auth/forgot-password` | Initiate password recovery |
| POST | `/auth/verify-recovery-otp` | Verify recovery OTP |
| POST | `/auth/reset-password` | Reset password with token |
| POST | `/auth/demand` | Set user demand preference (requires auth) |

### Products / Listings
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/products` | List approved products (paginated, filterable) |
| GET | `/products/:id` | Get single product detail |
| GET | `/products/:id/attributes` | Get product attributes |
| GET | `/products/search` | Full-text product search |
| GET | `/fee-options` | Available listing durations and fee preview |

### Categories
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/categories` | List root categories |
| GET | `/categories/tree` | Full category hierarchy tree |
| GET | `/categories/roots` | Root category nodes |
| GET | `/categories/popular` | Popular categories |
| GET | `/categories/search` | Fuzzy category search |
| GET | `/categories/intent` | AI-driven category intent detection |
| GET | `/categories/resolve` | Resolve category by slug or ID |
| GET | `/categories/catalog` | Paginated category browser |
| GET | `/categories/check-slug` | Check if slug is available |
| GET | `/categories/:id` | Get category details |
| GET | `/categories/:id/children` | Get child categories |
| GET | `/categories/:id/ancestors` | Get ancestor breadcrumbs |
| GET | `/categories/:id/related` | Get related categories |
| GET | `/categories/:id/attributes` | Get category attributes |
| GET | `/categories/:id/aliases` | Get category aliases |
| GET | `/categories/slug/:slug` | Get category by slug |

### Classification Engine
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/classification/schemes` | List all classification systems |
| GET | `/classification/schemes/:code` | Get classification system details |
| GET | `/classification/schemes/:code/roots` | Root nodes of a system |
| GET | `/classification/schemes/:code/tree` | Full tree of a system |
| GET | `/classification/search` | Cross-system category search |
| GET | `/classification/concepts` | List canonical concepts |
| GET | `/classification/concepts/:id` | Get concept detail |
| GET | `/classification/concepts/:id/relationships` | Concept relationships |
| GET | `/classification/placements/:id` | Placement detail |
| GET | `/classification/placements/:id/children` | Placement children |
| GET | `/classification/placements/:id/breadcrumbs` | Placement breadcrumbs |
| GET | `/classification/placements/:id/attributes` | Placement attributes |
| GET | `/classification/relationship-types` | Available relationship types |
| POST | `/classification/classify` | Classify content into category |
| GET | `/classification/classify` | Classification suggestion |

### Locations
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/locations/regions` | List all regions |
| GET | `/locations/zones` | List zones (optionally by region) |
| GET | `/locations/subcities` | List subcities |
| GET | `/locations/woredas` | List woredas |
| GET | `/locations/search` | Search locations by name (old endpoint) |
| GET | `/locations/search-hierarchy` | Fuzzy hierarchy search (recommended) |
| GET | `/locations/tree` | Full location tree |
| GET | `/locations/children` | Children of a location node |
| POST | `/locations/reverse-geocode` | GPS coordinates → location |

### Payment and Membership
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/payments/pricing` | Current tier pricing |
| GET | `/payments/upgrade-requirements` | Requirements for tier upgrade (requires auth) |
| POST | `/payments/checkout` | Initiate payment (requires auth) |
| GET | `/payments/orders/:orderId` | Get payment order status (requires auth) |
| POST | `/payments/verify/:orderId` | Verify payment completion (requires auth) |
| GET | `/membership/plans` | Available membership plans |
| GET | `/membership/upgrades` | User upgrade history (requires auth) |
| POST | `/membership/otp/send` | Send membership upgrade OTP |
| POST | `/membership/otp/verify` | Verify membership upgrade OTP |

### Identity Verification
| Method | Path | Purpose |
|--------|------|---------|
| POST | `/identity/verify` | Submit National ID for verification (requires auth) |
| GET | `/identity/status` | Get identity verification status (requires auth) |
| POST | `/identity/callback` | NIDP webhook callback |
| POST | `/identity/otp/verify` | Verify identity OTP |
| POST | `/identity/reconciliation/verify` | Phone reconciliation verification |

### AI Assistant
| Method | Path | Purpose |
|--------|------|---------|
| POST | `/ai/chat` | AI chat with product recommendations |
| POST | `/ai/translate` | Translate listing content to 4 languages |
| GET | `/ai/health` | AI service health check |

### Buyer Portal
| Method | Path | Purpose |
|--------|------|---------|
| POST | `/buyer/register` | Buyer account registration |
| POST | `/buyer/login` | Buyer login |
| POST | `/buyer/check` | Check buyer status |
| POST | `/buyer/forgot-password` | Buyer password recovery |
| POST | `/buyer/reset-password` | Buyer password reset |

### Other Public
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/public/settings` | All public platform settings |
| GET | `/public/payment-settings` | Payment-specific public settings |
| GET | `/public/promotion` | Active promotion banner |
| GET | `/banners` | Hero banners by type |
| GET | `/attributes` | Attribute definitions |
| POST | `/contact` | Submit contact message |
| POST | `/appeals` | Submit account appeal |
| GET | `/entitlements/me` | Get own entitlements (requires auth) |
| GET | `/wallet` | Get wallet balance (requires auth) |
| GET | `/wallet/ledger` | Get wallet transaction history (requires auth) |
| GET | `/referrals/token-link` | Get referral link (requires auth) |
| GET | `/telebirr/my-orders` | Get own Telebirr orders (requires auth) |
| GET | `/telebirr/orders/:outTradeNo` | Check specific Telebirr order |
| GET | `/organizations/me` | Get own organization (requires auth) |
| GET | `/organizations/me/members` | Get organization members (requires auth) |
| POST | `/organizations/me/members` | Add organization member (requires auth) *(implied)* |
| DELETE | `/organizations/me/members/:memberId` | Remove member (requires auth) |

### Admin Authentication (passkey)
| Method | Path | Purpose |
|--------|------|---------|
| POST | `/admin/login` | Admin password login |
| POST | `/admin/login/verify` | Verify admin login OTP |
| POST | `/admin/logout` | Admin logout |
| POST | `/admin/forgot-password` | Admin password recovery |
| POST | `/admin/reset-password` | Admin password reset |
| POST | `/admin/passkeys/login/begin` | Begin WebAuthn login |
| POST | `/admin/passkeys/login/finish` | Finish WebAuthn login |
| POST | `/admin/passkeys/register/begin` | Begin passkey registration |
| POST | `/admin/passkeys/register/finish` | Finish passkey registration |
| GET | `/admin/passkeys` | List registered passkeys |
| DELETE | `/admin/passkeys/:id` | Revoke passkey |
| POST | `/admin/reauth/begin` | Begin re-authentication |
| POST | `/admin/reauth/finish` | Finish re-authentication |
| POST | `/admin/auth/session/revoke` | Revoke admin session |

---

## Admin Endpoints (Requires Admin Authentication)

### Product Management
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/products` | products |
| GET | `/admin/products/pending` | pending |
| PUT | `/admin/products/:id/review` | pending |
| DELETE | `/admin/products/:id` | products |

### User and Seller Management
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/sellers` | sellers |
| PUT | `/admin/sellers/:id/active` | sellers |
| GET | `/admin/users/:id/tier-history` | premium_users |
| GET | `/admin/premium-users` | premium_users |
| PUT | `/admin/users/:id/seller-tier` | seller_upgrades or buyer_upgrades |
| PUT | `/admin/users/:id/buyer-tier` | seller_upgrades or buyer_upgrades |

### Category Management
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/categories` | categories |
| GET | `/admin/categories/popularity` | category_trends |
| POST | `/admin/categories` | categories |
| PUT | `/admin/categories/:id` | categories |
| DELETE | `/admin/categories/:id` | categories |
| POST | `/admin/categories/:id/aliases` | categories |
| DELETE | `/admin/categories/:id/aliases/:alias_id` | categories |
| GET | `/admin/attributes` | categories |
| POST | `/admin/attributes` | categories |
| DELETE | `/admin/categories/:id/attributes/:attribute_id` | categories |
| GET | `/admin/classification/schemes` | categories |
| GET | `/admin/classification/audit-logs` | categories |
| GET | `/admin/classification/impact-analysis` | categories |
| POST | `/admin/classification/placements/:id` | categories |
| DELETE | `/admin/classification/placements/:id` | categories |
| POST | `/admin/classification/relationships/:id` | categories |
| DELETE | `/admin/classification/relationships/:id` | categories |
| POST | `/admin/classification/attribute-rules/:id` | categories |
| DELETE | `/admin/classification/attribute-rules/:id` | categories |

### Location Management
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/locations` | locations |
| POST | `/admin/locations` | locations |
| PUT | `/admin/locations/:id` | locations |
| DELETE | `/admin/locations/:id` | locations |
| GET | `/admin/location-hierarchy` | locations |
| GET | `/admin/location-hierarchy/:id` | locations |
| POST | `/admin/location-hierarchy` | locations |
| PUT | `/admin/location-hierarchy/:id` | locations |
| DELETE | `/admin/location-hierarchy/:id` | locations |
| POST | `/admin/location-hierarchy/import` | locations |

### Financial
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/transactions` | transactions |
| GET | `/admin/payments/orders` | finance or transactions |
| GET | `/admin/payments/orders/:id` | finance or transactions |
| GET | `/admin/payments/providers` | finance |
| GET | `/admin/profit/summary` | profit |
| GET | `/admin/profit/by-tier` | profit |
| GET | `/admin/profit/monthly` | profit |
| GET | `/admin/profit/weekly` | profit |
| GET | `/admin/profit/annual` | profit |
| GET | `/admin/finance/forecast` | profit or finance |
| GET | `/admin/finance/scenarios` | profit or finance |
| GET | `/admin/finance/tax-rules` | profit or finance |
| GET | `/admin/finance/actuals` | profit or finance |
| GET | `/admin/finance/audit-logs` | profit or finance |
| GET | `/admin/finance/capacity-20m` | profit or finance |
| GET | `/admin/finance/export` | profit or finance |
| GET | `/admin/financial/ledger` | finance or analytics |

### Upgrades and Membership
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/upgrade-requests` | seller_upgrades |
| PUT | `/admin/upgrade-requests/:id/approve` | seller_upgrades |
| PUT | `/admin/upgrade-requests/:id/reject` | seller_upgrades |
| GET | `/admin/buyer-upgrade-requests` | buyer_upgrades |
| PUT | `/admin/buyer-upgrade-requests/:id/approve` | buyer_upgrades |
| PUT | `/admin/buyer-upgrade-requests/:id/reject` | buyer_upgrades |
| GET | `/admin/membership/plans` | premium_users |
| GET | `/admin/membership/upgrades` | premium_users |
| GET | `/admin/membership/identity-sessions` | premium_users |

### Trust, Safety and Compliance
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/trust/reports` | trust_safety |
| GET | `/admin/verification/documents` | seller_verification |
| GET | `/admin/appeals` | appeals |
| GET | `/admin/refunds` | refunds |

### Referrals
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/referral/overview` | referrals |
| GET | `/admin/referral/list` | referrals |
| PUT | `/admin/referral/users/:id/suspend` | referrals or trust_safety |
| PUT | `/admin/referral/users/:id/block` | referrals or trust_safety |
| GET | `/admin/referral/withdrawals` | withdrawals |
| PUT | `/admin/referral/withdrawals/:id/approve` | withdrawals |
| PUT | `/admin/referral/withdrawals/:id/reject` | withdrawals |
| PUT | `/admin/referral/withdrawals/:id/paid` | withdrawals |
| GET | `/admin/referral/policy` | finance or finance:view or referrals |
| PUT | `/admin/referral/policy` | finance:manage or platform_owner |

### Admin Governance
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/admins` | Super/Owner only |
| POST | `/admin/admins` | Super/Owner only |
| DELETE | `/admin/admins/:id` | Super/Owner only |
| GET | `/admin/admins/:id/permissions` | Super/Owner only |
| PUT | `/admin/admins/:id/permissions` | Super/Owner only |
| GET | `/admin/settings` | settings |
| PUT | `/admin/settings` | settings |
| GET | `/admin/settings/log` | settings |
| GET | `/admin/logs` | logs |
| GET | `/admin/otp-logs` | otp_logs |
| GET | `/admin/activity-logs` | logs or otp_logs |

### Operations
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/operations/health` | operations (platform portal) |
| GET | `/admin/operations/jobs` | operations (platform portal) |
| GET | `/admin/operations/failed-jobs` | operations (platform portal) |
| GET | `/admin/system/health` | operations |
| GET | `/admin/masterdata/status` | — |
| GET | `/admin/masterdata/export/categories` | — |
| GET | `/admin/masterdata/export/locations` | — |

### Analytics
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/analytics/overview` | analytics |
| GET | `/admin/analytics/monthly` | analytics |
| GET | `/admin/analytics/heatmap` | analytics |
| GET | `/admin/analytics/gantt` | analytics |
| GET | `/admin/analytics/fee-revenue` | analytics |
| GET | `/admin/search/popular` | analytics |
| GET | `/admin/search/zero-results` | analytics |

### Banner Management
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/banners` | banners |
| POST | `/admin/banners` | banners |
| PUT | `/admin/banners/:id` | banners |
| DELETE | `/admin/banners/:id` | banners |

### Security
| Method | Path | Permission |
|--------|------|-----------|
| GET | `/admin/security/telemetry/me` | — |
| GET | `/admin/security/active-sessions` | trust_safety/logs/security/operations |
| POST | `/admin/security/sessions/:id/revoke` | trust_safety/logs/security |
| GET | `/admin/security/zones` | trust_safety/logs/security |
| POST | `/admin/security/zones/assign` | SecurityAdmin only |
| POST | `/admin/security/zones/revoke` | SecurityAdmin only |

---

## Development-Only Endpoints

Available only when `APP_ENV=development`:

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/dev/otp` | View latest OTP for a phone |
| GET | `/dev/otp/unblock` | Unblock a blocked phone |
| GET | `/dev/otp/decrypt` | Decrypt stored OTP |
