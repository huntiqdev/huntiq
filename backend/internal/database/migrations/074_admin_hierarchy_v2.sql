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
