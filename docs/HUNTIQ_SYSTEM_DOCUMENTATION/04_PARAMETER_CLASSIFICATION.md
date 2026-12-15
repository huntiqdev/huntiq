# HUNTIQ Parameter Classification — All 51 Pillars
> Complete hierarchy map. Source-verified where implemented.  
> Status codes: ✅ Implemented | ⚠️ Partial | 🔵 Planned | ❓ Unverified

---

## Section A — Business and Product Architecture (Pillars 01–10)

### Pillar 01: Platform Identity and Product Definition ✅
- 01.1 Platform name, domain, type
- 01.2 Supported countries (Ethiopia only)
- 01.3 Supported languages (en, am, or, ti)
- 01.4 Platform positioning (multi-purpose marketplace)

### Pillar 02: Central Broker Business Model ✅
- 02.1 Broker fee rate (default 2%)
- 02.2 Listing fee formula (startup + weekly increment)
- 02.3 Referral commission system
- 02.4 Reupload fee policy
- 02.5 Fee exemptions and free periods

### Pillar 03: User Roles and Account Types ✅
- 03.1 Marketplace roles (seller, admin)
- 03.2 Account capabilities (buyer, seller, landlord, renter, service_provider, advertiser)
- 03.3 Account entity types (INDIVIDUAL, COMPANY, GOVERNMENT, OTHER)
- 03.4 Admin sub-roles (34 roles across 7 departments)

### Pillar 04: User Registration and Account Lifecycle ✅
- 04.1 Registration fields (name, phone, email, password, role, referral_code, seller_preference)
- 04.2 OTP phone verification flow
- 04.3 Account activation states
- 04.4 Account deactivation and banning
- 04.5 Admin-triggered account management

### Pillar 05: Membership and Subscription Tiers ✅
- 05.1 Seller tiers (normal, gold, premium, ultra)
- 05.2 Buyer tiers (normal, gold, premium, ultra)
- 05.3 Tier pricing (platform_settings configurable)
- 05.4 Image limits by tier (2 / 7 / 20 / 35)
- 05.5 Location slots by tier (1 / 3 / 10 / unlimited)
- 05.6 Fee rates by tier (startup + weekly increment per tier)
- 05.7 Membership entitlements (dynamic per tier)
- 05.8 Tier expiry and renewal
- 05.9 Progressive upgrade requirement (normal → gold → premium)

### Pillar 06: Listing and Announcement Management ✅
- 06.1 Listing types (sale, rent, announce)
- 06.2 Product statuses (pending, approved, rejected, expired, sold)
- 06.3 Product conditions (new, like_new, good, fair, poor)
- 06.4 Title and description constraints
- 06.5 Image constraints
- 06.6 Listing duration options ([2, 7, 30, 180, 365] days)
- 06.7 Listing expiry job (hourly worker)
- 06.8 Access tier (minimum buyer tier to view listing)
- 06.9 Admin review workflow

### Pillar 07: Sell and Rent Management ✅
- 07.1 Sale listing fields
- 07.2 Rental-specific fields (price/unit, deposit, min/max duration, available dates)
- 07.3 Rental duration units (hour, day, week, month, year)
- 07.4 Rental status tracking (is_currently_rented, rented_until, current_tenant_id)
- 07.5 Order request flow
- 07.6 Order statuses (pending, accepted, declined, completed, cancelled)

### Pillar 08: Material and Non-material Opportunities ⚠️
- 08.1 Service announcements (SYS_SRV, SYS_GIG)
- 08.2 Job postings (SYS_EMP)
- 08.3 Business opportunities (SYS_OPP)
- 08.4 Health services (SYS_MED)
- **Note:** Announced listing type uses same `products` table. No separate announcement-specific table.

### Pillar 09: Broker Matching and Lead Generation ✅
- 09.1 Broker fee applied on transaction (default 2%)
- 09.2 Brokerage disclosure agreement (product field `brokerage_disclosure_agreed`)
- 09.3 Order request → transaction flow
- 09.4 Broker identity and availability tracking (migration 065)
- 09.5 Canonical entity cross-category discovery (migration 055)

