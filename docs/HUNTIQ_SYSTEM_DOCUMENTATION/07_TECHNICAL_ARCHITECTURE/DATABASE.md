# HUNTIQ Database Architecture
> PostgreSQL | 61 tables | 65 migrations | Last verified: 2026-12-10

---

## All 61 Tables

| Table | Domain | Key Purpose |
|-------|--------|-------------|
| `users` | Identity | Master user record — all account types share this table |
| `user_capabilities` | Identity | Additive capabilities per user (buyer/seller/landlord/renter) |
| `user_refresh_tokens` | Auth | JWT refresh token rotation with family-based invalidation |
| `otp_codes` | Auth | Encrypted OTP storage with expiry |
| `blocked_phones` | Auth/Security | Phone numbers blocked from OTP requests |
| `identity_verifications` | KYC | National ID verification records |
| `verification_sessions` | KYC | Fayda/NIDP verification session tracking |
| `organizations` | Business | Company/organization accounts |
| `organization_members` | Business | User membership in organizations |
| `products` | Listings | Core listing record (sale, rent, announce) |
| `product_images` | Listings | Listing images with order |
| `product_attributes` | Listings | Custom attribute values per listing |
| `product_variants` | Listings | Product variant tracking |
| `product_secondary_categories` | Listings | Multi-category assignment |
| `order_requests` | Commerce | Buyer-to-seller inquiry/order |
| `order_request_status_history` | Commerce | Order status audit trail |
| `transactions` | Finance | Completed financial transactions |
| `payment_orders` | Finance | Unified payment processing records |
| `payment_provider_reference_claims` | Finance | Idempotency for provider callbacks |
| `provider_configs` | Finance | Payment provider configuration |
| `wallet_accounts` | Finance | User wallet balances |
| `upgrade_requests` | Membership | Tier upgrade request records |
| `membership_plans` | Membership | Tier plan definitions |
| `membership_entitlements` | Membership | Per-tier feature entitlements |
| `referral_tokens` | Referral | High-entropy referral tracking tokens |
| `referral_events` | Referral | Attribution and conversion events |
| `referral_reward_policies` | Referral | Versioned reward rule definitions |
| `category_hierarchy` | Taxonomy | Main category tree (20,528 nodes) |
| `category_aliases` | Taxonomy | Search aliases per category |
| `category_attributes` | Taxonomy | Attribute definitions linked to categories |
| `category_redirects` | Taxonomy | Old-to-new category slug redirects |
| `classification_schemes` | Classification | The 7 classification system definitions |
| `classification_relationships` | Classification | Category cross-system relationships |
| `classification_relationship_types` | Classification | Types of classification relationships |
| `classification_attribute_rules` | Classification | Attribute rules per classification |
| `canonical_entities` | Taxonomy | Real-world things spanning multiple categories |
| `entity_aliases` | Taxonomy | Multilingual synonyms for canonical entities |
| `entity_relationships` | Taxonomy | Cross-category entity discovery |
| `attribute_definitions` | Attributes | Reusable attribute definitions |
| `location_hierarchy` | Location | 417-node Ethiopia location tree |
| `locations` | Location | Legacy flat locations table |
| `hero_banners` | Content | Home page banner management |
| `platform_settings` | Config | Runtime admin-configurable settings (35 keys) |
| `notifications` | Comms | User notification records |
| `search_analytics` | Analytics | Search query logging |
| `fpa_records` | Finance | FP&A financial planning records |
| `audit_logs` | Audit | Immutable admin action trail |
| `job_execution_log` | Ops | Background job execution history |
| `merchant_branches` | Business | Multi-branch merchant structure |
| `ultra_resources` | Ultra | Ultra tier workspace resources |
| `moderation_cases` | Trust | Content moderation case tracking |
| `admin_sessions` | Admin Auth | Active admin session tokens |
| `admin_credentials` | Admin Auth | WebAuthn + challenge tokens |
| `admin_permissions` | Admin Auth | Per-admin explicit permissions |
| `admin_security_zones` | Admin | Geographic security zone definitions |
| `admin_security_zone_assignments` | Admin | Admin-to-zone assignments |
| `admin_hierarchy` | Admin | Admin organizational tree |
| `admin_shifts` | Admin | Work shift scheduling |
| `admin_workstations` | Admin | Authorized workstation tracking |
| `ai_conversations` | AI | AI chat history per user |
| `schema_migrations` | System | Migration tracking (filename-based) |

---

## Key Table Schemas

### `users` (58 columns)
Core field subset:

| Column | Type | Default | Purpose |
|--------|------|---------|---------|
| `id` | integer | auto | Primary key |
| `name` | varchar | '' | Display name |
| `phone` | varchar | '' | Primary phone (required) |
| `email` | varchar | null | Optional email |
| `role` | varchar | 'seller' | Account type: seller or admin |
| `admin_role` | enum | null | Admin sub-role (30+ values) |
| `tier` | seller_tier | 'normal' | Seller membership tier |
| `buyer_tier` | buyer_tier | 'normal' | Buyer membership tier |
| `membership_tier` | varchar | 'normal' | Unified membership tier |
| `account_entity_type` | enum | 'INDIVIDUAL' | INDIVIDUAL/COMPANY/GOVERNMENT/OTHER |
| `identity_verified` | boolean | false | Fayda/NIDP verified |
| `is_active` | boolean | true | Account enabled |
| `is_banned` | boolean | false | Permanently banned |
| `referral_code` | varchar | generated | Unique referral code |
| `social_links` | jsonb | '{}' | External social profiles |
| `scope_type` | varchar | 'national' | Admin geographic scope |
| `scope_region` | varchar | 'ALL' | Admin region restriction |

