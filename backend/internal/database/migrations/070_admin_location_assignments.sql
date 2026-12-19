-- Canonical integer identity backed geographic assignments. UUID-only legacy
-- hierarchy records are no longer used for authentication or authorization.

-- Revocation is allowed at any point in an assignment's lifetime. The legacy
-- constraint incorrectly required revocation to occur after expiry.
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_scope_revocation_order;
ALTER TABLE users ADD COLUMN IF NOT EXISTS scope_assigned_at TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS scope_assigned_by INT;

DO $$ BEGIN
    IF to_regclass('public.admin_hierarchy') IS NOT NULL THEN
        COMMENT ON TABLE admin_hierarchy IS
            'Deprecated UUID-only legacy hierarchy. Authentication and geographic authorization use users.id and admin_location_assignments; retained for historical data and not read by the application.';
    END IF;
    IF to_regclass('public.admin_regions') IS NOT NULL THEN
        COMMENT ON TABLE admin_regions IS
            'Deprecated UUID-only legacy region assignments. Not authoritative for authentication or geographic authorization.';
    END IF;
END $$;

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname='users_scope_assigned_by_fkey' AND conrelid='users'::regclass
    ) THEN
        ALTER TABLE users
            ADD CONSTRAINT users_scope_assigned_by_fkey
            FOREIGN KEY (scope_assigned_by) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;

ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_scope_region;
ALTER TABLE users ADD CONSTRAINT chk_users_scope_region CHECK (scope_region IN (
    'ALL', 'Addis Ababa', 'Dire Dawa', 'Oromia', 'Amhara', 'Tigray',
    'Somali', 'Afar', 'Benishangul-Gumuz', 'Southern Nations', 'Gambela',
    'Harari', 'Sidama', 'South West Ethiopia Peoples', 'Central Ethiopia',
    'South Ethiopia'
));

-- Bind the numeric permission subject to the same canonical users.id identity
-- populated by authentication. Preserve grants for deleted/legacy admins for
-- audit, then remove them from the live permission table so a reused ID cannot
-- reactivate an orphaned grant.
CREATE TABLE IF NOT EXISTS admin_permissions_orphan_audit (
    admin_id INT NOT NULL,
    permission VARCHAR(50) NOT NULL,
    enabled BOOLEAN NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    granted_by INT,
    granted_at TIMESTAMPTZ NOT NULL,
    archived_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    archive_reason TEXT NOT NULL,
    PRIMARY KEY (admin_id, permission)
);

COMMENT ON TABLE admin_permissions_orphan_audit IS
    'Archived admin permission grants whose admin_id did not match users.id when migration 070 ran.';

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'admin_permissions_admin_id_fkey'
          AND conrelid = 'admin_permissions'::regclass
    ) THEN
        INSERT INTO admin_permissions_orphan_audit (
            admin_id, permission, enabled, updated_at, granted_by, granted_at,
            archive_reason
        )
        SELECT p.admin_id, p.permission, p.enabled, p.updated_at, p.granted_by,
               p.granted_at,
               'admin_id did not match users.id during migration 070'
        FROM admin_permissions p
        LEFT JOIN users u ON u.id=p.admin_id
        WHERE u.id IS NULL
        ON CONFLICT (admin_id, permission) DO NOTHING;

        DELETE FROM admin_permissions p
        WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.id=p.admin_id);

        ALTER TABLE admin_permissions
            ADD CONSTRAINT admin_permissions_admin_id_fkey
            FOREIGN KEY (admin_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS admin_location_assignments (
    id BIGSERIAL PRIMARY KEY,
    admin_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    location_id INT NOT NULL REFERENCES location_hierarchy(id) ON DELETE RESTRICT,
    granted_by INT REFERENCES users(id) ON DELETE SET NULL,
    valid_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    valid_until TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    revoked_by INT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (valid_until IS NULL OR valid_until > valid_from),
    CHECK (revoked_at IS NULL OR revoked_at >= valid_from)
);

CREATE INDEX IF NOT EXISTS idx_admin_location_assignments_active
    ON admin_location_assignments(admin_id, location_id, valid_from, valid_until)
    WHERE revoked_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_admin_location_assignments_location
    ON admin_location_assignments(location_id, admin_id);

COMMENT ON TABLE admin_location_assignments IS
    'Audited, time-bounded geographic grants for canonical integer users.id administrator identities.';
COMMENT ON COLUMN users.scope_assigned_at IS
    'Timestamp establishing that an administrator geographic scope was explicitly granted; NULL is unassigned and fails closed except for bootstrapped Platform Owners.';
