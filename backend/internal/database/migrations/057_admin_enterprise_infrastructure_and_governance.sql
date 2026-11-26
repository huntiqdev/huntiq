-- Migration 057: Admin Enterprise Infrastructure, SOC & Jurisdictional Hierarchy

-- ============================================================================
-- 056_user_avatar_url.sql
-- Table: users (Add avatar_url column for circular profile photo support)
-- ============================================================================

ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_url text;


-- ============================================================================
-- 062_notifications_columns.sql
-- Add missing columns to notifications table required by ListNotifications & MarkNotificationRead
-- ============================================================================

ALTER TABLE notifications
    ADD COLUMN IF NOT EXISTS user_id INT REFERENCES users(id) ON DELETE CASCADE,
    ADD COLUMN IF NOT EXISTS title VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS message TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS type VARCHAR(50) NOT NULL DEFAULT 'system',
    ADD COLUMN IF NOT EXISTS is_read BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications(user_id, created_at DESC);


-- ============================================================================
-- 059_admin_device_registrations.sql
-- Multi-Computer Device Identity & Authorized Workstation Management
-- Dedicated single-table migration (HUNTIQ 1-table-per-migration architecture)
-- ============================================================================

CREATE TABLE IF NOT EXISTS admin_device_registrations (
    id SERIAL PRIMARY KEY,
    device_id VARCHAR(64) NOT NULL UNIQUE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_name VARCHAR(100) NOT NULL,
    browser VARCHAR(50),
    os VARCHAR(50),
    device_type VARCHAR(30) DEFAULT 'desktop' NOT NULL, -- desktop, laptop, mobile, workstation
    credential_id BYTEA, -- optional passkey credential bound to this device
    public_key BYTEA,
    status VARCHAR(20) DEFAULT 'active' NOT NULL, -- active, pending_verification, revoked, suspended
    is_trusted BOOLEAN DEFAULT TRUE NOT NULL,
    last_ip VARCHAR(50),
    last_active_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,
    registered_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,
    revoked_at TIMESTAMPTZ,
    revocation_reason TEXT
);

CREATE INDEX IF NOT EXISTS idx_device_reg_user ON admin_device_registrations(user_id) WHERE revoked_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_device_reg_id ON admin_device_registrations(device_id);

-- Link admin_sessions to authorized device registration
ALTER TABLE admin_sessions ADD COLUMN IF NOT EXISTS device_id VARCHAR(64);
CREATE INDEX IF NOT EXISTS idx_admin_sessions_device ON admin_sessions(device_id) WHERE revoked_at IS NULL;


-- ==============================================================================
-- HUNTIQ ENTERPRISE MIGRATION 067: SHIFTS, WORKSTATIONS & 24/7 OPERATIONAL TELEMETRY
-- Ensures strict individual operator attribution across time shifts & physical PCs.
-- ==============================================================================

