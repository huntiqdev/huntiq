# Database Object Register

**Source:** `backend/internal/database/migrations/001_schema.sql` through `065_broker_identity_availability_financial_integrity.sql`; Pillar 09 schema documents

## Object Count Summary

| Object Class | Count | Source |
|--------------|-------|--------|
| Tables | 61 stubs in migration 001, plus classification/payment/ULTRA/organization tables added by later migrations | 001 + 042–065 |
| ENUM types | 10 core (`seller_tier`, `buyer_tier`, `admin_role`, `product_condition`, `product_status`, `transaction_status`, `order_status`, `admin_action`, `listing_type`, `rental_duration_unit`) + tier/membership types from 052–053 | 001, 052–053 |
| Views | 22+ incl. backward-compatible `categories` view over `category_hierarchy` | 038 |
| Triggers/functions | 20 triggers; ancestor/descendant recursive PL/pgSQL functions; query-understanding functions | 037–039 |
| Extensions | pg_trgm, btree_gist, unaccent, uuid-ossp, ltree | 001 |
| Migration files | 65 sequential (001–065), all recorded applied | migrations dir |

## Table Register (Domain Grouped)

| Domain | Tables |
|--------|--------|
| Users/accounts | `users`, `user_capabilities`, `user_refresh_tokens`, `user_tier_history`, `user_warnings`, `user_activity_logs`, `upgrade_requests`, `buyer_tier_payments`, `invitation_requests` |
| Admin/governance | `admin_permissions`, `admin_sessions`, `admin_passkeys`, `admin_auth_attempts`, `admin_auth_challenges`, `admin_reauth_tokens`, `admin_logs`, `admin_notifications` |
| Listings | `products`, `product_images`, `product_attributes`, `attribute_definitions` |
| Taxonomy/classification | `category_hierarchy`, `category_aliases`, `category_attributes`, `category_redirects`, `taxonomy_audit_logs` + classification/concept/placement tables (042–049, 059–064) + canonical entity tables (055) |
| Locations | `location_hierarchy`, `locations` |
| Commerce | `order_requests`, `transactions`, `refund_requests` |
| Payments/wallet/referrals | unified payment and accounting tables (046), wallet ledger tables, `referral_commissions`, `referral_withdrawals` |
| Financial planning | `financial_actuals`, `financial_assumptions`, `financial_audit_logs`, `financial_scenarios`, `financial_tax_rules` |
| Communications | `notifications` |
| Auth/security | `otp_codes`, `abuse_reports`, `account_appeals` |
| Analytics/ops | `search_analytics`, `job_execution_log`, `platform_settings`, `settings_change_log`, `hero_banners`, `schema_migrations` |
| Verification | `seller_verification_documents` |
| Enterprise | organization tables; ULTRA workspace/domain/staff/key/webhook/CRM/automation/audit tables (052–053) |

## Key Index Register (Highlights)

| Index Family | Table | Definition |
|--------------|-------|-----------|
| Active-listing composites/partials | `products` | `(status, category_id, listing_type)`; price and recency partials scoped to approved rows (047, 057) |
| Trigram GIN | `products.title`, `category_hierarchy.name_en` | similarity/LIKE acceleration (040) |
| Full-text | product title/description tsvector | search ranking (027 + 040) |
| Hierarchy lookups | `category_hierarchy`, `location_hierarchy` | parent_id B-tree; unique slug |
| Uniqueness | users phone+role, emails where present; passkey credential_id; settings key; migration version | constraint-backed (001, 057) |
