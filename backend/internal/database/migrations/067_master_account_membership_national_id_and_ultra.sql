-- ============================================================================
-- 067_master_account_membership_national_id_and_ultra.sql
-- Additive, non-destructive PostgreSQL migration for:
--   1. Unified Master Account (single user entity + additive capabilities)
--   2. Display Name vs Verified Legal Name separation & public badge visibility
--   3. Unified Membership Tier Hierarchy (NORMAL -> GOLD -> PREMIUM -> ULTRA)
--   4. DB-driven Membership Plans & Entitlements Matrix
--   5. Transactional Membership Upgrade State Machine with Idempotency
--   6. Independent OTP Storage Separation (Normal SMS OTP vs National ID OTP)
--   7. Authoritative National ID Verification Sessions, Audit Logs & Phone Reconciliation
--   8. ULTRA Enterprise Modular Architecture (Workspaces, Domains, Staff, API Keys, Webhooks, CRM, Billing, Delivery, Automation, Audit)
-- ============================================================================

-- 1. Extend users table safely (preserves all 53 existing rows and IDs)
ALTER TABLE users ADD COLUMN IF NOT EXISTS display_name VARCHAR(100) NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS legal_name VARCHAR(150);
ALTER TABLE users ADD COLUMN IF NOT EXISTS legal_name_verified_at TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS identity_verification_status VARCHAR(32) NOT NULL DEFAULT 'unverified';
ALTER TABLE users ADD COLUMN IF NOT EXISTS identity_provider_reference VARCHAR(128);
ALTER TABLE users ADD COLUMN IF NOT EXISTS membership_tier VARCHAR(20) NOT NULL DEFAULT 'normal';
ALTER TABLE users ADD COLUMN IF NOT EXISTS membership_paid_at TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS membership_expires_at TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS show_membership_badge BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone_verified_at TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS account_capabilities_migrated BOOLEAN NOT NULL DEFAULT TRUE;

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'users' AND constraint_name = 'users_membership_tier_check'
    ) THEN
        ALTER TABLE users ADD CONSTRAINT users_membership_tier_check
            CHECK (membership_tier IN ('normal', 'gold', 'premium', 'ultra'));
    END IF;
END $$;

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'users' AND constraint_name = 'users_identity_verification_status_check'
    ) THEN
        ALTER TABLE users ADD CONSTRAINT users_identity_verification_status_check
            CHECK (identity_verification_status IN ('unverified', 'pending', 'awaiting_provider_otp', 'verified', 'rejected', 'unavailable', 'expired', 'reconciliation_required'));
    END IF;
END $$;

-- Non-destructive backfill of display_name, unified membership_tier, and timestamps
UPDATE users
SET display_name = COALESCE(NULLIF(BTRIM(display_name), ''), name)
WHERE display_name = '' OR display_name IS NULL;

UPDATE users
SET membership_tier = CASE
        GREATEST(
            CASE tier::text WHEN 'ultra' THEN 3 WHEN 'premium' THEN 2 WHEN 'gold' THEN 1 ELSE 0 END,
            CASE buyer_tier::text WHEN 'ultra' THEN 3 WHEN 'premium' THEN 2 WHEN 'gold' THEN 1 ELSE 0 END
        )
        WHEN 3 THEN 'ultra'
        WHEN 2 THEN 'premium'
        WHEN 1 THEN 'gold'
        ELSE 'normal'
    END,
    tier = (CASE
        GREATEST(
            CASE tier::text WHEN 'ultra' THEN 3 WHEN 'premium' THEN 2 WHEN 'gold' THEN 1 ELSE 0 END,
            CASE buyer_tier::text WHEN 'ultra' THEN 3 WHEN 'premium' THEN 2 WHEN 'gold' THEN 1 ELSE 0 END
        )
        WHEN 3 THEN 'ultra'
        WHEN 2 THEN 'premium'
        WHEN 1 THEN 'gold'
        ELSE 'normal'
    END)::seller_tier,
    buyer_tier = (CASE
        GREATEST(
            CASE tier::text WHEN 'ultra' THEN 3 WHEN 'premium' THEN 2 WHEN 'gold' THEN 1 ELSE 0 END,
            CASE buyer_tier::text WHEN 'ultra' THEN 3 WHEN 'premium' THEN 2 WHEN 'gold' THEN 1 ELSE 0 END
        )
        WHEN 3 THEN 'ultra'
        WHEN 2 THEN 'premium'
        WHEN 1 THEN 'gold'
        ELSE 'normal'
    END)::buyer_tier,
    membership_paid_at = COALESCE(membership_paid_at, tier_paid_at, buyer_tier_paid_at),
    membership_expires_at = COALESCE(membership_expires_at, tier_expires_at, buyer_tier_expires_at),
    phone_verified_at = COALESCE(phone_verified_at, CASE WHEN otp_verified THEN created_at ELSE NULL END);

