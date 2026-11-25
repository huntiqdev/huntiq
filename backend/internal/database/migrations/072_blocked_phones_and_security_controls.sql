-- ============================================================================
-- 072_blocked_phones_and_security_controls.sql
-- Table: blocked_phones
-- Restricts abusive phone numbers that exceed 5 OTP requests or violate security policy.
-- ============================================================================

CREATE TABLE IF NOT EXISTS blocked_phones (
    phone VARCHAR(50) PRIMARY KEY,
    reason TEXT NOT NULL DEFAULT 'Exceeded maximum allowed OTP requests (5 limit)',
    blocked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    unblocked_at TIMESTAMPTZ,
    is_blocked BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX IF NOT EXISTS idx_blocked_phones_active ON blocked_phones (phone) WHERE is_blocked = TRUE;
