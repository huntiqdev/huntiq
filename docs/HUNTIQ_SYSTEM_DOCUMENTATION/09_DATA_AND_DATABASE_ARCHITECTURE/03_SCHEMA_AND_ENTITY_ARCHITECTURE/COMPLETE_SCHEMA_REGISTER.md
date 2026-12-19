# Complete Schema Register

**Source:** checked-in `backend/internal/database/migrations/001_schema.sql` through `077_three_pillars_enum_usage.sql`; not a live database inventory.

## Enumerated Types

Baseline definitions in `001_schema.sql`; later migrations alter and extend these values:

| Type Name | Values |
|-----------|-------|
| `seller_tier` | baseline: `normal`, `gold`, `premium`; later migrations add Ultra-related membership state |
| `buyer_tier` | baseline: `normal`, `gold`, `premium`; later migrations add Ultra-related membership state |
| `admin_role` | `normal`, `super`, `platform_owner`, `platform_admin`, `security_admin`, `operations_admin`, `moderator`, `support_agent` |
| `product_condition` | `new`, `like_new`, `good`, `fair`, `poor` |
| `product_status` | `pending`, `approved`, `rejected`, `expired`, `sold` |
| `transaction_status` | `pending`, `completed`, `cancelled` |
| `order_status` | `pending`, `accepted`, `declined`, `completed`, `cancelled` |
| `admin_action` | `approve`, `reject`, `flag`, `edit`, `delete`, `note`, `activate`, `deactivate`, `tier_change`, `permission_change`, `create`, `setting_change`, `invitation` |
| `listing_type` | `sale`, `rent`, `announce` |
| `rental_duration_unit` | `hour`, `day`, `week`, `month`, `year` |

Additional types added by later migrations include ULTRA tier types (migration `052`) and membership types (migration `053`).

## Migration Register