-- Ensure every non-admin user holds additive buyer/renter capabilities and sellers/publishers hold seller/landlord
INSERT INTO user_capabilities (user_id, capability, status)
SELECT id, 'buyer', 'active' FROM users WHERE role != 'admin'
ON CONFLICT (user_id, capability) DO NOTHING;

INSERT INTO user_capabilities (user_id, capability, status)
SELECT id, 'renter', 'active' FROM users WHERE role != 'admin'
ON CONFLICT (user_id, capability) DO NOTHING;

INSERT INTO user_capabilities (user_id, capability, status)
SELECT id, 'seller', 'active' FROM users
WHERE role = 'seller' OR EXISTS (SELECT 1 FROM products p WHERE p.seller_id = users.id)
ON CONFLICT (user_id, capability) DO NOTHING;

INSERT INTO user_capabilities (user_id, capability, status)
SELECT id, 'landlord', 'active' FROM users
WHERE role = 'seller' OR EXISTS (SELECT 1 FROM products p WHERE p.seller_id = users.id AND p.listing_type = 'rent')
ON CONFLICT (user_id, capability) DO NOTHING;

CREATE INDEX IF NOT EXISTS idx_users_membership_tier ON users(membership_tier);
CREATE INDEX IF NOT EXISTS idx_users_identity_status ON users(identity_verification_status);

-- 2. Extend products check constraints for ULTRA
ALTER TABLE products DROP CONSTRAINT IF EXISTS products_access_tier_check;
ALTER TABLE products ADD CONSTRAINT products_access_tier_check
    CHECK ((access_tier IS NULL) OR ((access_tier)::text = ANY (ARRAY['gold'::text, 'premium'::text, 'ultra'::text])));

ALTER TABLE products DROP CONSTRAINT IF EXISTS products_seller_tier_snapshot_check;
ALTER TABLE products ADD CONSTRAINT products_seller_tier_snapshot_check
    CHECK ((seller_tier_snapshot)::text = ANY (ARRAY['normal'::text, 'gold'::text, 'premium'::text, 'ultra'::text]));

-- 3. Update core trigger functions to reflect unified membership_tier
CREATE OR REPLACE FUNCTION public.snapshot_seller_tier()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
DECLARE
    user_tier VARCHAR(20);
BEGIN
    SELECT COALESCE(NULLIF(membership_tier, ''), tier::text, 'normal')
      INTO user_tier
      FROM users WHERE id = NEW.seller_id;
    NEW.seller_tier_snapshot := COALESCE(user_tier, 'normal');
    RETURN NEW;
END;
$function$;

CREATE OR REPLACE FUNCTION public.record_tier_change()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    IF (OLD.membership_tier IS DISTINCT FROM NEW.membership_tier)
       OR (OLD.tier IS DISTINCT FROM NEW.tier)
       OR (OLD.buyer_tier IS DISTINCT FROM NEW.buyer_tier) THEN
        INSERT INTO user_tier_history (user_id, tier_type, old_tier, new_tier, reason)
        VALUES (
            NEW.id,
            CASE
                WHEN OLD.membership_tier IS DISTINCT FROM NEW.membership_tier THEN 'membership'
                WHEN OLD.tier IS DISTINCT FROM NEW.tier THEN 'seller'
                ELSE 'buyer'
            END,
            COALESCE(
                CASE
                    WHEN OLD.membership_tier IS DISTINCT FROM NEW.membership_tier THEN OLD.membership_tier
                    WHEN OLD.tier IS DISTINCT FROM NEW.tier THEN OLD.tier::text
                    ELSE OLD.buyer_tier::text
                END, 'normal'
            ),
            COALESCE(
                CASE
                    WHEN OLD.membership_tier IS DISTINCT FROM NEW.membership_tier THEN NEW.membership_tier
                    WHEN OLD.tier IS DISTINCT FROM NEW.tier THEN NEW.tier::text
                    ELSE NEW.buyer_tier::text
                END, 'normal'
            ),
            'system'
        );
    END IF;
    RETURN NEW;
END;
$function$;

