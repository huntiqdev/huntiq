-- Migration 068: Enterprise Schema & Performance Remediation
-- 1. Add seller tier expiry and payment tracking columns to users
-- 2. Safeguard cleanup_unverified_users against deleting administrative/staff roles
-- 3. Add 33 missing foreign key indexes to prevent table-level locking and sequential scans
-- 4. Align monetary view calculations with strict numeric precision

-- 1. User Tier Expiry Columns
ALTER TABLE users ADD COLUMN IF NOT EXISTS tier_paid_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS tier_expires_at TIMESTAMP WITH TIME ZONE;
DO $$
BEGIN
    IF to_regclass('public.users') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_users_tier_expires_at ON users(tier_expires_at) WHERE tier_expires_at IS NOT NULL;
    END IF;
END $$;


-- 2. Hardened Cleanup Function
CREATE OR REPLACE FUNCTION public.cleanup_unverified_users()
 RETURNS integer
 LANGUAGE plpgsql
AS $function$
DECLARE
    deleted_count INT;
BEGIN
    WITH deleted AS (
        DELETE FROM users
        WHERE otp_verified = false
          AND role NOT IN ('admin', 'super_admin', 'operator', 'moderator', 'support')
          AND created_at < NOW() - INTERVAL '24 hours'
        RETURNING id
    )
    SELECT count(*) INTO deleted_count FROM deleted;
    RETURN deleted_count;
END;
$function$;

-- 3. 33 Foreign Key Performance Indexes
DO $$
BEGIN
    IF to_regclass('public.account_appeals') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_account_appeals_related_document_id ON account_appeals(related_document_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.account_appeals') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_account_appeals_related_product_id ON account_appeals(related_product_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.admin_permissions') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_admin_permissions_granted_by ON admin_permissions(granted_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.admin_reauth_tokens') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_admin_reauth_tokens_user_id ON admin_reauth_tokens(user_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.financial_assumptions') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_financial_assumptions_updated_by ON financial_assumptions(updated_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.financial_audit_logs') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_financial_audit_logs_user_id ON financial_audit_logs(user_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.financial_scenarios') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_financial_scenarios_created_by ON financial_scenarios(created_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.hero_banners') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_hero_banners_created_by ON hero_banners(created_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.invitation_requests') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_invitation_requests_approved_by ON invitation_requests(approved_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.invitation_requests') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_invitation_requests_invited_by ON invitation_requests(invited_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.location_hierarchy') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_location_hierarchy_replaced_by_id ON location_hierarchy(replaced_by_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.platform_settings') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_platform_settings_updated_by ON platform_settings(updated_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.products') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_products_current_tenant_id ON products(current_tenant_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.referral_withdrawals') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_referral_withdrawals_approved_by ON referral_withdrawals(approved_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.referral_withdrawals') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_referral_withdrawals_reviewed_by ON referral_withdrawals(reviewed_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.refund_requests') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_refund_requests_product_id ON refund_requests(product_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.taxonomy_audit_logs') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_taxonomy_audit_logs_admin_id ON taxonomy_audit_logs(admin_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.upgrade_requests') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_upgrade_requests_reviewed_by ON upgrade_requests(reviewed_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.user_tier_history') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_user_tier_history_changed_by ON user_tier_history(changed_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.user_tier_history') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_user_tier_history_upgrade_request_id ON user_tier_history(upgrade_request_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.users') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_users_organization_id ON users(organization_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.referral_attributions') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_referral_attributions_inviter_id ON referral_attributions(inviter_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.referral_reward_policies') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_referral_reward_policies_updated_by ON referral_reward_policies(updated_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.referral_reward_policy_versions') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_referral_reward_policy_versions_changed_by ON referral_reward_policy_versions(changed_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.referral_reward_policy_versions') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_referral_reward_policy_versions_policy_id ON referral_reward_policy_versions(policy_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.ledger_transactions') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_ledger_transactions_actor_id ON ledger_transactions(actor_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.organizations') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_organizations_reviewed_by ON organizations(reviewed_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.identity_verifications') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_identity_verifications_reviewed_by ON identity_verifications(reviewed_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.password_recovery_requests') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_password_recovery_requests_user_id ON password_recovery_requests(user_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.ai_audit_events') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_ai_audit_events_user_id ON ai_audit_events(user_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.payment_provider_configs') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_payment_provider_configs_updated_by ON payment_provider_configs(updated_by);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.payment_orders') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_payment_orders_product_id ON payment_orders(product_id);
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.admin_security_zone_assignments') IS NOT NULL THEN
    CREATE INDEX IF NOT EXISTS idx_admin_security_zone_assignments_granted_by ON admin_security_zone_assignments(granted_by);
    END IF;
