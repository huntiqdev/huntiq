-- ============================================================================
-- 013_tier_upgrade_tables.sql
-- Tables: buyer_tier_payments, upgrade_requests
-- Consolidated from: 013_buyer_tier_payments + 043_upgrade_requests
-- ============================================================================

-- Table: buyer_tier_payments
ALTER TABLE buyer_tier_payments ADD COLUMN IF NOT EXISTS buyer_id integer DEFAULT 0 NOT NULL;
ALTER TABLE buyer_tier_payments ADD COLUMN IF NOT EXISTS tier character varying(20) DEFAULT 'gold'::character varying NOT NULL;
ALTER TABLE buyer_tier_payments ADD COLUMN IF NOT EXISTS amount numeric(12,2) DEFAULT 0 NOT NULL;
ALTER TABLE buyer_tier_payments ADD COLUMN IF NOT EXISTS reference character varying(200);
ALTER TABLE buyer_tier_payments ADD COLUMN IF NOT EXISTS payer_phone character varying(20);
ALTER TABLE buyer_tier_payments ADD COLUMN IF NOT EXISTS payment_method character varying(50);
ALTER TABLE buyer_tier_payments ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'buyer_tier_payments' AND constraint_name = 'buyer_tier_payments_pkey'
    ) THEN
        ALTER TABLE ONLY buyer_tier_payments ADD CONSTRAINT buyer_tier_payments_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_buyer_tier_payments_buyer ON buyer_tier_payments USING btree (buyer_id, created_at DESC);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'buyer_tier_payments' AND constraint_name = 'buyer_tier_payments_buyer_id_fkey'
    ) THEN
        ALTER TABLE ONLY buyer_tier_payments ADD CONSTRAINT buyer_tier_payments_buyer_id_fkey FOREIGN KEY (buyer_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;

-- Table: upgrade_requests
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS user_id integer DEFAULT 0 NOT NULL;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS role character varying(20) DEFAULT 'seller'::character varying NOT NULL;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS from_tier character varying(20);
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS requested_tier character varying(20) DEFAULT 'gold'::character varying NOT NULL;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS amount numeric(12,2) DEFAULT 0 NOT NULL;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS duration_days integer;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS payment_method character varying(50) DEFAULT ''::character varying NOT NULL;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS reference character varying(200) DEFAULT ''::character varying NOT NULL;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS payer_phone character varying(20) DEFAULT ''::character varying NOT NULL;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS status character varying(20) DEFAULT 'pending'::character varying NOT NULL;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS reviewed_by integer;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS reviewed_at timestamp with time zone;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS reject_reason text;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS notes text;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE upgrade_requests ADD COLUMN IF NOT EXISTS updated_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'upgrade_requests' AND constraint_name = 'upgrade_requests_amount_check'
    ) THEN
        ALTER TABLE upgrade_requests ADD CONSTRAINT upgrade_requests_amount_check CHECK ((amount > (0)::numeric));
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'upgrade_requests' AND constraint_name = 'upgrade_requests_pkey'
    ) THEN
        ALTER TABLE ONLY upgrade_requests ADD CONSTRAINT upgrade_requests_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_upgrade_requests_pending ON upgrade_requests USING btree (status) WHERE ((status)::text = 'pending'::text);
CREATE INDEX IF NOT EXISTS idx_upgrade_requests_role ON upgrade_requests USING btree (role);
CREATE INDEX IF NOT EXISTS idx_upgrade_requests_status ON upgrade_requests USING btree (status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_upgrade_requests_user ON upgrade_requests USING btree (user_id, status, created_at DESC);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'upgrade_requests' AND constraint_name = 'upgrade_requests_reviewed_by_fkey'
    ) THEN
        ALTER TABLE ONLY upgrade_requests ADD CONSTRAINT upgrade_requests_reviewed_by_fkey FOREIGN KEY (reviewed_by) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'upgrade_requests' AND constraint_name = 'upgrade_requests_user_id_fkey'
    ) THEN
        ALTER TABLE ONLY upgrade_requests ADD CONSTRAINT upgrade_requests_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;