-- 4. DB-driven Membership Plans & Entitlements
CREATE TABLE IF NOT EXISTS membership_plans (
    tier_code VARCHAR(20) PRIMARY KEY CHECK (tier_code IN ('normal', 'gold', 'premium', 'ultra')),
    tier_rank INT NOT NULL UNIQUE,
    display_name VARCHAR(80) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    monthly_price_etb NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (monthly_price_etb >= 0),
    yearly_price_etb NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (yearly_price_etb >= 0),
    requires_national_id BOOLEAN NOT NULL DEFAULT FALSE,
    requires_national_id_otp BOOLEAN NOT NULL DEFAULT FALSE,
    requires_payment BOOLEAN NOT NULL DEFAULT FALSE,
    badge_label VARCHAR(40) NOT NULL DEFAULT '',
    badge_color VARCHAR(40) NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO membership_plans
    (tier_code, tier_rank, display_name, description, monthly_price_etb, yearly_price_etb, requires_national_id, requires_national_id_otp, requires_payment, badge_label, badge_color)
VALUES
    ('normal',  0, 'Normal',  'Base master account: buy, rent, and list standard items after phone verification.', 0, 0, FALSE, FALSE, FALSE, 'Normal', 'slate'),
    ('gold',    1, 'Gold',    'Verified Identity tier with Gold badge, increased media/location quotas, and priority visibility.', 500, 5000, TRUE, TRUE, TRUE, 'Gold Verified', 'amber'),
    ('premium', 2, 'Premium', 'Senior verified merchant & VIP buyer tier with full media quotas, analytics, and lowest listing fees.', 2000, 20000, TRUE, TRUE, TRUE, 'Premium VIP', 'purple'),
    ('ultra',   3, 'ULTRA Enterprise', 'Enterprise operating suite: workspaces, custom domains, staff RBAC, API keys, webhooks, CRM, payment & delivery integrations.', 7500, 75000, TRUE, TRUE, TRUE, 'ULTRA Enterprise', 'emerald')
ON CONFLICT (tier_code) DO NOTHING;

CREATE TABLE IF NOT EXISTS membership_entitlements (
    id SERIAL PRIMARY KEY,
    tier_code VARCHAR(20) NOT NULL REFERENCES membership_plans(tier_code) ON DELETE CASCADE,
    feature_key VARCHAR(80) NOT NULL,
    bool_value BOOLEAN,
    int_value INT,
    numeric_value NUMERIC(14,4),
    text_value TEXT,
    description TEXT NOT NULL DEFAULT '',
    updated_by INT REFERENCES users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tier_code, feature_key)
);

CREATE INDEX IF NOT EXISTS idx_membership_entitlements_tier ON membership_entitlements(tier_code);