-- 1. Canonical Operational Shifts
CREATE TABLE IF NOT EXISTS admin_shifts (
    id SERIAL PRIMARY KEY,
    code VARCHAR(30) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    start_hour INT NOT NULL,
    end_hour INT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Physical Workstations / Terminal Inventory
CREATE TABLE IF NOT EXISTS admin_workstations (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    department VARCHAR(50) NOT NULL,
    facility_location VARCHAR(150) NOT NULL,
    allowed_ip_cidr VARCHAR(50) NOT NULL DEFAULT '127.0.0.1/32',
    hardware_uuid VARCHAR(128) NOT NULL,
    is_dedicated BOOLEAN NOT NULL DEFAULT true,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 3. Enhance admin_sessions and users with shift and workstation attribution
ALTER TABLE admin_sessions
    ADD COLUMN IF NOT EXISTS shift_code VARCHAR(30),
    ADD COLUMN IF NOT EXISTS workstation_code VARCHAR(50);

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS default_shift VARCHAR(30) DEFAULT 'DAY_SHIFT',
    ADD COLUMN IF NOT EXISTS assigned_workstation VARCHAR(50);

-- Indexes for rapid operational lookup
CREATE INDEX IF NOT EXISTS idx_admin_sessions_shift ON admin_sessions(shift_code);
CREATE INDEX IF NOT EXISTS idx_admin_sessions_workstation ON admin_sessions(workstation_code);

-- 4. Seed Canonical 24/7 Operational Shifts
INSERT INTO admin_shifts (code, name, start_hour, end_hour, is_active)
VALUES
    ('DAY_SHIFT',   'Morning Day Shift (08:00 - 16:00)', 8, 16, true),
    ('SWING_SHIFT', 'Evening Swing Shift (16:00 - 00:00)', 16, 0, true),
    ('NIGHT_SHIFT', 'Graveyard Night Shift (00:00 - 08:00)', 0, 8, true)
ON CONFLICT (code) DO UPDATE
SET name = EXCLUDED.name, start_hour = EXCLUDED.start_hour, end_hour = EXCLUDED.end_hour;

-- 5. Seed Enterprise Physical Workstations
INSERT INTO admin_workstations (code, department, facility_location, allowed_ip_cidr, hardware_uuid, is_dedicated)
VALUES
    ('WS-EXEC-01', 'Executive', 'Addis Ababa HQ - Boardroom Terminal', '127.0.0.1/32', 'HW-EXEC-AA-01-SECURE', true),
    ('WS-SOC-01',  'Cybersecurity & SOC', 'Addis Ababa HQ - SOC Command Room Console 1', '127.0.0.1/32', 'HW-SOC-AA-01-SECURE', true),
    ('WS-SOC-02',  'Cybersecurity & SOC', 'Addis Ababa HQ - SOC Command Room Console 2', '127.0.0.1/32', 'HW-SOC-AA-02-SECURE', true),
    ('WS-FRAUD-01', 'Cybersecurity & SOC', 'Addis Ababa HQ - AML Investigation Lab', '127.0.0.1/32', 'HW-FRAUD-AA-01-SECURE', true),
    ('WS-FIN-01',  'Finance & Treasury', 'Addis Ababa HQ - Treasury Terminal A', '127.0.0.1/32', 'HW-FIN-AA-01-SECURE', true),
    ('WS-FIN-02',  'Finance & Treasury', 'Addis Ababa HQ - Escrow Reconciliation Desk', '127.0.0.1/32', 'HW-FIN-AA-02-SECURE', true),
    ('WS-OPS-01',  'Operations & KYC', 'Addis Ababa HQ - KYC Identity Inspection Terminal 1', '127.0.0.1/32', 'HW-OPS-AA-01-SECURE', true),
    ('WS-OPS-02',  'Operations & KYC', 'Addis Ababa HQ - KYC Identity Inspection Terminal 2', '127.0.0.1/32', 'HW-OPS-AA-02-SECURE', true),
    ('WS-OPS-03',  'Operations & KYC', 'Bole Regional Hub - Dispute Resolution Center', '127.0.0.1/32', 'HW-OPS-BOLE-03-SECURE', true),
    ('WS-MOD-01',  'Catalog & Moderation', 'Addis Ababa HQ - Content Moderation Station 1', '127.0.0.1/32', 'HW-MOD-AA-01-SECURE', true),
    ('WS-MOD-02',  'Catalog & Moderation', 'Hawassa Regional Facility - Moderation Desk 2', '127.0.0.1/32', 'HW-MOD-HAW-02-SECURE', true),
    ('WS-SUP-01',  'Customer Support', 'Addis Ababa HQ - Support Desk Lead Station', '127.0.0.1/32', 'HW-SUP-AA-01-SECURE', true),
    ('WS-SUP-02',  'Customer Support', 'Dire Dawa Regional Support Center', '127.0.0.1/32', 'HW-SUP-DD-02-SECURE', true)
ON CONFLICT (code) DO UPDATE
SET facility_location = EXCLUDED.facility_location, department = EXCLUDED.department;


-- Migration 066: Enterprise Sub-Security Separation and Real-Time Admin Telemetry
-- National-scale financial and administrative governance for HUNTIQ

-- 1. Create Sub-Security Zones table
CREATE TABLE IF NOT EXISTS public.admin_security_zones (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT DEFAULT '',
    required_role VARCHAR(50) NOT NULL DEFAULT 'security_admin',
    ip_whitelist TEXT[] DEFAULT '{}',
    require_trusted_device BOOLEAN NOT NULL DEFAULT true,
    require_passkey BOOLEAN NOT NULL DEFAULT false,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 2. Create Sub-Security Zone Assignments table
CREATE TABLE IF NOT EXISTS public.admin_security_zone_assignments (
    id SERIAL PRIMARY KEY,
    zone_id INT NOT NULL REFERENCES public.admin_security_zones(id) ON DELETE CASCADE,
    admin_id INT NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    granted_by INT REFERENCES public.users(id) ON DELETE SET NULL,
    granted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ,
    notes TEXT DEFAULT '',
    CONSTRAINT uq_admin_security_zone UNIQUE (zone_id, admin_id)
);

CREATE INDEX IF NOT EXISTS idx_sec_zone_assign_admin ON public.admin_security_zone_assignments(admin_id);
CREATE INDEX IF NOT EXISTS idx_sec_zone_assign_zone ON public.admin_security_zone_assignments(zone_id);

-- 3. Enhance admin_sessions and admin_logs with geographic and device fingerprint metadata if missing
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'admin_sessions' AND column_name = 'geo_location'
    ) THEN
        ALTER TABLE public.admin_sessions ADD COLUMN geo_location VARCHAR(100) DEFAULT 'Ethiopia / Addis Ababa Metro';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'admin_sessions' AND column_name = 'device_fingerprint'
    ) THEN
        ALTER TABLE public.admin_sessions ADD COLUMN device_fingerprint VARCHAR(128);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'admin_logs' AND column_name = 'device_id'
    ) THEN
        ALTER TABLE public.admin_logs ADD COLUMN device_id VARCHAR(64);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'admin_logs' AND column_name = 'session_id'
    ) THEN
        ALTER TABLE public.admin_logs ADD COLUMN session_id INT;
    END IF;
