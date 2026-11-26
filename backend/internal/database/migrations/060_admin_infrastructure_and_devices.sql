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