INSERT INTO membership_entitlements (tier_code, feature_key, bool_value, int_value, numeric_value, text_value, description)
VALUES
    -- Normal (Rank 0)
    ('normal', 'max_images',                   NULL, 2,    NULL, NULL, 'Maximum images per listing'),
    ('normal', 'max_locations',                NULL, 1,    NULL, NULL, 'Maximum location coverage hubs'),
    ('normal', 'max_additional_phones',        NULL, 0,    NULL, NULL, 'Extra business phone numbers'),
    ('normal', 'max_active_listings',          NULL, 5,    NULL, NULL, 'Maximum active concurrent listings'),
    ('normal', 'startup_fee_pct',              NULL, NULL, 2.00, NULL, 'Listing startup fee percentage'),
    ('normal', 'weekly_increment_pct',         NULL, NULL, 0.25, NULL, 'Listing weekly fee increment percentage'),
    ('normal', 'can_view_gold_listings',       FALSE, NULL, NULL, NULL, 'View Gold-gated gallery media'),
    ('normal', 'can_view_premium_listings',    FALSE, NULL, NULL, NULL, 'View Premium-gated gallery media'),
    ('normal', 'can_view_orders',              FALSE, NULL, NULL, NULL, 'Access seller/landlord lead inbox'),
    ('normal', 'can_view_sales',               FALSE, NULL, NULL, NULL, 'Access sales & revenue ledger'),
    ('normal', 'can_view_analytics',           FALSE, NULL, NULL, NULL, 'Access advanced marketplace analytics'),
    ('normal', 'can_use_custom_urls',          FALSE, NULL, NULL, NULL, 'Custom URL & verified social links on sale/rent listings'),
    ('normal', 'can_hide_membership_badge',    FALSE, NULL, NULL, NULL, 'Toggle public membership badge visibility'),
    ('normal', 'ultra_workspace_enabled',      FALSE, NULL, NULL, NULL, 'Enterprise workspace suite access'),
    -- Gold (Rank 1)
    ('gold',   'max_images',                   NULL, 7,    NULL, NULL, 'Maximum images per listing'),
    ('gold',   'max_locations',                NULL, 3,    NULL, NULL, 'Maximum location coverage hubs'),
    ('gold',   'max_additional_phones',        NULL, 3,    NULL, NULL, 'Extra business phone numbers'),
    ('gold',   'max_active_listings',          NULL, 30,   NULL, NULL, 'Maximum active concurrent listings'),
    ('gold',   'startup_fee_pct',              NULL, NULL, 1.50, NULL, 'Listing startup fee percentage'),
    ('gold',   'weekly_increment_pct',         NULL, NULL, 0.15, NULL, 'Listing weekly fee increment percentage'),
    ('gold',   'can_view_gold_listings',       TRUE, NULL, NULL, NULL, 'View Gold-gated gallery media'),
    ('gold',   'can_view_premium_listings',    FALSE, NULL, NULL, NULL, 'View Premium-gated gallery media'),
    ('gold',   'can_view_orders',              TRUE, NULL, NULL, NULL, 'Access seller/landlord lead inbox'),
    ('gold',   'can_view_sales',               TRUE, NULL, NULL, NULL, 'Access sales & revenue ledger'),
    ('gold',   'can_view_analytics',           FALSE, NULL, NULL, NULL, 'Access advanced marketplace analytics'),
    ('gold',   'can_use_custom_urls',          TRUE, NULL, NULL, NULL, 'Custom URL & verified social links on sale/rent listings'),
    ('gold',   'can_hide_membership_badge',    TRUE, NULL, NULL, NULL, 'Toggle public membership badge visibility'),
    ('gold',   'ultra_workspace_enabled',      FALSE, NULL, NULL, NULL, 'Enterprise workspace suite access'),
    -- Premium (Rank 2)
    ('premium','max_images',                   NULL, 20,   NULL, NULL, 'Maximum images per listing'),
    ('premium','max_locations',                NULL, 10,   NULL, NULL, 'Maximum location coverage hubs'),
    ('premium','max_additional_phones',        NULL, 10,   NULL, NULL, 'Extra business phone numbers'),
    ('premium','max_active_listings',          NULL, 150,  NULL, NULL, 'Maximum active concurrent listings'),
    ('premium','startup_fee_pct',              NULL, NULL, 1.20, NULL, 'Listing startup fee percentage'),
    ('premium','weekly_increment_pct',         NULL, NULL, 0.10, NULL, 'Listing weekly fee increment percentage'),
    ('premium','can_view_gold_listings',       TRUE, NULL, NULL, NULL, 'View Gold-gated gallery media'),
    ('premium','can_view_premium_listings',    TRUE, NULL, NULL, NULL, 'View Premium-gated gallery media'),
    ('premium','can_view_orders',              TRUE, NULL, NULL, NULL, 'Access seller/landlord lead inbox'),
    ('premium','can_view_sales',               TRUE, NULL, NULL, NULL, 'Access sales & revenue ledger'),
    ('premium','can_view_analytics',           TRUE, NULL, NULL, NULL, 'Access advanced marketplace analytics'),
    ('premium','can_use_custom_urls',          TRUE, NULL, NULL, NULL, 'Custom URL & verified social links on sale/rent listings'),
    ('premium','can_hide_membership_badge',    TRUE, NULL, NULL, NULL, 'Toggle public membership badge visibility'),
    ('premium','ultra_workspace_enabled',      FALSE, NULL, NULL, NULL, 'Enterprise workspace suite access'),
    -- ULTRA (Rank 3)
    ('ultra',  'max_images',                   NULL, 35,   NULL, NULL, 'Maximum images per listing'),
    ('ultra',  'max_locations',                NULL, 50,   NULL, NULL, 'Maximum location coverage hubs'),
    ('ultra',  'max_additional_phones',        NULL, 25,   NULL, NULL, 'Extra business phone numbers'),
    ('ultra',  'max_active_listings',          NULL, 1000, NULL, NULL, 'Maximum active concurrent listings'),
    ('ultra',  'startup_fee_pct',              NULL, NULL, 0.75, NULL, 'Listing startup fee percentage'),
    ('ultra',  'weekly_increment_pct',         NULL, NULL, 0.05, NULL, 'Listing weekly fee increment percentage'),
    ('ultra',  'can_view_gold_listings',       TRUE, NULL, NULL, NULL, 'View Gold-gated gallery media'),
    ('ultra',  'can_view_premium_listings',    TRUE, NULL, NULL, NULL, 'View Premium-gated gallery media'),
    ('ultra',  'can_view_orders',              TRUE, NULL, NULL, NULL, 'Access seller/landlord lead inbox'),
    ('ultra',  'can_view_sales',               TRUE, NULL, NULL, NULL, 'Access sales & revenue ledger'),
    ('ultra',  'can_view_analytics',           TRUE, NULL, NULL, NULL, 'Access advanced marketplace analytics'),
    ('ultra',  'can_use_custom_urls',          TRUE, NULL, NULL, NULL, 'Custom URL & verified social links on sale/rent listings'),
    ('ultra',  'can_hide_membership_badge',    TRUE, NULL, NULL, NULL, 'Toggle public membership badge visibility'),
    ('ultra',  'ultra_workspace_enabled',      TRUE, NULL, NULL, NULL, 'Enterprise workspace suite access'),
    ('ultra',  'ultra_custom_domain_enabled',  TRUE, NULL, NULL, NULL, 'Custom domain verification & routing'),
    ('ultra',  'ultra_staff_accounts_limit',   NULL, 25,   NULL, NULL, 'Maximum ULTRA workspace staff accounts'),
    ('ultra',  'ultra_api_keys_limit',         NULL, 10,   NULL, NULL, 'Maximum active enterprise API keys'),
    ('ultra',  'ultra_webhooks_enabled',       TRUE, NULL, NULL, NULL, 'Enterprise outbound webhook subscriptions'),
    ('ultra',  'ultra_crm_enabled',            TRUE, NULL, NULL, NULL, 'Enterprise CRM customer & lead workspace'),
    ('ultra',  'ultra_automation_enabled',     TRUE, NULL, NULL, NULL, 'Enterprise workflow automation rules'),
    ('ultra',  'ultra_payment_requests_enabled', TRUE, NULL, NULL, NULL, 'Enterprise branded payment request workflows'),
    ('ultra',  'ultra_audit_logs_enabled',     TRUE, NULL, NULL, NULL, 'Enterprise workspace audit ledger access')
