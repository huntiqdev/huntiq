-- ============================================================================
-- 009_admin_security_tables.sql
-- Tables: admin_permissions, admin_reauth_tokens
-- Consolidated from: 009_admin_permissions + 010_admin_reauth_tokens
-- ============================================================================

-- Table: admin_permissions
ALTER TABLE admin_permissions ADD COLUMN IF NOT EXISTS enabled boolean DEFAULT true NOT NULL;
ALTER TABLE admin_permissions ADD COLUMN IF NOT EXISTS updated_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE admin_permissions ADD COLUMN IF NOT EXISTS granted_by integer;
ALTER TABLE admin_permissions ADD COLUMN IF NOT EXISTS granted_at timestamp with time zone DEFAULT now() NOT NULL;
COMMENT ON TABLE admin_permissions IS 'Granular admin permissions (now includes: operations, seller_verification, trust_safety, refunds, appeals)';
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'admin_permissions' AND constraint_name = 'admin_permissions_pkey'
    ) THEN
        ALTER TABLE ONLY admin_permissions ADD CONSTRAINT admin_permissions_pkey PRIMARY KEY (admin_id, permission);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_admin_permissions_admin ON admin_permissions USING btree (admin_id);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'admin_permissions' AND constraint_name = 'admin_permissions_granted_by_fkey'
    ) THEN
        ALTER TABLE ONLY admin_permissions ADD CONSTRAINT admin_permissions_granted_by_fkey FOREIGN KEY (granted_by) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;

-- Table: admin_reauth_tokens
ALTER TABLE admin_reauth_tokens ADD COLUMN IF NOT EXISTS user_id integer NOT NULL;
ALTER TABLE admin_reauth_tokens ADD COLUMN IF NOT EXISTS token_hash character varying(64) NOT NULL;
ALTER TABLE admin_reauth_tokens ADD COLUMN IF NOT EXISTS action_scope character varying(100) NOT NULL;
ALTER TABLE admin_reauth_tokens ADD COLUMN IF NOT EXISTS expires_at timestamp with time zone NOT NULL;
ALTER TABLE admin_reauth_tokens ADD COLUMN IF NOT EXISTS used_at timestamp with time zone;
ALTER TABLE admin_reauth_tokens ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'admin_reauth_tokens' AND constraint_name = 'admin_reauth_tokens_pkey'
    ) THEN
        ALTER TABLE ONLY admin_reauth_tokens ADD CONSTRAINT admin_reauth_tokens_pkey PRIMARY KEY (id);
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'admin_reauth_tokens' AND constraint_name = 'admin_reauth_tokens_token_hash_key'
    ) THEN
        ALTER TABLE ONLY admin_reauth_tokens ADD CONSTRAINT admin_reauth_tokens_token_hash_key UNIQUE (token_hash);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_admin_reauth_tokens_lookup ON admin_reauth_tokens USING btree (token_hash) WHERE (used_at IS NULL);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'admin_reauth_tokens' AND constraint_name = 'admin_reauth_tokens_user_id_fkey'
    ) THEN
        ALTER TABLE ONLY admin_reauth_tokens ADD CONSTRAINT admin_reauth_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;
