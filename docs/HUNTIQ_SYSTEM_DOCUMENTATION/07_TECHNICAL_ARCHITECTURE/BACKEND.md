# Backend Architecture
> Go / Fiber v2. Source-verified. 2026-12-10.

---

## Stack

| Component | Technology | Version |
|-----------|-----------|---------|
| Language | Go | 1.26.0 |
| HTTP Framework | Fiber v2 | v2.52.16 |
| Database driver | pgx | v5.12.0 |
| JWT | golang-jwt | v5.3.1 |
| WebAuthn | go-webauthn/webauthn | v0.18.2 |
| UUID | google/uuid | v1.6.0 |

---

## Package Structure

```
backend/
├── cmd/
│   ├── api/          ← Main server: main.go, routes.go
│   ├── seed/         ← Data seeder
│   └── admin-recovery/ ← Admin bootstrap + recovery CLI
├── internal/
│   ├── ai/           ← AI service, Python supervisor, tools, types
│   ├── cache/        ← Redis cache wrapper
│   ├── config/       ← Config loader (env vars)
│   ├── database/     ← Migrations, seed loader, DB connection
│   ├── fpa/          ← Financial planning module
│   ├── handler/      ← 33 HTTP handler files
│   ├── middleware/   ← Auth, CSRF, geoblock, rate limit, logger
│   ├── models/       ← 27 Go model files
│   ├── payment/      ← Payment provider interface
│   ├── repository/   ← Data access layer
│   ├── security/     ← JWT, OTP crypto, password, WebAuthn
│   ├── service/      ← 30 business logic service files
│   │   └── geocoding/ ← Local GPS reverse geocoding
│   └── worker/       ← 5 background workers
└── pkg/
    ├── auth/         ← Auth helpers
    ├── constants/    ← Fee constants, setting keys
    ├── dto/          ← Request/response data transfer objects
    ├── errors/       ← Error types
    ├── fees/         ← Fee calculation
    ├── referral/     ← Referral utilities
    ├── response/     ← Standard response helpers
    ├── search/       ← Search text utilities
    └── validations/  ← Input validation (phone, password, email, OTP)
```

---

## Handler Files (33)

| File | Domain |
|------|--------|
| `admin_handler.go` | Core admin: products, users, sellers, analytics |
| `admin_auth_handler.go` | Admin login, passkey, session, reauth |
| `admin_finance_handler.go` | Finance FP&A |
| `admin_financial_handler.go` | Ledger, SMS, compensation |
| `admin_governance_handler.go` | Admin management, permissions |
| `admin_hierarchy_handler.go` | Admin org hierarchy |
| `admin_operations_handler.go` | Jobs, health, failed-jobs |
| `admin_sub_security_handler.go` | Security zones, sessions |
| `ai_handler.go` | Chat, translate, health |
| `attribute_handler.go` | Attribute definitions |
| `auth_handler.go` | User auth (register, login, OTP, refresh) |
| `banner_handler.go` | Hero banners CRUD |
| `buyer_handler.go` | Buyer registration, abuse reports, appeals |
| `category_handler.go` | Category tree, search, aliases |
| `classification_engine_handler.go` | Classification AI |
| `classification_handler.go` | Classification schemes, concepts, relationships |
| `entity_handler.go` | Canonical entity management |
| `fpa_handler.go` | FP&A endpoints |
| `helpers.go` | Shared handler utilities |
| `identity_handler.go` | Fayda/NIDP KYC |
| `location_handler.go` | Location hierarchy, search, reverse geocode |
| `masterdata_handler.go` | Category/location export, status |
| `membership_handler.go` | Membership plans, upgrades, NIDP callback |
| `organization_handler.go` | Organization accounts |
| `payment_handler.go` | Payment checkout, verify, webhook |
| `product_handler.go` | Product CRUD, search, attributes |
| `referral_handler.go` | Referral links, withdrawals, admin |
| `search_handler.go` | Search analytics |
| `seller_handler.go` | Seller dashboard, listings |
| `telebirr_handler.go` | Telebirr orders |
| `transaction_handler.go` | Transaction records |
| `ultra_handler.go` | Ultra workspace management |
| `upload_handler.go` | File upload |
| `wallet_handler.go` | Wallet balance, ledger history |

---

## Service Files (30)

| File | Purpose |
|------|---------|
| `admin_auth_service.go` | WebAuthn, admin sessions |
| `admin_hierarchy_service.go` | Admin org tree |
| `admin_service.go` | Admin operations (review, analytics) |
| `announcement_classifier.go` | Classify announce listings |
| `attribute_service.go` | Category attribute CRUD |
| `auth_service.go` | Registration, login, OTP, JWT |
| `category_hierarchy_service.go` | Category tree operations |
| `classification_category_policy.go` | Category placement rules |
| `classification_engine.go` | Multi-system classification |
| `classification_service.go` | Scheme and concept management |
| `entitlement_service.go` | Tier feature/limit/rate resolution |
| `entity_service.go` | Canonical entity management |
| `fayda_service.go` | Fayda/NIDP integration |
| `fee_service.go` | Fee calculation |
| `fpa_service.go` | Financial planning |
| `ledger_service.go` | Wallet and ledger operations |
| `location_service.go` | Location hierarchy + geocoding |
| `masterdata_service.go` | Seed import, export |
| `membership_service.go` | Membership plans + entitlements |
| `nidp_service.go` | Official NIDP adapter |
| `organization_service.go` | Organization accounts |
| `otp_dual_service.go` | SMS OTP + National ID OTP |
| `payment_service.go` | Unified payment processing |
| `product_service.go` | Listing CRUD, fee calc, tier validation |
| `referral_service.go` | Referral program |
| `referral_token_service.go` | High-entropy referral tokens |
| `seller_service.go` | Seller dashboard data |
| `session_service.go` | Admin session lifecycle |
| `sms_service.go` | SMS delivery management |
| `telebirr_service.go` | Telebirr payment provider |
| `transaction_service.go` | Transaction records |
| `ultra_service.go` | Ultra workspace operations |
| geocoding/`geocoding.go` | GPS reverse geocoding |

---

## Worker Files (5)

| File | Schedule | Function |
|------|----------|---------|
| `expiry_job.go` | Every 1 hour | Expire old listings |
| `commission_confirm_job.go` | Every 1 hour | Confirm pending commissions |
| `cleanup_job.go` | 5 min delay then periodic | Delete unverified users |
| `otp_cleanup_job.go` | Periodic | Delete expired OTPs |
| `job_logger.go` | On job events | Log to `job_execution_log` |

---

## Repository Layer

All DB access goes through repository interfaces. This allows testing with mock implementations (all test files removed per cleanup, but interfaces remain).

Key repositories: `ProductRepo`, `CategoryHierarchyRepo`, `LocationHierarchyRepo`, `UserRepository`, `AdminPasskeyRepo`, `PaymentRepo`, `LedgerRepo`, `ReferralRepository`, `SearchRepo`, `EntitlementRepo`, `OrganizationRepo`

---

## Standard Response Format

**Package:** `pkg/response`

All endpoints return:
```json
{ "success": true,  "data": {...} }
{ "success": true,  "data": [...] }
{ "success": false, "error": "message" }
```

For lists: `{ "success": true, "data": [...], "meta": { "total": N, "page": P, "limit": L } }`

---

## Error Types

**File:** `pkg/errors/errors.go`  
Structured error types: `EntitlementDenied`, `NotFound`, `Forbidden`, etc.  
Frontend error lib: `frontend/src/lib/errors.ts` → `translateError()` with locale support
