-- Admin Hierarchy V2 - UUID-based hierarchical admin system with regional scoping
-- Replaces the old admin_hierarchy table with a new design

-- Drop old tables if they exist
DROP TABLE IF EXISTS admin_creation_log CASCADE;
DROP TABLE IF EXISTS admin_hierarchy CASCADE;

-- Main hierarchy table with UUID support
CREATE TABLE admin_hierarchy (
    admin_id UUID NOT NULL PRIMARY KEY,
    level VARCHAR(50) NOT NULL CHECK (level IN ('owner', 'super_admin', 'head_admin', 'manager', 'staff')),
    parent_id UUID REFERENCES admin_hierarchy(admin_id) ON DELETE SET NULL,
    created_by UUID NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    can_create BOOLEAN NOT NULL DEFAULT FALSE,
    can_suspend BOOLEAN NOT NULL DEFAULT FALSE,
    suspended_at TIMESTAMPTZ,
    suspended_by UUID,
    suspension_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes for hierarchy queries
CREATE INDEX idx_admin_hierarchy_parent ON admin_hierarchy(parent_id) WHERE parent_id IS NOT NULL;
CREATE INDEX idx_admin_hierarchy_level ON admin_hierarchy(level);
CREATE INDEX idx_admin_hierarchy_active ON admin_hierarchy(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_admin_hierarchy_created_by ON admin_hierarchy(created_by);

-- Admin regions assignment table
CREATE TABLE admin_regions (
    admin_id UUID NOT NULL REFERENCES admin_hierarchy(admin_id) ON DELETE CASCADE,
    region VARCHAR(50) NOT NULL CHECK (region IN (
        'addis_ababa', 'dire_dawa', 'oromia', 'amhara', 'tigray', 'snnpr',
        'somali', 'afar', 'benishangul_gumuz', 'gambela', 'harari', 'sidama'
    )),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (admin_id, region)
);

-- Index for region-based queries
CREATE INDEX idx_admin_regions_region ON admin_regions(region);

-- Admin creation audit log
CREATE TABLE admin_creation_log (
    creator_id UUID NOT NULL,
    new_admin_id UUID NOT NULL,
    level VARCHAR(50) NOT NULL,
    regions TEXT[] NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes for audit log
CREATE INDEX idx_admin_creation_log_creator ON admin_creation_log(creator_id);
CREATE INDEX idx_admin_creation_log_admin ON admin_creation_log(new_admin_id);
CREATE INDEX idx_admin_creation_log_created_at ON admin_creation_log(created_at DESC);

-- Comments
COMMENT ON TABLE admin_hierarchy IS 'Hierarchical admin structure with 5 levels: owner → super_admin → head_admin → manager → staff';
COMMENT ON COLUMN admin_hierarchy.level IS 'Admin level in hierarchy: owner, super_admin, head_admin, manager, staff';
COMMENT ON COLUMN admin_hierarchy.parent_id IS 'UUID of parent admin (NULL for owner/root)';
COMMENT ON COLUMN admin_hierarchy.can_create IS 'Permission to create sub-admins';
COMMENT ON COLUMN admin_hierarchy.can_suspend IS 'Permission to suspend admins';
COMMENT ON COLUMN admin_hierarchy.is_active IS 'Admin status (false if suspended)';

COMMENT ON TABLE admin_regions IS 'Regional assignments for admins (owner/super_admin have all regions by default)';
COMMENT ON COLUMN admin_regions.region IS 'Ethiopian region code (12 regions total)';

COMMENT ON TABLE admin_creation_log IS 'Audit trail for sub-admin creation events';


-- Migration 075: Admin Jurisdictional Scoping and Sub-Admin Delegation
-- Adds regional scope and parent delegator references to users table

ALTER TABLE users 
  ADD COLUMN IF NOT EXISTS scope_type VARCHAR(20) NOT NULL DEFAULT 'national',
  ADD COLUMN IF NOT EXISTS scope_region VARCHAR(50) NOT NULL DEFAULT 'ALL',
  ADD COLUMN IF NOT EXISTS parent_admin_id INT REFERENCES users(id) ON DELETE SET NULL;

-- Validate scope_type
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'chk_users_scope_type'
  ) THEN
    ALTER TABLE users ADD CONSTRAINT chk_users_scope_type 
      CHECK (scope_type IN ('national', 'regional'));
  END IF;
END $$;

-- Validate scope_region (Ethiopia's 9 Regional States + 2 Chartered City Administrations + ALL)
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'chk_users_scope_region'
  ) THEN
    ALTER TABLE users ADD CONSTRAINT chk_users_scope_region 
      CHECK (scope_region IN (
        'ALL',
        'Addis Ababa',
        'Dire Dawa',
        'Oromia',
        'Amhara',
        'Tigray',
        'Somali',
        'Afar',
        'Benishangul-Gumuz',
        'Southern Nations',
        'Gambela',
        'Harari'
      ));
  END IF;
END $$;

-- Indexes for lightning fast scope lookups
CREATE INDEX IF NOT EXISTS idx_users_admin_scope ON users(scope_type, scope_region) WHERE role = 'admin';
CREATE INDEX IF NOT EXISTS idx_users_parent_admin_id ON users(parent_admin_id) WHERE parent_admin_id IS NOT NULL;

COMMENT ON COLUMN users.scope_type IS 'Jurisdiction scope type: national or regional';
COMMENT ON COLUMN users.scope_region IS 'Geographic jurisdiction covering 9 Ethiopian regions and 2 chartered cities or ALL';
COMMENT ON COLUMN users.parent_admin_id IS 'Lead administrator who provisioned this sub-administrator account';
