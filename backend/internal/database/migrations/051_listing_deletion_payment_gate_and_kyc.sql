-- ============================================================================
-- 064_listing_deletion_payment_gate_and_kyc.sql
-- Anytime listing deletion audit + anti-reupload payment enforcement across all tiers
-- + National ID carry-over pass & integrated phone verification tracking for upgrades.
-- ============================================================================

-- 1. Immutable listing deletion ledger (survives product hard deletes)
CREATE TABLE IF NOT EXISTS listing_deletion_events (
    id BIGSERIAL PRIMARY KEY,
    seller_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id INT NOT NULL,
    product_title VARCHAR(255) NOT NULL DEFAULT '',
    listing_type VARCHAR(30) NOT NULL DEFAULT 'sale',
    seller_tier_at_delete VARCHAR(20) NOT NULL DEFAULT 'normal',
    was_fee_paid BOOLEAN NOT NULL DEFAULT false,
    deleted_by_user_id INT REFERENCES users(id) ON DELETE SET NULL,
    deleted_by_role VARCHAR(20) NOT NULL DEFAULT 'seller' CHECK (deleted_by_role IN ('seller', 'admin')),
    reason TEXT,
    deleted_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_listing_deletion_events_seller
    ON listing_deletion_events(seller_id, deleted_at DESC);

-- 2. Server-side verified phone proofs for tier upgrade / direct Premium KYC
CREATE TABLE IF NOT EXISTS user_phone_verifications (
    id BIGSERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    phone VARCHAR(30) NOT NULL,
    purpose VARCHAR(40) NOT NULL DEFAULT 'tier_upgrade',
    verified_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '24 hours')
);

CREATE INDEX IF NOT EXISTS idx_user_phone_verifications_lookup
    ON user_phone_verifications(user_id, purpose, expires_at DESC);

-- 3. User columns for delete/re-upload payment gate and integrated phone KYC
ALTER TABLE users ADD COLUMN IF NOT EXISTS deleted_listings_count INT NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN IF NOT EXISTS reupload_payment_required BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE users ADD COLUMN IF NOT EXISTS paid_upload_credits INT NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN IF NOT EXISTS integrated_phone_verified BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE users ADD COLUMN IF NOT EXISTS integrated_phone_verified_at TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS integrated_verified_phone VARCHAR(30);

-- 4. Upgrade request KYC metadata audit columns
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS national_id_masked VARCHAR(24);
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS kyc_carry_over BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS integrated_phone_verified BOOLEAN NOT NULL DEFAULT false;

-- 5. Allow reupload_fee order type on unified payment_orders
DO $$ BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'payment_orders' AND constraint_name = 'payment_orders_order_type_check'
    ) THEN
        ALTER TABLE payment_orders DROP CONSTRAINT payment_orders_order_type_check;
    END IF;
    ALTER TABLE payment_orders ADD CONSTRAINT payment_orders_order_type_check
        CHECK (order_type IN ('tier_upgrade', 'listing_fee', 'reupload_fee', 'membership'));
END $$;

-- 6. Default authoritative listing / re-upload fee setting
INSERT INTO platform_settings (key, value, description)
VALUES
    ('listing_fee_etb', '50', 'Authoritative listing / post-delete upload fee in ETB')
ON CONFLICT (key) DO NOTHING;