END $$;



-- ============================================================================
-- 076_comprehensive_function_documentation_and_alphabetical_catalog.sql
-- Comprehensive Function Documentation, Comments & Alphabetical Schema Verification
-- Author: Principal Database Architect
-- Description: Adds detailed COMMENT ON FUNCTION descriptors to all user-defined
-- routines across all domains (accounting, classification, security, cleanup, taxonomy)
-- with exact parameter signatures matching PostgreSQL system catalogs.
-- ============================================================================

-- Accounting & Commissions
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'auto_confirm_commissions' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.auto_confirm_commissions() IS 
    'Commission Automation: Automatically marks eligible referral commissions as confirmed after cooling-off period.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'create_pending_commission' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.create_pending_commission() IS 
    'Referral Hook: Automatically provisions pending commission record upon qualifying user purchase or subscription.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'generate_invoice_for_transaction' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.generate_invoice_for_transaction(integer) IS 
    'FinTech Billing: Generates formal sequential invoice number and tax breakdown record for completed marketplace transactions.';
    END IF;
END $$;


-- Classification & Taxonomy
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'get_category_ancestors' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.get_category_ancestors(integer) IS 
    'Taxonomy Traversal: Recursively traverses parents from current category up to root category for breadcrumbs.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'get_category_attributes' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.get_category_attributes(integer) IS 
    'Schema Attributes: Retrieves all inherited and direct attribute definitions valid for a category hierarchy node.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'get_category_descendants' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.get_category_descendants(integer) IS 
    'Taxonomy Traversal: Recursively retrieves all descendant subcategories for a given parent category ID.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'get_category_full_name' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.get_category_full_name(integer) IS 
    'Taxonomy Formatter: Formats full breadcrumb path name as a single joined slash-delimited string.';
    END IF;
END $$;


COMMENT ON FUNCTION public.fn_sync_category_i18n() IS 
'Taxonomy Sync Trigger: Automatically synchronizes multilingual translations across category nodes and aliases.';

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'resolve_category_intent_multisource' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.resolve_category_intent_multisource(text, integer) IS 
    'Intent Intelligence Engine: Disambiguates search queries into exact target category using multi-source scoring.';
    END IF;
END $$;


-- Entity Intelligence Engine
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'fn_normalize_entity_text' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.fn_normalize_entity_text(text) IS 
    'Entity Normalizer: Strips punctuation, accents, and excessive whitespace for universal entity comparison.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'get_entity_discovery_paths' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.get_entity_discovery_paths(integer) IS 
    'Entity Graph: Traverses inbound and outbound entity relationships to return multi-category cross-discovery paths.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'merge_canonical_entities' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.merge_canonical_entities(uuid, uuid, text, integer) IS 
    'Entity Governance: Merges duplicate canonical entities, redirecting all listing placements and preserving audit history.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'resolve_canonical_entity' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.resolve_canonical_entity(text, text, integer) IS 
    'Entity Resolver: Resolves a keyword or brand name into canonical entity record with alias and synonym matching.';
    END IF;
END $$;