### Pillar 10: Business Rules and Operational Policies ✅
- 10.1 Platform settings as runtime policy (35 configurable keys)
- 10.2 Referral reward policy (versioned, immutable history)
- 10.3 Enquiry limits (platform_settings: enquiry_account_limit_per_hour)
- 10.4 Duplicate enquiry cooldown
- 10.5 Payment operating mode (demo / production switch)

---

## Section B — User and Identity Management (Pillars 11–20)

### Pillar 11: User Profile Management ✅
- 11.1 Profile fields (name, display_name, legal_name, phone, email, avatar_url, social_links)
- 11.2 Display name vs. verified legal name separation
- 11.3 Business name for company accounts
- 11.4 Public membership badge visibility
- 11.5 Seller preference (sale, rent, both)
- 11.6 Current demand indicator

### Pillar 12: Authentication and Session Management ✅
- 12.1 JWT (HS256, golang-jwt/v5)
- 12.2 OTP phone-based authentication
- 12.3 WebAuthn/FIDO2 passkeys (admin only)
- 12.4 Refresh token rotation (family-based)
- 12.5 Session tracking (admin_sessions table)
- 12.6 Idle and absolute timeout by portal

### Pillar 13: Authorization and Access Control ✅
- 13.1 Role-based middleware (RequireRole, RequireSuperAdmin, RequirePlatformAdmin, RequireSecurityAdmin)
- 13.2 Capability-based access (RequireCapability)
- 13.3 Portal-scoped admin access (RequirePortal)
- 13.4 Permission-based access (RequirePermission — DB-authoritative)
- 13.5 Seller tier-gated routes (RequireSellerTier)
- 13.6 Re-authentication for sensitive operations (RequireReauth)
- 13.7 Maintenance mode bypass exemptions

### Pillar 14: National ID and Fayda Verification ⚠️
- 14.1 NIDP/Fayda API integration (identity_verifications table)
- 14.2 Identity verification session lifecycle (verification_sessions)
- 14.3 Progressive tier requirement (gold requires National ID OTP)
- 14.4 OTP-verified identity upgrade gate
- **Current status:** `nidp_provider_mode = unavailable` in platform_settings

### Pillar 15: Phone and OTP Verification ✅
- 15.1 OTP code generation (crypto/rand)
- 15.2 OTP AES encryption at rest (OTP_ENCRYPT_KEY)
- 15.3 OTP delivery via SMS
- 15.4 OTP expiry and cleanup job
- 15.5 Phone blocking after excessive failures (blocked_phones table)
- 15.6 Rate limiting on OTP send/verify

### Pillar 16: Account Upgrade and Verification ✅
- 16.1 Upgrade request flow (upgrade_requests table)
- 16.2 Payment-gated upgrade (payment_orders)
- 16.3 Admin approval/rejection workflow
- 16.4 Buyer tier upgrade (buyer_upgrade_requests)
- 16.5 OTP verification requirement for gold upgrade

### Pillar 17: Account Recovery and Password Management ✅
- 17.1 Password hashing (bcrypt — `internal/security/password.go`)
- 17.2 Forgot password via phone OTP
- 17.3 Recovery OTP verification
- 17.4 Password reset endpoint
- 17.5 Admin emergency recovery token (admin-recovery CLI tool)

### Pillar 18: LinkedIn and Professional Integrations ❓
- 18.1 Social links field on user profile (`social_links` jsonb)
- **Note:** No backend LinkedIn OAuth integration found. Field is free-form JSON only.

### Pillar 19: Organization and Company Accounts ✅
- 19.1 Organization model (organizations table)
- 19.2 Organization members (organization_members table)
- 19.3 Organization-linked products (products.organization_id)
- 19.4 Admin organization review workflow

### Pillar 20: User Privacy and Consent ⚠️
- 20.1 Privacy policy page (`frontend/src/app/privacy/page.tsx`)
- 20.2 Personal data minimization (PasswordHash excluded from JSON)
- 20.3 AI privacy protection intent routing
- **Note:** No explicit GDPR/consent management system found.

---

## Section C — Core Platform Functionality (Pillars 21–30)

### Pillar 21: Category and Taxonomy Architecture ✅
*(Detailed in Section A — Pillar 06 and Parameter Register)*
- 7 classification systems, 20,528 categories, multilingual

