-- ============================================================================
-- 045_user_session_tables.sql
-- Tables: user_capabilities, user_refresh_tokens
-- Consolidated from: 045_user_capabilities + 046_user_refresh_tokens
-- ============================================================================

-- Table: user_capabilities
ALTER TABLE user_capabilities ADD COLUMN IF NOT EXISTS user_id integer NOT NULL;
ALTER TABLE user_capabilities ADD COLUMN IF NOT EXISTS capability character varying(30) NOT NULL;
ALTER TABLE user_capabilities ADD COLUMN IF NOT EXISTS status character varying(20) DEFAULT 'active'::character varying NOT NULL;
ALTER TABLE user_capabilities ADD COLUMN IF NOT EXISTS verified_at timestamp with time zone;
ALTER TABLE user_capabilities ADD COLUMN IF NOT EXISTS activated_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE user_capabilities ADD COLUMN IF NOT EXISTS metadata jsonb DEFAULT '{}'::jsonb;
COMMENT ON TABLE user_capabilities IS 'Additive capabilities per user: buyer, seller, landlord, renter';
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_capabilities' AND constraint_name = 'uq_user_capability'
    ) THEN
        ALTER TABLE ONLY user_capabilities ADD CONSTRAINT uq_user_capability UNIQUE (user_id, capability);
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_capabilities' AND constraint_name = 'user_capabilities_pkey'
    ) THEN
        ALTER TABLE ONLY user_capabilities ADD CONSTRAINT user_capabilities_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_user_capabilities_active ON user_capabilities USING btree (user_id, capability) WHERE ((status)::text = 'active'::text);
CREATE INDEX IF NOT EXISTS idx_user_capabilities_user_id ON user_capabilities USING btree (user_id);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_capabilities' AND constraint_name = 'user_capabilities_user_id_fkey'
    ) THEN
        ALTER TABLE ONLY user_capabilities ADD CONSTRAINT user_capabilities_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;

-- Table: user_refresh_tokens
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS user_id integer NOT NULL;
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS family_id uuid NOT NULL;
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS token_hash character varying(64) NOT NULL;
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS parent_token_hash character varying(64);
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS is_revoked boolean DEFAULT false NOT NULL;
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS revocation_reason character varying(100);
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS revoked_at timestamp with time zone;
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS expires_at timestamp with time zone NOT NULL;
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS user_agent text;
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS ip_address character varying(50);
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE user_refresh_tokens ADD COLUMN IF NOT EXISTS last_used_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_refresh_tokens' AND constraint_name = 'user_refresh_tokens_pkey'
    ) THEN
        ALTER TABLE ONLY user_refresh_tokens ADD CONSTRAINT user_refresh_tokens_pkey PRIMARY KEY (id);
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_refresh_tokens' AND constraint_name = 'user_refresh_tokens_token_hash_key'
    ) THEN
        ALTER TABLE ONLY user_refresh_tokens ADD CONSTRAINT user_refresh_tokens_token_hash_key UNIQUE (token_hash);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_user_refresh_tokens_expiry ON user_refresh_tokens USING btree (expires_at);
CREATE INDEX IF NOT EXISTS idx_user_refresh_tokens_family ON user_refresh_tokens USING btree (family_id);
CREATE INDEX IF NOT EXISTS idx_user_refresh_tokens_hash ON user_refresh_tokens USING btree (token_hash) WHERE (is_revoked IS FALSE);
CREATE INDEX IF NOT EXISTS idx_user_refresh_tokens_user ON user_refresh_tokens USING btree (user_id) WHERE (is_revoked IS FALSE);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'user_refresh_tokens' AND constraint_name = 'user_refresh_tokens_user_id_fkey'
    ) THEN
        ALTER TABLE ONLY user_refresh_tokens ADD CONSTRAINT user_refresh_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;
