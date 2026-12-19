-- Persist how each administrator session was authenticated. Historical
-- sessions are classified as legacy and fail closed until a fresh passkey login.
ALTER TABLE admin_sessions
    ADD COLUMN IF NOT EXISTS authentication_method character varying(16) NOT NULL DEFAULT 'legacy';

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'admin_sessions'
          AND constraint_name = 'admin_sessions_authentication_method_check'
    ) THEN
        ALTER TABLE admin_sessions
            ADD CONSTRAINT admin_sessions_authentication_method_check
            CHECK (authentication_method IN ('legacy', 'bootstrap', 'passkey'));
    END IF;
END $$;