ON CONFLICT (tier_code, feature_key) DO NOTHING;

-- 5. Transactional Membership Upgrade State Machine
CREATE TABLE IF NOT EXISTS membership_upgrade_transactions (
    id SERIAL PRIMARY KEY,
    upgrade_uid VARCHAR(64) NOT NULL UNIQUE,
    idempotency_key VARCHAR(128) NOT NULL UNIQUE,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    from_tier VARCHAR(20) NOT NULL CHECK (from_tier IN ('normal', 'gold', 'premium', 'ultra')),
    to_tier VARCHAR(20) NOT NULL CHECK (to_tier IN ('gold', 'premium', 'ultra')),
    status VARCHAR(24) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'awaiting_kyc', 'awaiting_payment', 'processing', 'successful', 'failed', 'cancelled', 'expired')),
    amount NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (amount >= 0),
    currency VARCHAR(10) NOT NULL DEFAULT 'ETB',
    duration_days INT NOT NULL DEFAULT 30 CHECK (duration_days > 0),
    payment_order_id VARCHAR(64),
    identity_session_id INT,
    provider_code VARCHAR(50),
    failure_reason TEXT,
    initiated_ip VARCHAR(64) NOT NULL DEFAULT '',
    completed_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '24 hours'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_active_upgrade_per_user_target
    ON membership_upgrade_transactions(user_id, to_tier)
    WHERE status IN ('pending', 'awaiting_kyc', 'awaiting_payment', 'processing');

CREATE INDEX IF NOT EXISTS idx_membership_upgrades_user ON membership_upgrade_transactions(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_membership_upgrades_status ON membership_upgrade_transactions(status, created_at DESC);

ALTER TABLE payment_orders ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(128);
ALTER TABLE payment_orders ADD COLUMN IF NOT EXISTS upgrade_transaction_id INT REFERENCES membership_upgrade_transactions(id) ON DELETE SET NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_payment_orders_idempotency_key
    ON payment_orders(idempotency_key) WHERE idempotency_key IS NOT NULL AND idempotency_key != '';

-- 6. Strict Two-System OTP Isolation & No Plaintext OTP Storage
ALTER TABLE otp_codes ADD COLUMN IF NOT EXISTS otp_category VARCHAR(30) NOT NULL DEFAULT 'normal_sms';
ALTER TABLE otp_codes ADD COLUMN IF NOT EXISTS code_hash VARCHAR(128) NOT NULL DEFAULT '';
ALTER TABLE otp_codes ADD COLUMN IF NOT EXISTS request_ip VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE otp_codes ADD COLUMN IF NOT EXISTS user_id INT REFERENCES users(id) ON DELETE CASCADE;

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'otp_codes' AND constraint_name = 'otp_codes_category_check'
    ) THEN
        ALTER TABLE otp_codes ADD CONSTRAINT otp_codes_category_check
            CHECK (otp_category IN ('normal_sms', 'national_id'));
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_otp_codes_category_purpose ON otp_codes(otp_category, purpose, created_at DESC);

