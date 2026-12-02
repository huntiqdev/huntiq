-- 071_database_integrity_constraints_and_indexes.sql
-- Enterprise Database & Migration Integrity Hardening (Workstream 03):
--   1. Formalize runtime DDL types/columns previously patched in cmd/api/main.go
--   2. Add Primary Key to admin_creation_log
--   3. Resynchronize all PostgreSQL serial/identity sequences
--   4. Drop confirmed redundant non-unique duplicate indexes already enforced by UNIQUE constraints
--   5. Create covering B-tree indexes for all 23 previously unindexed Foreign Keys
--   6. Protect financial & immutable audit history from accidental ON DELETE CASCADE (set ON DELETE RESTRICT)
--   7. Expand chk_users_scope_region to include all current Ethiopian regions
--   8. Invalidate legacy simulated fayda_dev_mock identity rows & remove unused dead empty table ai_messages (if zero refs/rows)

-- ─── 1. Formalize startup enum types, organizations table & profile columns ──
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'account_entity_type') THEN
        CREATE TYPE account_entity_type AS ENUM ('INDIVIDUAL', 'COMPANY', 'GOVERNMENT', 'OTHER_LEGALLY_APPROVED_ENTITY');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'org_verification_status') THEN
        CREATE TYPE org_verification_status AS ENUM ('DRAFT', 'SUBMITTED', 'IDENTITY_PENDING', 'DOCUMENT_REVIEW', 'VERIFIED', 'REJECTED', 'SUSPENDED', 'EXPIRED', 'REVERIFICATION_REQUIRED');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'identity_verification_status') THEN
        CREATE TYPE identity_verification_status AS ENUM ('pending', 'verified', 'rejected', 'escalated', 'expired');
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS organizations (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    entity_type account_entity_type NOT NULL DEFAULT 'INDIVIDUAL',
    registration_number VARCHAR(100),
    tin_number VARCHAR(50),
    official_address TEXT,
    official_email VARCHAR(150),
    official_phone VARCHAR(25),
    publishing_authority_evidence TEXT,
    verification_status org_verification_status NOT NULL DEFAULT 'DRAFT',
    reviewed_by INT REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ,
    review_notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_organizations_reviewed_by ON organizations (reviewed_by);

ALTER TABLE products ADD COLUMN IF NOT EXISTS custom_url character varying(500);
ALTER TABLE products ADD COLUMN IF NOT EXISTS social_links jsonb DEFAULT '{}'::jsonb;
ALTER TABLE products ADD COLUMN IF NOT EXISTS publisher_role VARCHAR(50) NOT NULL DEFAULT 'seller';
ALTER TABLE products ADD COLUMN IF NOT EXISTS organization_id INT;
ALTER TABLE products ADD COLUMN IF NOT EXISTS brokerage_disclosure_agreed BOOLEAN NOT NULL DEFAULT true;

ALTER TABLE users ADD COLUMN IF NOT EXISTS custom_url character varying(500);
ALTER TABLE users ADD COLUMN IF NOT EXISTS account_entity_type account_entity_type NOT NULL DEFAULT 'INDIVIDUAL';
ALTER TABLE users ADD COLUMN IF NOT EXISTS identity_verified BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE users ADD COLUMN IF NOT EXISTS organization_id INT;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conrelid = 'users'::regclass AND conname = 'users_organization_id_fkey'
    ) THEN
        ALTER TABLE users ADD CONSTRAINT users_organization_id_fkey
            FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE SET NULL;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conrelid = 'products'::regclass AND conname = 'products_organization_id_fkey'
    ) THEN
        ALTER TABLE products ADD CONSTRAINT products_organization_id_fkey
            FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE SET NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_users_organization_id ON users (organization_id);
CREATE INDEX IF NOT EXISTS idx_products_org ON products (organization_id) WHERE organization_id IS NOT NULL;

-- One-time cleanup of any legacy parenthetical Amharic script leaked into English category names
UPDATE category_hierarchy
SET name_en = TRIM(REGEXP_REPLACE(name_en, '\s*\([^)]*[\u1200-\u137F][^)]*\)', '', 'g'))
WHERE name_en ~ '[\u1200-\u137F]';

-- ─── 2. Primary key for admin_creation_log ───────────────────────────────────
ALTER TABLE admin_creation_log ADD COLUMN IF NOT EXISTS id BIGSERIAL;
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conrelid = 'admin_creation_log'::regclass AND contype = 'p'
    ) THEN
        ALTER TABLE admin_creation_log ADD CONSTRAINT admin_creation_log_pkey PRIMARY KEY (id);
    END IF;
END $$;

-- ─── 3. Resynchronize all PostgreSQL serial/identity sequences ───────────────
DO $$
DECLARE
    r RECORD;
    max_id BIGINT;
    last_val BIGINT;
