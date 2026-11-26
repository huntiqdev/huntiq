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
