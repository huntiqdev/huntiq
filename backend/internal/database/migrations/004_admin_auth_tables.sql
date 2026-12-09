-- ============================================================================
-- 004_admin_auth_tables.sql
-- Tables: admin_auth_attempts, admin_auth_challenges
-- Consolidated from: 004_admin_auth_attempts + 005_admin_auth_challenges
-- ============================================================================

-- Table: admin_auth_attempts
ALTER TABLE admin_auth_attempts ADD COLUMN IF NOT EXISTS identifier character varying(150) NOT NULL;
ALTER TABLE admin_auth_attempts ADD COLUMN IF NOT EXISTS ip_address character varying(50) NOT NULL;
ALTER TABLE admin_auth_attempts ADD COLUMN IF NOT EXISTS portal character varying(50) NOT NULL;
ALTER TABLE admin_auth_attempts ADD COLUMN IF NOT EXISTS success boolean DEFAULT false NOT NULL;
ALTER TABLE admin_auth_attempts ADD COLUMN IF NOT EXISTS failure_reason character varying(100);
ALTER TABLE admin_auth_attempts ADD COLUMN IF NOT EXISTS attempted_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'admin_auth_attempts' AND constraint_name = 'admin_auth_attempts_pkey'
    ) THEN
        ALTER TABLE ONLY admin_auth_attempts ADD CONSTRAINT admin_auth_attempts_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_admin_auth_attempts_ident ON admin_auth_attempts USING btree (identifier, attempted_at DESC);
CREATE INDEX IF NOT EXISTS idx_admin_auth_attempts_ip ON admin_auth_attempts USING btree (ip_address, attempted_at DESC);
CREATE INDEX IF NOT EXISTS idx_admin_auth_attempts_time ON admin_auth_attempts USING btree (attempted_at DESC);

-- Table: admin_auth_challenges
ALTER TABLE admin_auth_challenges ADD COLUMN IF NOT EXISTS challenge character varying(255) NOT NULL;
ALTER TABLE admin_auth_challenges ADD COLUMN IF NOT EXISTS user_id integer;
ALTER TABLE admin_auth_challenges ADD COLUMN IF NOT EXISTS portal character varying(50) NOT NULL;
ALTER TABLE admin_auth_challenges ADD COLUMN IF NOT EXISTS ceremony_type character varying(20) NOT NULL;
ALTER TABLE admin_auth_challenges ADD COLUMN IF NOT EXISTS session_data jsonb NOT NULL;
ALTER TABLE admin_auth_challenges ADD COLUMN IF NOT EXISTS expires_at timestamp with time zone NOT NULL;
ALTER TABLE admin_auth_challenges ADD COLUMN IF NOT EXISTS used_at timestamp with time zone;
ALTER TABLE admin_auth_challenges ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'admin_auth_challenges' AND constraint_name = 'admin_auth_challenges_challenge_key'
    ) THEN
        ALTER TABLE ONLY admin_auth_challenges ADD CONSTRAINT admin_auth_challenges_challenge_key UNIQUE (challenge);
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'admin_auth_challenges' AND constraint_name = 'admin_auth_challenges_pkey'
    ) THEN
        ALTER TABLE ONLY admin_auth_challenges ADD CONSTRAINT admin_auth_challenges_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_admin_auth_challenges_lookup ON admin_auth_challenges USING btree (challenge) WHERE (used_at IS NULL);
CREATE INDEX IF NOT EXISTS idx_admin_auth_challenges_user ON admin_auth_challenges USING btree (user_id, ceremony_type) WHERE (used_at IS NULL);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'admin_auth_challenges' AND constraint_name = 'admin_auth_challenges_user_id_fkey'
    ) THEN
        ALTER TABLE ONLY admin_auth_challenges ADD CONSTRAINT admin_auth_challenges_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;