| Migration | Description |
|-----------|------------|
| 001_schema.sql | Baseline schema, extensions, enums, and initial tables |
| 002_abuse_reports.sql | Abuse report table attributes |
| 003_account_appeals.sql | Account appeal table attributes |
| 004_admin_auth_tables.sql | Admin authentication tables |
| 005_admin_logs.sql | Admin log table attributes |
| 006_admin_notifications.sql | Admin notification attributes |
| 007_admin_passkeys.sql | WebAuthn passkey table attributes |
| 008_admin_security_tables.sql | Admin security supporting tables |
| 009_admin_sessions.sql | Admin session table attributes |
| 010_attribute_definitions.sql | Product attribute definition schema |
| 011_tier_upgrade_tables.sql | Seller/buyer tier upgrade schema |
| 012_category_aliases.sql | Category alias/i18n schema |
| 013_category_attributes.sql | Category attribute definitions schema |
| 014_category_hierarchy.sql | Category tree table with i18n, icons, slugs |
| 015_category_redirects.sql | Category redirect tracking |
| 016_financial_tables.sql | Financial planning tables (FPA) |
| 017_hero_banners.sql | Homepage banner management |
| 018_invitation_requests.sql | Platform invitation system |
| 019_job_execution_log.sql | Background job tracking |
| 020_location_tables.sql | Location hierarchy tables |
| 021_notifications.sql | User notification system |
| 022_order_requests.sql | Order request table |
| 023_otp_codes.sql | OTP code storage with encryption |
| 024_platform_settings.sql | Key-value platform configuration |
| 025_product_attributes.sql | Product attribute value storage |
| 026_product_images.sql | Product image reference table |
| 027_products.sql | Core products table with all attributes |
| 028_referral_tables.sql | Referral program tables |
| 029_refund_requests.sql | Refund request table |
| 030_search_analytics.sql | Search query analytics storage |
| 031_seller_verification_documents.sql | Verification document uploads |
| 032_audit_log_tables.sql | General audit log tables |
| 033_transactions.sql | Financial transaction table |
| 034_user_session_tables.sql | User session / refresh token tables |
| 035_user_tracking_tables.sql | User activity tracking |
| 036_users.sql | Master users table with all attributes |
| 037_core_functions_and_triggers.sql | Baseline PL/pgSQL functions and triggers; later migrations add or change database logic |
| 038_core_views.sql | 22+ views including categories, analytics |
| 039_query_understanding_functions.sql | AI-ready text search functions |
| 040_search_trigram_indexes.sql | pg_trgm indexes for similarity search |
| 041_schema_integrity_and_sequences.sql | Constraint enforcement and sequences |
| 042_category_taxonomy_and_classification_engine.sql | Classification scheme tables |
| 043_universal_entity_intelligence_engine.sql | Universal entity concept tables |
| 044_admin_enterprise_infrastructure_and_governance.sql | Enterprise admin governance |
| 045_otp_security_and_phone_blocking.sql | OTP security hardening |
| 046_unified_payments_and_accounting_architecture.sql | Unified payment system |
| 047_enterprise_performance_indexes_and_documentation.sql | Performance indexes |
| 048_three_pillars_architecture.sql | Three-pillar marketplace architecture |
| 049_product_first_classification_and_attributes.sql | Product-first attribute system |
| 050_announcement_intelligence_and_contextual_search.sql | Contextual search enhancement |
| 051_listing_deletion_payment_gate_and_kyc.sql | KYC-gated listing operations |
| 052_add_ultra_tiers.sql | ULTRA enterprise tier tables |
| 053_master_account_membership_national_id_and_ultra.sql | National ID and ULTRA membership |
| 054_category_system_fixes.sql | Category taxonomy integrity fixes |
| 055_canonical_entity_cross_discovery.sql | Cross-category canonical entities |
| 056_sys_prod_restructure_remapping.sql | System production taxonomy remapping |
| 057_database_integrity_constraints_and_indexes.sql | Comprehensive FK and unique constraints |
| 058_unify_membership_pricing_authority.sql | Unified membership pricing |
| 059_canonical_taxonomy_restructure_and_i18n.sql | Full i18n taxonomy restructure |
| 060_solid_polymorphic_schema_consolidation.sql | Polymorphic schema cleanup |
| 061_semantic_aliases_enrichment.sql | Category alias enrichment |
| 062_tourism_taxonomy_alignment.sql | Tourism and hospitality categories |
| 063_global_classification_crosswalks.sql | Cross-system classification mappings |
| 064_scoped_leaf_classification.sql | Leaf-level product classification |
| 065_broker_identity_availability_financial_integrity.sql | Broker financial integrity constraints |
| 066_admin_scope_validity.sql | Admin scope validity and revocation columns/constraints |
| 067_contact_privacy_requests.sql | Owner phone-visibility preferences and expiring contact requests |
| 068_global_active_sessions.sql | Per-account authoritative active-session record and token links |
| 069_location_coordinate_integrity.sql | Geographic coordinate and location integrity constraints |
| 070_admin_location_assignments.sql | Time-bounded administrator-to-location assignments and canonical user foreign keys |
| 071_admin_role_enum_values.sql | Additional named administrator role values |
| 072_admin_session_authentication_method.sql | Admin session authentication-method state |
| 073_admin_approval_engine.sql | Approval policies, requests, append-only decisions, and self-approval guard |
| 074_payment_prompt_b_foundation.sql | Separate simulator and user/provider reference fields; append-only simulator decisions |
| 075_sms_afromessage_provider.sql | AfroMessage provider configuration/settings changes |
| 076_payment_exception_workflow.sql | Payment verification cases, manual reference claims, evidence events, and append-only event history |
| 077_three_pillars_enum_usage.sql | Allows announcement products without price, constrains sale price when supplied, and indexes announcement listing type |


## Current schema interpretation

The original table and type entries above are historical migration definitions. Migrations 066–076 add contact privacy, global session authority, administrator location assignments and approvals, isolated payment simulator records, SMS provider configuration, and payment-reference investigation records. Migration 077 adds the announcement listing constraint/index updates described above; it does not introduce a table. Use the source SQL as the canonical definition of columns, foreign keys, check constraints, indexes, and triggers. The repository review did not connect to a database; the actual applied schema remains `UNVERIFIED`. See [`TABLE_CATALOG.md`](TABLE_CATALOG.md) for the newer high-impact tables and their data handling.