BEGIN
    FOR r IN
        SELECT n.nspname, t.relname, a.attname,
               pg_get_serial_sequence(quote_ident(n.nspname) || '.' || quote_ident(t.relname), a.attname) AS seqname
        FROM pg_class t
        JOIN pg_namespace n ON n.oid = t.relnamespace
        JOIN pg_attribute a ON a.attrelid = t.oid
        WHERE n.nspname = 'public' AND t.relkind = 'r' AND a.attnum > 0 AND NOT a.attisdropped
    LOOP
        IF r.seqname IS NOT NULL THEN
            EXECUTE format('SELECT COALESCE(MAX(%I), 0) FROM %I.%I', r.attname, r.nspname, r.relname) INTO max_id;
            EXECUTE format('SELECT COALESCE(last_value, 0) FROM %s', r.seqname) INTO last_val;
            IF max_id > last_val OR max_id = 0 THEN
                IF max_id = 0 THEN
                    EXECUTE format('SELECT setval(%L, 1, false)', r.seqname);
                ELSE
                    EXECUTE format('SELECT setval(%L, %s, true)', r.seqname, max_id);
                END IF;
            END IF;
        END IF;
    END LOOP;
END $$;

-- ─── 4. Drop redundant duplicate non-unique indexes (UNIQUE constraint covers them) ──
DROP INDEX IF EXISTS idx_otp_tracking_phone;
DROP INDEX IF EXISTS idx_financial_actuals_period;
DROP INDEX IF EXISTS idx_product_images_thumbnail;
DROP INDEX IF EXISTS idx_loc_hier_slug;
DROP INDEX IF EXISTS idx_referral_tokens_token;
DROP INDEX IF EXISTS idx_payment_orders_order_id;
DROP INDEX IF EXISTS idx_canonical_entities_slug;
DROP INDEX IF EXISTS idx_device_reg_id;
DROP INDEX IF EXISTS idx_ai_conversations_session;
DROP INDEX IF EXISTS idx_ledger_tx_idempotency;
DROP INDEX IF EXISTS idx_telebirr_orders_out_trade;
DROP INDEX IF EXISTS idx_admin_passkeys_cred_id;
DROP INDEX IF EXISTS idx_wallet_accounts_user;
DROP INDEX IF EXISTS idx_product_variants_sku;

-- ─── 5. Add covering B-tree indexes for all previously unindexed Foreign Keys ──
CREATE INDEX IF NOT EXISTS idx_otp_codes_user_id ON otp_codes (user_id) WHERE user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_referral_commissions_tx_id ON referral_commissions (transaction_id) WHERE transaction_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_classification_attr_rules_attr_id ON classification_attribute_rules (attribute_id);
CREATE INDEX IF NOT EXISTS idx_payment_orders_upgrade_tx_id ON payment_orders (upgrade_transaction_id) WHERE upgrade_transaction_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_listing_deletion_events_deleted_by ON listing_deletion_events (deleted_by_user_id) WHERE deleted_by_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_membership_entitlements_updated_by ON membership_entitlements (updated_by) WHERE updated_by IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_identity_audit_logs_actor_user_id ON identity_audit_logs (actor_user_id) WHERE actor_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_identity_audit_logs_session_id ON identity_audit_logs (identity_session_id) WHERE identity_session_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_phone_recon_sessions_id_session ON phone_reconciliation_sessions (identity_session_id);
CREATE INDEX IF NOT EXISTS idx_phone_change_history_actor_id ON phone_change_history (actor_user_id) WHERE actor_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ultra_workspaces_org_id ON ultra_workspaces (organization_id) WHERE organization_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ultra_staff_members_invited_by ON ultra_staff_members (invited_by) WHERE invited_by IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ultra_staff_members_user_id ON ultra_staff_members (user_id);
CREATE INDEX IF NOT EXISTS idx_ultra_api_keys_created_by ON ultra_api_keys (created_by) WHERE created_by IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ultra_webhooks_workspace_id ON ultra_webhooks (workspace_id);
CREATE INDEX IF NOT EXISTS idx_ultra_payment_requests_created_by ON ultra_payment_requests (created_by) WHERE created_by IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ultra_payment_requests_workspace_id ON ultra_payment_requests (workspace_id);
CREATE INDEX IF NOT EXISTS idx_ultra_delivery_integrations_workspace_id ON ultra_delivery_integrations (workspace_id);
CREATE INDEX IF NOT EXISTS idx_ultra_crm_customers_created_by ON ultra_crm_customers (created_by) WHERE created_by IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ultra_crm_customers_workspace_id ON ultra_crm_customers (workspace_id);
CREATE INDEX IF NOT EXISTS idx_ultra_automation_rules_workspace_id ON ultra_automation_rules (workspace_id);
CREATE INDEX IF NOT EXISTS idx_ultra_audit_logs_actor_user_id ON ultra_audit_logs (actor_user_id) WHERE actor_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_category_redirects_created_by ON category_redirects (created_by) WHERE created_by IS NOT NULL;

