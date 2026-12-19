# DOC-RECON-002 | Repository Reconnaissance Report

**Document ID:** DOC-RECON-002  
**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Domain:** Final System Audit  
**Version:** 2.0  
**Status:** HISTORICAL SNAPSHOT — not current status  
**Investigation Date:** 2026-12-10  
**Implementation Status:** Archived snapshot; use the current status register and final audit for present-day claims.

---

## 1. Purpose

> This report preserves a dated reconnaissance snapshot. Its route, migration, table, provider, and feature-status claims were accurate only to the extent verified on 2026-12-10 and must not be reused as current facts. As of the 2026-12-19 documentation checkpoint, the highest checked-in migration file is 078; live database state remains unverified.


This report preserves the repository findings recorded on 2026-12-10. Its metrics and feature statements below are historical and must not be treated as current implementation facts. See the [implementation status register](../10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md) and current source traceability report for the current repository posture.

---

## 2. Repository Overview

| Metric | Count | Source |
|--------|-------|--------|
| Go source files | 204 | `find backend -name "*.go"` |
| TypeScript/TSX files | 206 | `find frontend/src -name "*.ts" -o -name "*.tsx"` |
| SQL migration files | 65 | `ls backend/internal/database/migrations/` |
| JSON language files | 4 | en, am, or, ti |
| Backend handler files | 33 | `ls backend/internal/handler/` |
| Backend service files | 30 | `ls backend/internal/service/` |
| Repository files | 42 | `ls backend/internal/repository/` |
| Background worker files | 5 | `ls backend/internal/worker/` |
| API route registrations | ~394 | `backend/cmd/api/routes.go` (680 lines) |
| Frontend pages | 78 | `find frontend/src/app -name "page.tsx"` |
| Frontend components | 67 | `find frontend/src/components -name "*.tsx"` |
| Frontend API client files | 14 | `frontend/src/lib/api/` |
| DB tables | 61 | `information_schema.tables` |
| DB views | 22 | `information_schema.views` |
| DB triggers | 20 | `information_schema.triggers` |
| DB functions (business) | ~15 | migrations |

---

## 3. Technology Inventory (ACTIVE unless noted)

### Backend
| Technology | Version | Status | Source |
|-----------|---------|--------|--------|
| Go | 1.26.0 | ACTIVE | `backend/go.mod` |
| Fiber v2 | v2.52.16 | ACTIVE | `backend/go.mod` |
| pgx (PostgreSQL driver) | v5.12.0 | ACTIVE | `backend/go.mod` |
| golang-jwt/jwt | v5.3.1 | ACTIVE | `backend/go.mod` |
| go-webauthn/webauthn | v0.18.2 | ACTIVE | `backend/go.mod` |
| google/uuid | v1.6.0 | ACTIVE | `backend/go.mod` |
| joho/godotenv | v1.5.1 | ACTIVE | `backend/go.mod` |
| redis/go-redis | v9.23.0 | PARTIALLY_USED | `backend/go.mod` — cache wrapper exists but optional |
| golang.org/x/crypto | v0.58.0 | ACTIVE | bcrypt password hashing |
| golang.org/x/sync | v0.24.0 | ACTIVE | singleflight in settings cache |

### Frontend
| Technology | Version | Status | Source |
|-----------|---------|--------|--------|
| Next.js | 16.4.6 | ACTIVE | `frontend/package.json` |
| React | 19.3.1 | ACTIVE | `frontend/package.json` |
| TypeScript | 5.7.2 | ACTIVE | `frontend/package.json` |
| Tailwind CSS | 3.4.19 | ACTIVE | `frontend/package.json` |
| lucide-react | 1.61.0 | ACTIVE | Only icon library used |
| ESLint | 9.39.5 | ACTIVE | Dev — linting |
| PostCSS | 8.4.49 | ACTIVE | Dev — Tailwind processing |

### Database
| Technology | Version | Status | Source |
|-----------|---------|--------|--------|
| PostgreSQL | (live, not checked) | ACTIVE | pgx connection |
| pg_trgm | — | ACTIVE | `001_schema.sql` |
| btree_gist | — | ACTIVE | `001_schema.sql` |
| unaccent | — | ACTIVE | `001_schema.sql` |
| uuid-ossp | — | ACTIVE | `001_schema.sql` |
| ltree | — | ACTIVE | `001_schema.sql` |