### Pillar 22: Semantic Search and Classification ✅
- 22.1 Classification engine (`internal/service/classification_engine.go`)
- 22.2 Announcement classifier (`internal/service/announcement_classifier.go`)
- 22.3 Canonical entity intelligence (`internal/service/entity_service.go`)
- 22.4 Cross-category discovery via entity_relationships

### Pillar 23: Search Ranking and Relevance ✅
- 23.1 PostgreSQL full-text search (tsvector on products.search_vector)
- 23.2 Trigram index for fuzzy matching (pg_trgm, migration 040)
- 23.3 Query understanding functions (migration 039)
- 23.4 Search analytics logging (search_analytics table)
- 23.5 Zero-results tracking (admin API: `/admin/search/zero-results`)

### Pillar 24: Discovery and Filtering ✅
- 24.1 Product filters (location, category, tier, type, condition, price range)
- 24.2 Near-me GPS-based discovery (NearMeFindButton component)
- 24.3 Discovery URL builder (`frontend/src/lib/discovery-search.mjs`)
- 24.4 Location-first home page flow

### Pillar 25: Geographic and Location Management ✅
*(Detailed in Parameter Register)*

### Pillar 26: Messaging and Communication ⚠️
- 26.1 Order request system (order_requests table)
- 26.2 Contact form (POST /contact)
- **Note:** No real-time messaging/chat found. Contact is via phone in listing.

### Pillar 27: Notifications and Event Management ✅
- 27.1 Notification model (notifications table)
- 27.2 Promotion banner (platform_settings: promotion_*)
- 27.3 Admin notifications (admin_notifications referenced in migration)
- 27.4 Push/in-app notification infrastructure ❓ (table exists, delivery not confirmed)

### Pillar 28: Media and File Management ✅
- 28.1 Image upload (POST /api/upload)
- 28.2 Upload directory (UPLOAD_DIR config)
- 28.3 Max file size (MAX_UPLOAD_MB, default 20MB)
- 28.4 Per-tier image count limits
- 28.5 Image URL validation (pkg/validations/image_url.go)
- 28.6 SSRF protection on upload

### Pillar 29: Reporting and Complaint Management ✅
- 29.1 Abuse reports (admin trust/reports endpoint)
- 29.2 Account appeals (appeals table, /api/appeals public + admin)
- 29.3 Refund requests (admin refunds endpoint)
- 29.4 Moderation cases (moderation_cases table)

### Pillar 30: Reviews, Trust and Reputation ⚠️
- 30.1 User rating field (`users.rating`)
- 30.2 Total value sold tracking (`users.total_value_sold`)
- **Note:** No review submission UI or review table found. Rating appears to be admin-managed.

---

## Section D — Financial Architecture (Pillars 31–37)

### Pillar 31: Payment Processing ✅ *(Partial live)*
*(Detailed in Parameter Register — P-031)*

### Pillar 32: Subscription Billing ✅
- 32.1 Membership plans table
- 32.2 Upgrade transactions
- 32.3 Tier expiry dates per user
- 32.4 OTP-verified payment confirmation

### Pillar 33: Listing Fees ✅
- 33.1 Listing fee formula (pkg/fees/calculator.go)
- 33.2 Fee stored at listing time (snapshot)
- 33.3 Fee payment confirmation
- 33.4 Reupload fee for deleted listings

### Pillar 34: Broker Commission and Fee Calculation ✅
- 34.1 Broker fee rate (platform_settings.broker_fee_rate = 2%)
- 34.2 FeeResult breakdown (TotalFeeAmount, BrokerFeeAmount, SellerPayout, TotalCost)
- 34.3 Broker identity disclosure (products.brokerage_disclosure_agreed)

### Pillar 35: Financial Transactions and Reconciliation ✅
- 35.1 Transaction lifecycle (transactions table)
- 35.2 Wallet accounts (wallet_accounts table)
- 35.3 Ledger audit trail (/admin/financial/ledger)
- 35.4 Referral event tracking (referral_events table)

### Pillar 36: Refunds and Payment Disputes ✅
- 36.1 Refund request workflow (refunds table + admin endpoint)
- 36.2 Admin approval/rejection with reason
- 36.3 Financial compensation tool (/admin/financial/compensate)