END $$;

-- 4. Seed Canonical Sub-Security Zones
INSERT INTO public.admin_security_zones (code, name, description, required_role, require_trusted_device, require_passkey)
VALUES 
('SOC_DEFENSE', 'SOC Threat & Attack Defense Zone', 'Perimeter intrusion detection, DDoS mitigation, IP quarantine, and live threat telemetry.', 'ciso', true, true),
('FRAUD_AML', 'Fraud & Financial AML Investigation Zone', 'Suspicious transaction pattern analysis, bank ledger anomaly detection, and account freeze.', 'ciso', true, false),
('KYC_COMPLIANCE', 'Identity, KYC & FIDA Regulatory Zone', 'Verification of business licenses, taxpayer identification, and citizen digital ID records.', 'security_admin', true, false),
('GATEWAY_OPS', 'Payment Gateway & Telecom Operations Zone', 'Telebirr API gateway health, CBE Birr integration monitor, and SMS OTP dispatch infrastructure.', 'ciso', true, true),
('DISPUTE_ESCROW', 'Dispute Resolution & Escrow Audit Zone', 'Buyer-seller arbitration, escrow funds audit, and manual settlement reconciliation.', 'security_admin', false, false)
ON CONFLICT (code) DO NOTHING;

-- 5. Seed initial zone assignments for CISO (ID 206), Security Admin (ID 207), SOC Analyst (ID 208), Fraud Investigator (ID 209), Compliance Auditor (ID 210)
INSERT INTO public.admin_security_zone_assignments (zone_id, admin_id, granted_by, notes)
SELECT z.id, u.id, 202, 'Initial country-level security governance assignment'
FROM public.admin_security_zones z
CROSS JOIN public.users u
WHERE (z.code = 'SOC_DEFENSE' AND u.id IN (206, 207, 208))
   OR (z.code = 'FRAUD_AML' AND u.id IN (206, 209, 210))
   OR (z.code = 'KYC_COMPLIANCE' AND u.id IN (206, 207, 210, 222))
   OR (z.code = 'GATEWAY_OPS' AND u.id IN (206, 207))
   OR (z.code = 'DISPUTE_ESCROW' AND u.id IN (206, 207, 224, 225))
ON CONFLICT (zone_id, admin_id) DO NOTHING;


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
