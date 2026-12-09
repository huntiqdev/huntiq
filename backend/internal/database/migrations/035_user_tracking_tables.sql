-- ============================================================================
-- 047_user_tracking_tables.sql
-- Tables: user_tier_history, user_warnings
-- Consolidated from: 047_user_tier_history + 048_user_warnings
-- ============================================================================

-- Table: user_tier_history
ALTER TABLE user_tier_history ADD COLUMN IF NOT EXISTS user_id integer DEFAULT 0 NOT NULL;
ALTER TABLE user_tier_history ADD COLUMN IF NOT EXISTS tier_type character varying(20) DEFAULT 'seller'::character varying NOT NULL;
ALTER TABLE user_tier_history ADD COLUMN IF NOT EXISTS old_tier character varying(20) DEFAULT 'normal'::character varying NOT NULL;
ALTER TABLE user_tier_history ADD COLUMN IF NOT EXISTS new_tier character varying(20) DEFAULT 'normal'::character varying NOT NULL;
ALTER TABLE user_tier_history ADD COLUMN IF NOT EXISTS reason character varying(100) DEFAULT 'system'::character varying NOT NULL;
ALTER TABLE user_tier_history ADD COLUMN IF NOT EXISTS changed_by integer;
ALTER TABLE user_tier_history ADD COLUMN IF NOT EXISTS upgrade_request_id integer;
ALTER TABLE user_tier_history ADD COLUMN IF NOT EXISTS duration_days integer;
ALTER TABLE user_tier_history ADD COLUMN IF NOT EXISTS expires_at timestamp with time zone;
ALTER TABLE user_tier_history ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_tier_history' AND constraint_name = 'user_tier_history_pkey'
    ) THEN
        ALTER TABLE ONLY user_tier_history ADD CONSTRAINT user_tier_history_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_tier_history_type ON user_tier_history USING btree (tier_type, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_tier_history_user ON user_tier_history USING btree (user_id, created_at DESC);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_tier_history' AND constraint_name = 'user_tier_history_changed_by_fkey'
    ) THEN
        ALTER TABLE ONLY user_tier_history ADD CONSTRAINT user_tier_history_changed_by_fkey FOREIGN KEY (changed_by) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_tier_history' AND constraint_name = 'user_tier_history_upgrade_request_id_fkey'
    ) THEN
        ALTER TABLE ONLY user_tier_history ADD CONSTRAINT user_tier_history_upgrade_request_id_fkey FOREIGN KEY (upgrade_request_id) REFERENCES upgrade_requests(id) ON DELETE SET NULL;
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_tier_history' AND constraint_name = 'user_tier_history_user_id_fkey'
    ) THEN
        ALTER TABLE ONLY user_tier_history ADD CONSTRAINT user_tier_history_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;

-- Table: user_warnings
ALTER TABLE user_warnings ADD COLUMN IF NOT EXISTS user_id integer;
ALTER TABLE user_warnings ADD COLUMN IF NOT EXISTS admin_id integer;
ALTER TABLE user_warnings ADD COLUMN IF NOT EXISTS reason text DEFAULT ''::text NOT NULL;
ALTER TABLE user_warnings ADD COLUMN IF NOT EXISTS severity character varying(20) DEFAULT 'low'::character varying;
ALTER TABLE user_warnings ADD COLUMN IF NOT EXISTS is_active boolean DEFAULT true;
ALTER TABLE user_warnings ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_warnings' AND constraint_name = 'user_warnings_severity_check'
    ) THEN
        ALTER TABLE user_warnings ADD CONSTRAINT user_warnings_severity_check CHECK (((severity)::text = ANY ((ARRAY['low'::character varying, 'medium'::character varying, 'high'::character varying, 'critical'::character varying])::text[])));
    END IF;
END $$;
COMMENT ON TABLE user_warnings IS 'Admin warnings issued to users for policy violations';
COMMENT ON COLUMN user_warnings.severity IS 'Warning severity: low, medium, high, critical';
COMMENT ON COLUMN user_warnings.is_active IS 'Whether warning is still active (not expired or resolved)';
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_warnings' AND constraint_name = 'user_warnings_pkey'
    ) THEN
        ALTER TABLE ONLY user_warnings ADD CONSTRAINT user_warnings_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_user_warnings_active ON user_warnings USING btree (is_active, user_id);
CREATE INDEX IF NOT EXISTS idx_user_warnings_admin_id ON user_warnings USING btree (admin_id);
CREATE INDEX IF NOT EXISTS idx_user_warnings_severity ON user_warnings USING btree (severity) WHERE (is_active = true);
CREATE INDEX IF NOT EXISTS idx_user_warnings_user_id ON user_warnings USING btree (user_id);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_warnings' AND constraint_name = 'user_warnings_admin_id_fkey'
    ) THEN
        ALTER TABLE ONLY user_warnings ADD CONSTRAINT user_warnings_admin_id_fkey FOREIGN KEY (admin_id) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_warnings' AND constraint_name = 'user_warnings_user_id_fkey'
    ) THEN
        ALTER TABLE ONLY user_warnings ADD CONSTRAINT user_warnings_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;