-- ─── 6. Protect financial & immutable audit records (ON DELETE RESTRICT) ───────
DO $$
DECLARE
    fk RECORD;
BEGIN
    FOR fk IN
        SELECT * FROM (VALUES
            ('admin_logs', 'admin_logs_admin_id_fkey', 'admin_id', 'users', 'id'),
            ('settings_change_log', 'settings_change_log_changed_by_fkey', 'changed_by', 'users', 'id'),
            ('transactions', 'transactions_user_id_fkey', 'user_id', 'users', 'id'),
            ('buyer_tier_payments', 'buyer_tier_payments_buyer_id_fkey', 'buyer_id', 'users', 'id'),
            ('payment_orders', 'payment_orders_user_id_fkey', 'user_id', 'users', 'id'),
            ('telebirr_orders', 'telebirr_orders_user_id_fkey', 'user_id', 'users', 'id'),
            ('ledger_transactions', 'ledger_transactions_user_id_fkey', 'user_id', 'users', 'id'),
            ('refund_requests', 'refund_requests_requester_id_fkey', 'requester_id', 'users', 'id'),
            ('refund_requests', 'refund_requests_transaction_id_fkey', 'transaction_id', 'transactions', 'id'),
            ('membership_upgrade_transactions', 'membership_upgrade_transactions_user_id_fkey', 'user_id', 'users', 'id'),
            ('listing_deletion_events', 'listing_deletion_events_seller_id_fkey', 'seller_id', 'users', 'id'),
            ('referral_commissions', 'referral_commissions_referred_id_fkey', 'referred_id', 'users', 'id'),
            ('referral_commissions', 'referral_commissions_referrer_id_fkey', 'referrer_id', 'users', 'id'),
            ('referral_withdrawals', 'referral_withdrawals_user_id_fkey', 'user_id', 'users', 'id'),
            ('identity_audit_logs', 'identity_audit_logs_user_id_fkey', 'user_id', 'users', 'id'),
            ('phone_change_history', 'phone_change_history_user_id_fkey', 'user_id', 'users', 'id'),
            ('user_tier_history', 'user_tier_history_user_id_fkey', 'user_id', 'users', 'id')
        ) AS t(tbl, con_name, col_name, ref_tbl, ref_col)
    LOOP
        IF EXISTS (
            SELECT 1 FROM pg_constraint c
            WHERE c.conrelid = fk.tbl::regclass
              AND c.conname = fk.con_name
              AND c.confdeltype = 'c'
        ) THEN
            EXECUTE format('ALTER TABLE %I DROP CONSTRAINT %I', fk.tbl, fk.con_name);
            EXECUTE format('ALTER TABLE %I ADD CONSTRAINT %I FOREIGN KEY (%I) REFERENCES %I(%I) ON DELETE RESTRICT',
                           fk.tbl, fk.con_name, fk.col_name, fk.ref_tbl, fk.ref_col);
        END IF;
    END LOOP;
END $$;

-- ─── 7. Expand chk_users_scope_region for all modern Ethiopian regions ───────
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_scope_region;
ALTER TABLE users ADD CONSTRAINT chk_users_scope_region CHECK (
    (scope_region)::text = ANY (ARRAY[
        'ALL', 'Addis Ababa', 'Dire Dawa', 'Oromia', 'Amhara', 'Tigray',
        'Somali', 'Afar', 'Benishangul-Gumuz', 'Southern Nations',
        'Sidama', 'South West Ethiopia Peoples', 'Central Ethiopia', 'South Ethiopia',
        'Gambela', 'Harari'
    ])
);

-- ─── 8. Invalidate any historical simulated fayda_dev_mock verification passes ─
UPDATE identity_verifications
SET status = 'rejected',
    exception_reason = 'Invalidated legacy simulated fayda_dev_mock verification (Workstream 03 integrity audit)',
    updated_at = NOW()
WHERE provider_code = 'fayda_dev_mock' AND status = 'verified';

-- Drop completely unused empty legacy ai_messages table if confirmed 0 rows
DO $$
DECLARE
    row_cnt BIGINT;
BEGIN
    IF to_regclass('public.ai_messages') IS NOT NULL THEN
        SELECT COUNT(*) INTO row_cnt FROM public.ai_messages;
        IF row_cnt = 0 THEN
            DROP TABLE IF EXISTS public.ai_messages;
        END IF;
    END IF;
END $$;

ANALYZE;
