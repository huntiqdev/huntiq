-- ============================================================================
-- 035_referral_tables.sql
-- Tables: referral_commissions, referral_withdrawals
-- Consolidated from: 035_referral_commissions + 036_referral_withdrawals
-- ============================================================================

-- Table: referral_commissions
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS referrer_id integer DEFAULT 0 NOT NULL;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS referred_id integer DEFAULT 0 NOT NULL;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS transaction_id integer;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS commission_amount numeric(12,2) DEFAULT 0 NOT NULL;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS commission_percent numeric(5,2) DEFAULT 0 NOT NULL;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS commission_rate numeric(5,2) DEFAULT 0;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS transaction_type character varying(50) DEFAULT ''::character varying NOT NULL;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS transaction_amount numeric(12,2) DEFAULT 0;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS status character varying(20) DEFAULT 'pending'::character varying NOT NULL;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS confirmed_at timestamp with time zone;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS paid_at timestamp with time zone;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS notes text;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE referral_commissions ADD COLUMN IF NOT EXISTS pending_until timestamp with time zone;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'referral_commissions' AND constraint_name = 'referral_commissions_commission_amount_check'
    ) THEN
        ALTER TABLE referral_commissions ADD CONSTRAINT referral_commissions_commission_amount_check CHECK ((commission_amount >= (0)::numeric));
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'referral_commissions' AND constraint_name = 'referral_commissions_pkey'
    ) THEN
        ALTER TABLE ONLY referral_commissions ADD CONSTRAINT referral_commissions_pkey PRIMARY KEY (id);
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'referral_commissions' AND constraint_name = 'uq_referral_commission_source'
    ) THEN
        ALTER TABLE ONLY referral_commissions ADD CONSTRAINT uq_referral_commission_source UNIQUE (referrer_id, transaction_id, transaction_type);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_referral_commissions_pending ON referral_commissions USING btree (status, created_at) WHERE ((status)::text = 'pending'::text);
CREATE INDEX IF NOT EXISTS idx_referral_commissions_pending_until ON referral_commissions USING btree (status, pending_until) WHERE ((status)::text = 'pending'::text);
CREATE INDEX IF NOT EXISTS idx_referral_commissions_referred ON referral_commissions USING btree (referred_id);
CREATE INDEX IF NOT EXISTS idx_referral_commissions_referrer ON referral_commissions USING btree (referrer_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_referral_commissions_status ON referral_commissions USING btree (status);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'referral_commissions' AND constraint_name = 'referral_commissions_referred_id_fkey'
    ) THEN
        ALTER TABLE ONLY referral_commissions ADD CONSTRAINT referral_commissions_referred_id_fkey FOREIGN KEY (referred_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'referral_commissions' AND constraint_name = 'referral_commissions_referrer_id_fkey'
    ) THEN
        ALTER TABLE ONLY referral_commissions ADD CONSTRAINT referral_commissions_referrer_id_fkey FOREIGN KEY (referrer_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'referral_commissions' AND constraint_name = 'referral_commissions_transaction_id_fkey'
    ) THEN
        ALTER TABLE ONLY referral_commissions ADD CONSTRAINT referral_commissions_transaction_id_fkey FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE SET NULL;
    END IF;
END $$;

-- Table: referral_withdrawals
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS user_id integer DEFAULT 0 NOT NULL;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS amount numeric(12,2) DEFAULT 0 NOT NULL;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS withdrawal_method character varying(50) DEFAULT ''::character varying NOT NULL;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS payment_method character varying(50);
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS account_info character varying(200) DEFAULT ''::character varying NOT NULL;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS payer_phone character varying(20);
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS payment_phone character varying(20);
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS reference character varying(200);
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS status character varying(20) DEFAULT 'pending'::character varying NOT NULL;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS approved_by integer;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS reviewed_by integer;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS approved_at timestamp with time zone;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS reviewed_at timestamp with time zone;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS paid_at timestamp with time zone;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS rejection_reason text;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS rejection_note text;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS admin_note text;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS notes text;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE referral_withdrawals ADD COLUMN IF NOT EXISTS updated_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'referral_withdrawals' AND constraint_name = 'referral_withdrawals_amount_check'
    ) THEN
        ALTER TABLE referral_withdrawals ADD CONSTRAINT referral_withdrawals_amount_check CHECK ((amount > (0)::numeric));
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'referral_withdrawals' AND constraint_name = 'referral_withdrawals_pkey'
    ) THEN
        ALTER TABLE ONLY referral_withdrawals ADD CONSTRAINT referral_withdrawals_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_referral_withdrawals_status ON referral_withdrawals USING btree (status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_referral_withdrawals_user ON referral_withdrawals USING btree (user_id, status, created_at DESC);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'referral_withdrawals' AND constraint_name = 'referral_withdrawals_approved_by_fkey'
    ) THEN
        ALTER TABLE ONLY referral_withdrawals ADD CONSTRAINT referral_withdrawals_approved_by_fkey FOREIGN KEY (approved_by) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'referral_withdrawals' AND constraint_name = 'referral_withdrawals_reviewed_by_fkey'
    ) THEN
        ALTER TABLE ONLY referral_withdrawals ADD CONSTRAINT referral_withdrawals_reviewed_by_fkey FOREIGN KEY (reviewed_by) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'referral_withdrawals' AND constraint_name = 'referral_withdrawals_user_id_fkey'
    ) THEN
        ALTER TABLE ONLY referral_withdrawals ADD CONSTRAINT referral_withdrawals_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;