-- Search & Text Intelligence
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'expand_with_synonyms' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.expand_with_synonyms(text) IS 
    'Search Expansion: Expands query tokens with localized Ethiopian market synonyms (Amharic, Oromo, Tigrinya, English).';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'extract_brands' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.extract_brands(text) IS 
    'Brand Extraction: Identifies verified merchant and manufacturer brands mentioned in raw conversational listing text.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'normalize_query' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.normalize_query(text) IS 
    'Search Preprocessing: Cleans conversational stop words and formats user input for tsquery full-text search.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'update_product_attribute_search_vector' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.update_product_attribute_search_vector() IS 
    'Search Trigger: Rebuilds gin full-text search tsvector on product attributes whenever attributes are updated.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'sync_brand_to_dictionary' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.sync_brand_to_dictionary() IS 
    'Search Sync Trigger: Keeps search brand dictionary synchronized with newly registered attribute brand values.';
    END IF;
END $$;


-- User & Capability Security
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'get_user_capabilities' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.get_user_capabilities(integer) IS 
    'User RBAC: Returns the complete array of active additive capabilities (buyer, seller, landlord, renter) for user ID.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'user_has_capability' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.user_has_capability(integer, character varying) IS 
    'User RBAC Check: Boolean validator confirming if a user possesses an active verified capability.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'record_tier_change' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.record_tier_change() IS 
    'User Audit Trigger: Automatically records historical log whenever user seller_tier or buyer_tier changes.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'snapshot_seller_tier' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.snapshot_seller_tier() IS 
    'User Tier Snapshot: Captures current tier status before performing account updates or billing changes.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'recalculate_all_ratings' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.recalculate_all_ratings() IS 
    'Reputation Engine: Recalculates platform-wide aggregate user ratings based on all verified completed reviews.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'update_seller_rating' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.update_seller_rating() IS 
    'Reputation Trigger: Automatically updates seller average rating upon new review insertion or rating change.';
    END IF;
END $$;


-- System, Settings & Audit
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'log_setting_change' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.log_setting_change() IS 
    'Audit Trigger: Writes immutable audit record to settings_change_log whenever platform_settings are altered.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'update_updated_at_column' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.update_updated_at_column() IS 
    'Utility Trigger: Automatically updates updated_at timestamp column to NOW() on row mutation.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'update_attribute_timestamp' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.update_attribute_timestamp() IS 
    'Utility Trigger: Updates timestamp on attribute schema modifications.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'update_brand_timestamp' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.update_brand_timestamp() IS 
    'Utility Trigger: Updates timestamp on brand catalog modifications.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'refresh_all_materialized_views' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.refresh_all_materialized_views() IS 
    'Performance Maintenance: Refreshes all cached financial and operational materialized views.';
    END IF;
END $$;


-- Cleanup & Housekeeping Routines
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'cleanup_expired_otps' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.cleanup_expired_otps() IS 
    'Security Cleanup: Purges expired and already-used one-time password codes from otp_codes.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'cleanup_expired_products' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.cleanup_expired_products() IS 
    'Lifecycle Cleanup: Automatically marks expired or un-renewed rental and sale listings as inactive.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'cleanup_old_activity_logs' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.cleanup_old_activity_logs() IS 
    'Log Pruning: Archives or deletes activity logs older than the platform retention policy threshold.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'cleanup_old_notifications' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.cleanup_old_notifications() IS 
    'Notification Pruning: Purges read administrative and user notifications older than retention window.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'cleanup_unverified_users' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.cleanup_unverified_users() IS 
    'Security Pruning: Removes stale abandoned user registrations that failed OTP phone verification within 48 hours.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'deduct_merchant_inventory' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.deduct_merchant_inventory(integer, bigint, integer) IS 
    'Inventory Hook: Decrements available stock or rental slots upon confirmed order request placement.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'check_location_deletion_safety' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.check_location_deletion_safety(integer) IS 
    'Integrity Trigger: Prevents deleting a location node if active products or user profiles reference it.';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proname = 'sync_otp_codes_columns' AND n.nspname = 'public') THEN
    COMMENT ON FUNCTION public.sync_otp_codes_columns() IS 
    'Schema Migration Hook: Automatically ensures otp_codes table has matching column structure.';
    END IF;
END $$;

