-- ============================================================================
-- 040_audit_log_tables.sql
-- Tables: settings_change_log, taxonomy_audit_logs, user_activity_logs
-- Consolidated from: 040_settings_change_log + 041_taxonomy_audit_logs + 044_user_activity_logs
-- ============================================================================

-- Table: settings_change_log
ALTER TABLE settings_change_log ADD COLUMN IF NOT EXISTS setting_key character varying(100) DEFAULT ''::character varying NOT NULL;
ALTER TABLE settings_change_log ADD COLUMN IF NOT EXISTS old_value text;
ALTER TABLE settings_change_log ADD COLUMN IF NOT EXISTS new_value text DEFAULT ''::text NOT NULL;
ALTER TABLE settings_change_log ADD COLUMN IF NOT EXISTS changed_by integer DEFAULT 0 NOT NULL;
ALTER TABLE settings_change_log ADD COLUMN IF NOT EXISTS change_reason text;
ALTER TABLE settings_change_log ADD COLUMN IF NOT EXISTS ip_address character varying(50);
ALTER TABLE settings_change_log ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'settings_change_log' AND constraint_name = 'settings_change_log_pkey'
    ) THEN
        ALTER TABLE ONLY settings_change_log ADD CONSTRAINT settings_change_log_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_settings_log_admin ON settings_change_log USING btree (changed_by, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_settings_log_key ON settings_change_log USING btree (setting_key, created_at DESC);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'settings_change_log' AND constraint_name = 'settings_change_log_changed_by_fkey'
    ) THEN
        ALTER TABLE ONLY settings_change_log ADD CONSTRAINT settings_change_log_changed_by_fkey FOREIGN KEY (changed_by) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;

-- Table: taxonomy_audit_logs
ALTER TABLE taxonomy_audit_logs ADD COLUMN IF NOT EXISTS admin_id integer;
ALTER TABLE taxonomy_audit_logs ADD COLUMN IF NOT EXISTS category_id integer;
ALTER TABLE taxonomy_audit_logs ADD COLUMN IF NOT EXISTS action character varying(50) NOT NULL;
ALTER TABLE taxonomy_audit_logs ADD COLUMN IF NOT EXISTS old_values jsonb;
ALTER TABLE taxonomy_audit_logs ADD COLUMN IF NOT EXISTS new_values jsonb;
ALTER TABLE taxonomy_audit_logs ADD COLUMN IF NOT EXISTS reason text;
ALTER TABLE taxonomy_audit_logs ADD COLUMN IF NOT EXISTS ip_address character varying(45);
ALTER TABLE taxonomy_audit_logs ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now();
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'taxonomy_audit_logs' AND constraint_name = 'taxonomy_audit_logs_pkey'
    ) THEN
        ALTER TABLE ONLY taxonomy_audit_logs ADD CONSTRAINT taxonomy_audit_logs_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_taxonomy_audit_category ON taxonomy_audit_logs USING btree (category_id);
CREATE INDEX IF NOT EXISTS idx_taxonomy_audit_created ON taxonomy_audit_logs USING btree (created_at);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'taxonomy_audit_logs' AND constraint_name = 'taxonomy_audit_logs_admin_id_fkey'
    ) THEN
        ALTER TABLE ONLY taxonomy_audit_logs ADD CONSTRAINT taxonomy_audit_logs_admin_id_fkey FOREIGN KEY (admin_id) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'taxonomy_audit_logs' AND constraint_name = 'taxonomy_audit_logs_category_id_fkey'
    ) THEN
        ALTER TABLE ONLY taxonomy_audit_logs ADD CONSTRAINT taxonomy_audit_logs_category_id_fkey FOREIGN KEY (category_id) REFERENCES category_hierarchy(id) ON DELETE SET NULL;
    END IF;
END $$;

-- Table: user_activity_logs
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS user_id integer;
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS event character varying(50) DEFAULT ''::character varying NOT NULL;
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS phone character varying(20);
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS email character varying(150);
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS user_type character varying(20);
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS ip_address character varying(50);
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS user_agent text;
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS success boolean DEFAULT true NOT NULL;
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS failure_reason text;
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS metadata jsonb;
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS meta text;
ALTER TABLE user_activity_logs ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_activity_logs' AND constraint_name = 'user_activity_logs_pkey'
    ) THEN
        ALTER TABLE ONLY user_activity_logs ADD CONSTRAINT user_activity_logs_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_activity_logs_event ON user_activity_logs USING btree (event, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_activity_logs_ip ON user_activity_logs USING btree (ip_address, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_activity_logs_phone ON user_activity_logs USING btree (phone, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_activity_logs_user ON user_activity_logs USING btree (user_id, created_at DESC);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_activity_logs' AND constraint_name = 'user_activity_logs_user_id_fkey'
    ) THEN
        ALTER TABLE ONLY user_activity_logs ADD CONSTRAINT user_activity_logs_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;