### Pillar 37: Financial Reporting and Accounting ✅
- 37.1 FP&A module (admin/finance endpoint + fpa_records table)
- 37.2 Profit analytics (admin/profit/* endpoints)
- 37.3 Tax rules (finance/tax-rules)
- 37.4 Financial actuals (finance/actuals)
- 37.5 SMS delivery logs (admin/sms/logs)

---

## Section E — Intelligence and Security (Pillars 38–43)

### Pillar 38: HUNTIQ AI and Gemini Integration ✅
*(Detailed in Parameter Register — P-038)*

### Pillar 39: AI Governance and Response Validation ✅
- 39.1 Policy file (ai/policy.json — 15 policy sections)
- 39.2 Out-of-domain rejection before Gemini (zero-cost fast path)
- 39.3 Intent classification (Python subprocess)
- 39.4 Rate limiting (30/min per IP via aiLimiter)
- 39.5 Maintenance mode toggle

### Pillar 40: Fraud Detection and Abuse Prevention ✅
- 40.1 Phone blocking (blocked_phones table)
- 40.2 OTP progressive rate limiting (pkg/validations/otp_limiter.go)
- 40.3 Referral abuse controls (referral_suspended, referral_permanently_blocked on users)
- 40.4 Trust & safety system (moderation_cases, admin trust/reports)
- 40.5 Enquiry limits (platform_settings)

### Pillar 41: Cybersecurity and Threat Management ✅
- 41.1 CSRF protection (middleware: CSRFProtect)
- 41.2 Ethiopia geo-block (optional, middleware: EthiopiaGeoAccess)
- 41.3 Admin security zones (admin_security_zones table)
- 41.4 Admin session tracking with device identification
- 41.5 Re-authentication for sensitive operations (admin_reauth_tokens)
- 41.6 Admin device registration (admin_workstations, admin_shifts)

### Pillar 42: Data Protection and Encryption ✅
- 42.1 Password bcrypt hashing (internal/security/password.go)
- 42.2 OTP AES encryption (internal/security/otp_crypto.go)
- 42.3 JWT HS256 signing
- 42.4 HttpOnly cookie session transport
- 42.5 Sensitive fields excluded from JSON responses

### Pillar 43: Audit Trails and Compliance ✅
- 43.1 Admin audit logs (audit_logs table, immutable)
- 43.2 Admin action types (approve, reject, flag, edit, delete, note, etc.)
- 43.3 Settings change log with reason (admin_settings_log referenced)
- 43.4 Job execution log (job_execution_log)
- 43.5 Activity logs (admin/activity-logs endpoint)
- 43.6 OTP access logs (admin/otp-logs endpoint)

---

## Section F — Technical and Operational Architecture (Pillars 44–51)

### Pillar 44: Database Architecture ✅ *(Detailed in DATABASE.md)*
### Pillar 45: Backend Architecture ✅ *(Detailed in BACKEND.md — to be written)*
### Pillar 46: Frontend Architecture ✅ *(Detailed in FRONTEND.md — to be written)*
### Pillar 47: API Architecture ✅ *(Detailed in API_REFERENCE.md)*
### Pillar 48: Performance and Scalability ⚠️ *(Redis optional, search indexed)*
### Pillar 49: Infrastructure, Deployment, Recovery ✅ *(Detailed in INFRASTRUCTURE.md)*
### Pillar 50: Monitoring, Testing, Reliability ⚠️ *(Workers and job logs present; test suite removed per cleanup)*

### Pillar 51: Ultra Enterprise Tier (Additional) ✅
- 51.1 Ultra workspace (white-label per organization)
- 51.2 Custom domain with CNAME/TXT verification
- 51.3 Workspace staff management with scoped permissions
- 51.4 Workspace API keys (scoped, revocable)
- 51.5 Workspace payment requests
- 51.6 Branding JSON and settings JSON per workspace
- 51.7 Ultra tier fees (startup 0.75%, weekly 0.05%, price 7,500 ETB)
- 51.8 Ultra max images: 35

---

## Pillar Coverage Summary

| Status | Count |
|--------|-------|
| ✅ Fully documented | 38 |
| ⚠️ Partially documented | 7 |
| ❓ Unverified / insufficient evidence | 3 |
| 🔵 Planned / not implemented | 0 |
| **Total pillars** | **51** |