### External Services
| Service | Status | Notes |
|---------|--------|-------|
| Telebirr (payment) | PARTIALLY_IMPLEMENTED | Built, configured, `payment_operating_mode=demo` |
| Fayda/NIDP (KYC) | PARTIALLY_IMPLEMENTED | Built, `nidp_provider_mode=unavailable` |
| Google Gemini AI | Integration code present; provider/runtime availability unverified | Model selected through Go configuration and passed to Python; no successful production call established |
| SMS provider | PARTIALLY_IMPLEMENTED | SMSManager exists, provider config in DB |
| Redis | INSTALLED_UNUSED | Optional, not required for operation |
| CBE payment | NOT_IMPLEMENTED | Webhook exempt path only, no service |
| Chapa payment | NOT_IMPLEMENTED | Webhook exempt path only, no service |
| LinkedIn OAuth | NOT_IMPLEMENTED | Confirmed absent — social link field only |
| WebSocket | NOT_IMPLEMENTED | Confirmed absent from entire backend |

---

## 4. Application Startup Sequence

**Entry point:** `backend/cmd/api/main.go`

```
1. godotenv.Load() — three path candidates
2. config.Load() — env validation, fatal if required vars missing
3. security.NewOTPCrypto(OTPEncryptKey) — AES-256-GCM key init
4. database.NewPool(cfg) — pgx pool
5. database.AutoMigrateAndSeed(ctx, db) — always runs on startup, 2-min timeout
6. search.LoadSearchConfig() — synonym/keyword JSON
7. Background workers start (4 goroutines with WaitGroup)
8. 28 repositories instantiated
9. 20+ services instantiated with dependency injection
10. In-memory isActive cache (10k entries, 10s TTL, 5-min GC)
11. WebAuthn manager initialized (rpID from FRONTEND_URL hostname)
12. Admin auth service wired with WebAuthn + session management
13. Middleware container assembled with all checkers injected
14. Redis cache (optional)
15. 22+ handlers instantiated
16. AI: Python supervisor started, AIService wired
17. Fiber app configured (22MB body limit, trusted proxy check)
18. Global middleware: CorrelationID → RequestLogger → Security headers → CORS
19. Routes registered
20. Listen on 127.0.0.1:PORT (dev) or :PORT (prod)
21. Graceful shutdown: SIGINT/SIGTERM → cancel workers → shutdown Fiber
```

---

## 5. Authentication Architecture

### Marketplace Users (JWT bound to PostgreSQL session authority)
- **Global last-login-wins session authority added 2026-12-17:** one active session row per account in PostgreSQL `user_auth_sessions`; this covers marketplace and admin accounts.
- Access token: 15 minutes (JWT HS256) and includes a session binding that must match the active PostgreSQL row on protected requests.
- Refresh token: 256-bit random value, SHA-256 hash in `user_refresh_tokens`, bound to the active session; absolute session expiry is 7 days.
- Refresh rotation is transactional and checks the active session under lock. The former 10-second grace that returned a consumed refresh token was removed.
- Cookies: `huntiq_session` (HttpOnly), `hm_token` (backward compatibility), `huntiq_refresh` (HttpOnly), `huntiq_csrf` (JS-readable, used for X-CSRF-Token header).
- **Verification status:** migration and service tests are added but were not executed here; PostgreSQL integration, browser/device races, and performance verification remain pending.

### Admin Users (Shared authority plus stateful admin session)
- Existing authentication: email+password→OTP (dev mode has direct password path) or WebAuthn passkey.
- Every admin login creates an `admin_sessions` row and replaces the account's shared active-session binding.
- Admin JWT includes both admin-session ID and shared session binding; middleware requires PostgreSQL authority and validates the admin row.
- Replaced/revoked sessions are intended to be rejected immediately regardless of JWT signature; runtime verification remains pending.
- Portal challenge binding is enforced in passkey verification. Admin passkey-only policy is **not** implemented; password+email OTP remains supported.
- Session TTL: Executive 4h idle 15min; others 12h idle 30min.

### OTP System
- Two strictly separated channels:
  - Normal SMS OTP: register, login, reset_password, phone_change, account_security
  - National ID OTP: KYC verification only (partition enforced — cross-use returns `OTP_SYSTEM_MISMATCH`)
- Storage: AES-256-GCM encrypted in `otp_codes` table
- After 5 failed OTP attempts: phone added to `blocked_phones`
- Delivery gateway: DB setting `otp_gateway` (log/sms/email), defaults to `log`

---

## 6. Single-Session Policy — Current Code State

**Policy:** LAST SUCCESSFUL LOGIN WINS across browsers, devices, tiers, staff/admin accounts, and future mobile clients. Tabs in the same browser share the current cookie session.

The code adds a PostgreSQL `user_auth_sessions` authority keyed by account, transactional account-row locking during replacement, session-bound access and refresh credentials, and validation in `RequireAuth` and `OptionalAuth`. Migration `068_global_active_sessions.sql` is required. Older credentials without the binding are rejected after rollout, so users must sign in again.

