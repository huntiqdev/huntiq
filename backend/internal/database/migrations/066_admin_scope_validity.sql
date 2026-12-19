-- ============================================================================
-- 066_admin_scope_validity.sql
-- Admin geographic scope lifecycle: temporary assignments and revocation.
-- Additive-only per migration policy; existing national defaults are preserved.
-- ============================================================================

ALTER TABLE users ADD COLUMN IF NOT EXISTS scope_valid_until TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS scope_revoked_at TIMESTAMPTZ;

-- Revocation must be the later lifecycle event when both timestamps exist.
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_users_scope_revocation_order'
    ) THEN
        ALTER TABLE users ADD CONSTRAINT chk_users_scope_revocation_order
          CHECK (scope_revoked_at IS NULL OR scope_valid_until IS NULL OR scope_revoked_at >= scope_valid_until);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_users_admin_scope_validity
  ON users(scope_valid_until) WHERE role = 'admin' AND scope_valid_until IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_users_admin_scope_revoked
  ON users(scope_revoked_at) WHERE role = 'admin' AND scope_revoked_at IS NOT NULL;

COMMENT ON COLUMN users.scope_valid_until IS 'End of a temporary regional scope assignment; NULL = permanent assignment';
COMMENT ON COLUMN users.scope_revoked_at IS 'Revocation timestamp of the administrator geographic assignment; non-NULL disables regional authorization';