### `products` (66 columns)
Core field subset:

| Column | Type | Purpose |
|--------|------|---------|
| `id` | integer | Primary key |
| `seller_id` | integer | FK → users.id |
| `title` | varchar | Listing title (max 200 chars) |
| `price` | numeric | Sale price in ETB |
| `listing_type` | enum | sale or rent |
| `status` | enum | pending/approved/rejected/expired/sold |
| `condition` | enum | new/like_new/good/fair/poor |
| `category_hierarchy_id` | integer | FK → category_hierarchy.id |
| `location_hierarchy_id` | integer | FK → location_hierarchy.id |
| `canonical_entity_id` | integer | FK → canonical_entities.id |
| `attributes` | jsonb | Custom attribute values |
| `search_vector` | tsvector | Full-text search index |
| `startup_fee_percent` | numeric | Recorded at listing time |
| `weekly_increment_percent` | numeric | Recorded at listing time |
| `total_fee_percent` | numeric | Calculated total fee % |
| `total_fee_amount` | numeric | Calculated fee in ETB |
| `fee_paid` | boolean | Listing fee settled |
| `access_tier` | varchar | Minimum buyer tier to view |
| Rental fields (10+) | — | Only populated for rent type |

### `platform_settings` (35 live keys)

| Key | Current Value | Purpose |
|-----|--------------|---------|
| `normal_startup_fee` | 2 | Normal tier startup fee % |
| `gold_startup_fee` | 1.5 | Gold tier startup fee % |
| `premium_startup_fee` | 1.2 | Premium tier startup fee % |
| `ultra_startup_fee` | 0.75 | Ultra tier startup fee % |
| `normal_weekly_increment` | 0.25 | Normal tier weekly increment % |
| `gold_weekly_increment` | 0.15 | Gold weekly increment % |
| `premium_weekly_increment` | 0.10 | Premium weekly increment % |
| `ultra_weekly_increment` | 0.05 | Ultra weekly increment % |
| `seller_gold_price_etb` | 500 | Gold seller upgrade price |
| `seller_premium_price_etb` | 2000 | Premium seller upgrade price |
| `seller_ultra_price_etb` | 7500 | Ultra seller upgrade price |
| `buyer_gold_price_etb` | 200 | Gold buyer upgrade price |
| `buyer_premium_price_etb` | 500 | Premium buyer upgrade price |
| `buyer_ultra_price_etb` | 7500 | Ultra buyer upgrade price |
| `referral_commission_rate` | 2 | Referral commission % |
| `min_referral_withdrawal` | 500 | Min ETB for withdrawal |
| `max_referral_withdrawal` | 100000 | Max ETB for withdrawal |
| `payment_operating_mode` | demo | demo or production |
| `nidp_provider_mode` | unavailable | Fayda integration status |
| `ai_enabled` | true | AI assistant enabled |
| `ai_model` | gemini-1.5-flash | Active AI model |
| `ai_rate_limit_per_min` | 30 | AI requests per minute per IP |
| `ai_timeout_seconds` | 15 | AI request timeout |
| `listing_fee_etb` | 50 | Fixed listing fee (ETB) |
| `telebirr_merchant_phone` | 0911223344 | Telebirr merchant number |
| `ultra_max_images` | 35 | Ultra tier image limit |
| `company_email` | support@huntiq.et | Support contact |
| `company_phone` | +251 911 000 000 | Support phone |
| `company_location` | Bole, Addis Ababa | HQ address |

---

## Key Enums (defined in `001_schema.sql`)

| Enum | Values |
|------|--------|
| `seller_tier` | normal, gold, premium *(ultra added migration 052)* |
| `buyer_tier` | normal, gold, premium *(ultra added migration 052)* |
| `product_condition` | new, like_new, good, fair, poor |
| `product_status` | pending, approved, rejected, expired, sold |
| `transaction_status` | pending, completed, cancelled |
| `order_status` | pending, accepted, declined, completed, cancelled |
| `listing_type` | sale, rent |
| `rental_duration_unit` | hour, day, week, month, year |
| `admin_action` | approve, reject, flag, edit, delete, note, activate, deactivate, tier_change, permission_change, create, setting_change, invitation |
| `account_entity_type` | INDIVIDUAL, COMPANY, GOVERNMENT, OTHER_LEGALLY_APPROVED_ENTITY |

---

## Migration History Summary

| Range | Domain |
|-------|--------|
| 001–015 | Schema skeleton, abuse/appeals, admin auth, categories |
| 016–025 | Financial tables, banners, invitations, job logs, locations, notifications, orders, OTP |
| 026–036 | Product images, products, referral, refunds, search, seller verification, audit logs, transactions, user sessions/tracking |
| 037–041 | Core functions, views, query understanding, trigram indexes, schema integrity |
| 042–051 | Category taxonomy engine, universal entity intelligence, admin governance, OTP security, payments, performance indexes, three-pillars architecture, product classification, announcement intelligence, deletion payment gate |
| 052–065 | Ultra tiers, master account membership, category fixes, canonical entity discovery, SYS_PROD restructure, database integrity, membership pricing, taxonomy restructure, SOLID schema consolidation, semantic aliases, tourism alignment, global crosswalks, scoped leaf classification, broker identity |

---

## Database Extensions Required

```sql
CREATE EXTENSION IF NOT EXISTS pg_trgm;      -- Trigram search
CREATE EXTENSION IF NOT EXISTS btree_gist;   -- Range index support
CREATE EXTENSION IF NOT EXISTS unaccent;     -- Accent-insensitive search
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";  -- UUID generation
CREATE EXTENSION IF NOT EXISTS "ltree";      -- Hierarchical path support
```

Source: `001_schema.sql`