-- Prevent sync_otp_codes_columns trigger from ever placing raw/copied codes into plaintext columns when code_hash is used
CREATE OR REPLACE FUNCTION public.sync_otp_codes_columns()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    IF NEW.code_hash IS NOT NULL AND NEW.code_hash != '' THEN
        NEW.code := '[HASHED]';
        IF NEW.code_encrypted IS NULL OR NEW.code_encrypted = '' THEN
            NEW.code_encrypted := '[HASHED]';
        END IF;
    ELSE
        IF NEW.code != '' AND (NEW.code_encrypted IS NULL OR NEW.code_encrypted = '') THEN
            NEW.code_encrypted := NEW.code;
        ELSIF NEW.code_encrypted != '' AND (NEW.code IS NULL OR NEW.code = '') THEN
            NEW.code := NEW.code_encrypted;
        END IF;
    END IF;

    IF NEW.used = TRUE AND NEW.status = 'pending' THEN
        NEW.status := 'verified';
    ELSIF NEW.status = 'verified' AND NEW.used = FALSE THEN
        NEW.used := TRUE;
    END IF;

    IF NEW.locked_until IS NOT NULL AND NEW.locked_until > NOW() THEN
        NEW.status := 'locked';
    END IF;

    RETURN NEW;
END;
$function$;

-- Dedicated OTP System #2: National ID Provider-Bound OTP Sessions (completely isolated from otp_codes)
CREATE TABLE IF NOT EXISTS national_id_otp_sessions (
    id SERIAL PRIMARY KEY,
    session_uid VARCHAR(64) NOT NULL UNIQUE,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    identity_session_id INT,
    purpose VARCHAR(40) NOT NULL CHECK (purpose IN ('national_id_verification', 'membership_upgrade_kyc', 'phone_reconciliation_provider')),
    provider_code VARCHAR(40) NOT NULL,
    provider_phone_hash VARCHAR(128) NOT NULL,
    provider_phone_masked VARCHAR(40) NOT NULL,
    code_hash VARCHAR(128) NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL DEFAULT 5,
    status VARCHAR(24) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'failed', 'expired', 'locked', 'unavailable')),
    used BOOLEAN NOT NULL DEFAULT FALSE,
    locked_until TIMESTAMPTZ,
    expires_at TIMESTAMPTZ NOT NULL,
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_nid_otp_sessions_user ON national_id_otp_sessions(user_id, purpose, created_at DESC);

-- 7. National ID Verification Sessions, Audit Logs & Phone Reconciliation
CREATE TABLE IF NOT EXISTS identity_verification_sessions (
    id SERIAL PRIMARY KEY,
    session_uid VARCHAR(64) NOT NULL UNIQUE,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    target_tier VARCHAR(20) NOT NULL DEFAULT 'gold' CHECK (target_tier IN ('gold', 'premium', 'ultra')),
    provider_code VARCHAR(40) NOT NULL,
    credential_type VARCHAR(30) NOT NULL DEFAULT 'FIN',
    credential_id_hash VARCHAR(128) NOT NULL,
    credential_id_encrypted TEXT NOT NULL DEFAULT '',
    id_masked VARCHAR(32) NOT NULL,
    consent_recorded BOOLEAN NOT NULL DEFAULT FALSE,
    consent_timestamp TIMESTAMPTZ,
    provider_tx_id VARCHAR(128),
    request_nonce VARCHAR(128),
    signature_verified BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(32) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'awaiting_provider_otp', 'verified', 'rejected', 'failed', 'unavailable', 'expired', 'reconciliation_required')),
    provider_registered_phone_hash VARCHAR(128),
    provider_registered_phone_masked VARCHAR(40),
    phone_match_status VARCHAR(40) NOT NULL DEFAULT 'pending',
    retrieved_legal_name VARCHAR(150),
    raw_response_encrypted TEXT NOT NULL DEFAULT '',
    failure_reason TEXT,
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '30 minutes'),
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_identity_session_provider_tx
    ON identity_verification_sessions(provider_code, provider_tx_id)
    WHERE provider_tx_id IS NOT NULL AND provider_tx_id != '';