This is an implementation report, not a verification claim: database migration execution, integration tests, simultaneous browser/device tests, mobile compatibility tests, and performance measurements remain pending. WebSocket/push forced logout is not implemented; protected requests must fail server-side regardless.

---

## 7. Business Model — Actual Implementation

### What Exists (IMPLEMENTED)
- Listing/announcement creation for sale, rent, announce
- Order request system: buyer contacts seller, seller accepts/declines/completes
- 7 classification systems: SYS_PROD (14 families), SYS_SRV, SYS_EMP, SYS_GIG, SYS_MED, SYS_OPP, SYS_PRM
- 20,528 canonical categories in 4 languages
- Listing fee (startup + weekly increment by tier)
- Broker commission (2% default from platform_settings)
- Referral commission (2%) with family-linkage tracking
- Tier upgrade (seller + buyer) — Telebirr payment gateway (demo mode)
- Ultra Enterprise tier (workspace, custom domain, staff, API keys, webhooks, CRM, delivery integrations, automation rules)

### What is a Broker Connection, Not a Verified Transaction
- An `order_request` is an enquiry. The seller can mark it `completed` by declaration.
- There is no payment verification for marketplace goods (only for membership upgrades and listing fees).
- Transactions table records what sellers declare, not verified payments.
- **This is by design** — HUNTIQ is a central broker connecting parties, not an e-commerce payment processor.

---

## 8. Known Defects and Issues

| ID | Issue | Severity | Location |
|----|-------|----------|---------|
| D-001 | 5 admin pages no page-level auth guard — URL bypass | Critical | frontend admin pages |
| D-002 | `hr_director` + `finance_director` blocked by frontend, allowed by backend | Medium | executive console guard |
| D-003 | `vip_account_director` blocked by frontend, allowed by backend | Medium | platform console guard |
| D-004 | `/admin/dashboard` shows hardcoded fake data for non-analytics roles | Medium | frontend dashboard |
| D-005 | 90 location zones have no GPS bounding box — cannot GPS-match to zone | Low | location_hierarchy |
| D-006 | AI component has hardcoded i18n error messages in component file | Low | AIAssistant.tsx |
| D-007 | `ValidatePortalAccess()` split between service and middleware | Low | admin_auth_service.go |

Full details: `ADMIN_ISSUES.md` in repository root.

---

## 9. Missing Features (Confirmed NOT_IMPLEMENTED)

| Feature | Evidence |
|---------|---------|
| WebSocket / real-time | Zero occurrences in backend source |
| LinkedIn OAuth login | Zero routes or OAuth handlers found |
| LinkedIn professional matching | Category entry only, no API integration |
| CBE payment | Webhook exempt path only |
| Chapa payment | Webhook exempt path only |
| Email delivery service | Interface defined, no injected implementation |
| User-submitted reviews | `users.rating` field exists, no review submission flow |
| GDPR consent management | Privacy page exists, no consent DB table |
| User data deletion | No DELETE user endpoint |
| Real-time messaging | No WebSocket, no messaging tables beyond notifications |
| SMS delivery confirmation | SMSDeliveryLog model exists, provider wiring unclear |
| Push notifications | Notifications table exists, delivery not traced |

---

## 10. Source Traceability Summary

| Subject | Authoritative Source |
|---------|---------------------|
| Registration flow | `backend/internal/service/auth_service.go` → `Register()` |
| Login flow | `auth_service.go` → `loginWithRole()` |
| Admin auth | `auth_service.go` → `AdminLoginStep1/2()` |
| Session management | `backend/internal/service/session_service.go` |
| Refresh token rotation | `session_service.go` → `RotateSession()` |
| Fee calculation | `backend/internal/service/fee_service.go` → `CalculateListingFeeWithSettings()` |
| Platform settings | `platform_settings` table (61 live keys) |
| Category taxonomy | `backend/internal/database/loccatdata/categories/` |
| Location hierarchy | `backend/internal/database/loccatdata/locations/countries/ET.json` |
| Search config | `backend/internal/database/loccatdata/search_config.json` |
| GPS reverse geocode | `backend/internal/service/geocoding/geocoding.go` → `LocalDBProvider` |
| AI pipeline | `backend/internal/ai/service.go` + `backend/ai/script.py` |
| Payment flow | `backend/internal/service/payment_service.go` |
| Ultra workspace | `backend/internal/service/ultra_service.go` + models |
| DB schema | `backend/internal/database/migrations/` (65 files) |
| Middleware | `backend/internal/middleware/middleware.go` |