CREATE UNIQUE INDEX IF NOT EXISTS uq_identity_session_nonce
    ON identity_verification_sessions(request_nonce)
    WHERE request_nonce IS NOT NULL AND request_nonce != '';
CREATE INDEX IF NOT EXISTS idx_identity_sessions_user ON identity_verification_sessions(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS identity_audit_logs (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE SET NULL,
    identity_session_id INT REFERENCES identity_verification_sessions(id) ON DELETE SET NULL,
    action VARCHAR(80) NOT NULL,
    provider_code VARCHAR(40) NOT NULL DEFAULT '',
    status VARCHAR(32) NOT NULL,
    details_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    actor_user_id INT REFERENCES users(id) ON DELETE SET NULL,
    actor_ip VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_identity_audit_logs_user ON identity_audit_logs(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS phone_reconciliation_sessions (
    id SERIAL PRIMARY KEY,
    reconciliation_uid VARCHAR(64) NOT NULL UNIQUE,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    identity_session_id INT NOT NULL REFERENCES identity_verification_sessions(id) ON DELETE CASCADE,
    old_phone VARCHAR(25) NOT NULL,
    new_provider_phone_masked VARCHAR(40) NOT NULL,
    new_provider_phone_encrypted TEXT NOT NULL DEFAULT '',
    new_provider_phone_hash VARCHAR(128) NOT NULL,
    old_phone_verified_at TIMESTAMPTZ,
    provider_phone_verified_at TIMESTAMPTZ,
    status VARCHAR(30) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'old_verified', 'provider_verified', 'both_verified', 'completed', 'conflict', 'rejected', 'expired', 'cancelled')),
    conflict_user_id INT,
    failure_reason TEXT,
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '30 minutes'),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_phone_recon_user ON phone_reconciliation_sessions(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS phone_change_history (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    old_phone VARCHAR(25) NOT NULL,
    new_phone VARCHAR(25) NOT NULL,
    reason VARCHAR(120) NOT NULL,
    reconciliation_uid VARCHAR(64),
    actor_user_id INT REFERENCES users(id) ON DELETE SET NULL,
    actor_ip VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_phone_change_history_user ON phone_change_history(user_id, created_at DESC);

-- 8. ULTRA Enterprise Modular Architecture
CREATE TABLE IF NOT EXISTS ultra_workspaces (
    id SERIAL PRIMARY KEY,
    workspace_uid VARCHAR(64) NOT NULL UNIQUE,
    owner_user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    organization_id INT REFERENCES organizations(id) ON DELETE SET NULL,
    name VARCHAR(150) NOT NULL,
    slug VARCHAR(100) NOT NULL UNIQUE,
    status VARCHAR(24) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'archived')),
    branding_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    settings_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ultra_workspaces_owner ON ultra_workspaces(owner_user_id);

CREATE TABLE IF NOT EXISTS ultra_custom_domains (
    id SERIAL PRIMARY KEY,
    workspace_id INT NOT NULL REFERENCES ultra_workspaces(id) ON DELETE CASCADE,
    domain VARCHAR(255) NOT NULL UNIQUE,
    verification_token VARCHAR(128) NOT NULL,
    txt_record_host VARCHAR(255) NOT NULL,
    cname_target VARCHAR(255) NOT NULL,
    ownership_verified BOOLEAN NOT NULL DEFAULT FALSE,
    dns_status VARCHAR(30) NOT NULL DEFAULT 'UNVERIFIED',
    tls_status VARCHAR(30) NOT NULL DEFAULT 'NOT_PROVISIONED',
    status VARCHAR(32) NOT NULL DEFAULT 'UNVERIFIED'
        CHECK (status IN ('UNVERIFIED', 'DNS_PENDING', 'OWNERSHIP_VERIFIED', 'TLS_PENDING', 'ACTIVE', 'SUSPENDED', 'FAILED')),
    last_checked_at TIMESTAMPTZ,
    failure_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ultra_domains_workspace ON ultra_custom_domains(workspace_id);

CREATE TABLE IF NOT EXISTS ultra_staff_members (
    id SERIAL PRIMARY KEY,
    workspace_id INT NOT NULL REFERENCES ultra_workspaces(id) ON DELETE CASCADE,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_name VARCHAR(60) NOT NULL DEFAULT 'staff',
    permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
    status VARCHAR(24) NOT NULL DEFAULT 'active' CHECK (status IN ('invited', 'active', 'suspended', 'revoked')),
    invited_by INT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (workspace_id, user_id)
);

CREATE TABLE IF NOT EXISTS ultra_api_keys (
    id SERIAL PRIMARY KEY,
    workspace_id INT NOT NULL REFERENCES ultra_workspaces(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    key_prefix VARCHAR(24) NOT NULL,
    key_hash VARCHAR(128) NOT NULL UNIQUE,
    scopes JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_used_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    created_by INT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ultra_api_keys_workspace ON ultra_api_keys(workspace_id);

CREATE TABLE IF NOT EXISTS ultra_webhooks (
    id SERIAL PRIMARY KEY,
    workspace_id INT NOT NULL REFERENCES ultra_workspaces(id) ON DELETE CASCADE,
    target_url TEXT NOT NULL,
    events JSONB NOT NULL DEFAULT '[]'::jsonb,
    secret_hash VARCHAR(128) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_delivery_status VARCHAR(30) NOT NULL DEFAULT 'not_triggered',
    last_delivery_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ultra_payment_requests (
    id SERIAL PRIMARY KEY,
    request_uid VARCHAR(64) NOT NULL UNIQUE,
    workspace_id INT NOT NULL REFERENCES ultra_workspaces(id) ON DELETE CASCADE,
    customer_name VARCHAR(150) NOT NULL DEFAULT '',
    customer_phone VARCHAR(30) NOT NULL DEFAULT '',
    amount NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    currency VARCHAR(10) NOT NULL DEFAULT 'ETB',
    description TEXT NOT NULL DEFAULT '',
    provider_code VARCHAR(50) NOT NULL DEFAULT 'unconfigured',
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING_PROVIDER_CONFIG'
        CHECK (status IN ('CREATED', 'PENDING', 'PENDING_PROVIDER_CONFIG', 'PAID', 'FAILED', 'CANCELLED', 'EXPIRED', 'UNAVAILABLE')),
    payment_order_id VARCHAR(64),
    failure_reason TEXT,
    created_by INT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ultra_delivery_integrations (
    id SERIAL PRIMARY KEY,
    workspace_id INT NOT NULL REFERENCES ultra_workspaces(id) ON DELETE CASCADE,
    provider_name VARCHAR(100) NOT NULL,
    provider_type VARCHAR(50) NOT NULL DEFAULT 'courier',
    webhook_url TEXT NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT 'CONFIG_REQUIRED'
        CHECK (status IN ('CONFIG_REQUIRED', 'PENDING_VERIFICATION', 'ACTIVE', 'UNAVAILABLE', 'DISABLED')),
    config_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ultra_crm_customers (
    id SERIAL PRIMARY KEY,
    workspace_id INT NOT NULL REFERENCES ultra_workspaces(id) ON DELETE CASCADE,
    full_name VARCHAR(150) NOT NULL,
    phone VARCHAR(30) NOT NULL DEFAULT '',
    email VARCHAR(150) NOT NULL DEFAULT '',
    segment VARCHAR(60) NOT NULL DEFAULT 'lead',
    notes TEXT NOT NULL DEFAULT '',
    tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_by INT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ultra_automation_rules (
    id SERIAL PRIMARY KEY,
    workspace_id INT NOT NULL REFERENCES ultra_workspaces(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    trigger_event VARCHAR(80) NOT NULL,
    action_type VARCHAR(80) NOT NULL,
    action_config JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ultra_audit_logs (
    id SERIAL PRIMARY KEY,
    workspace_id INT NOT NULL REFERENCES ultra_workspaces(id) ON DELETE CASCADE,
    actor_user_id INT REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(60) NOT NULL,
    resource_id VARCHAR(64) NOT NULL DEFAULT '',
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    ip_address VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ultra_audit_logs_workspace ON ultra_audit_logs(workspace_id, created_at DESC);

-- Seed platform settings for National ID OIDC adapter & ULTRA pricing (non-destructive)
INSERT INTO platform_settings (key, value, description)
VALUES
    ('seller_ultra_price_etb', '7500', 'Authoritative monthly price for ULTRA Enterprise membership'),
    ('buyer_ultra_price_etb',  '7500', 'Authoritative monthly price for ULTRA Enterprise membership'),
    ('nidp_provider_mode',     'unavailable', 'Official National ID provider mode: unavailable | configured')
ON CONFLICT (key) DO NOTHING;
