-- ============================================================================
-- 072_otp_security_and_blocked_phones.sql
-- Unified OTP Rate Limiting, Verification Tracking & Permanent Phone Blacklist
-- Consolidates OTP security controls, attempt tracking, and permanent phone blocking.
-- ============================================================================

-- Table 1: blocked_phones
-- Restricts abusive phone numbers that exceed 5 OTP requests or violate platform policies.
CREATE TABLE IF NOT EXISTS blocked_phones (
    phone VARCHAR(50) PRIMARY KEY,
    reason TEXT NOT NULL DEFAULT 'Exceeded maximum allowed OTP requests (5 limit)',
    blocked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    unblocked_at TIMESTAMPTZ,
    is_blocked BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX IF NOT EXISTS idx_blocked_phones_active ON blocked_phones (phone) WHERE is_blocked = TRUE;

COMMENT ON TABLE blocked_phones IS 'Permanent and temporary blacklisted phone numbers blocked due to abuse or security limit triggers.';
COMMENT ON COLUMN blocked_phones.phone IS 'E.164 or Ethiopian national format phone number.';
COMMENT ON COLUMN blocked_phones.reason IS 'Reason for blacklisting/blocking.';
COMMENT ON COLUMN blocked_phones.is_blocked IS 'True if currently actively blocked.';

-- Table 2: otp_attempt_tracking
-- Tracks OTP verification attempts per phone number with 24-hour block threshold.
CREATE TABLE IF NOT EXISTS otp_attempt_tracking (
    id SERIAL PRIMARY KEY,
    phone VARCHAR(20) NOT NULL UNIQUE,
    attempt_count INT DEFAULT 0,
    last_attempt_at TIMESTAMPTZ,
    blocked_until TIMESTAMPTZ,
    first_attempt_at TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_otp_tracking_phone ON otp_attempt_tracking(phone);
CREATE INDEX IF NOT EXISTS idx_otp_tracking_blocked ON otp_attempt_tracking(blocked_until) WHERE blocked_until IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_otp_tracking_active ON otp_attempt_tracking(attempt_count) WHERE attempt_count > 0;

COMMENT ON TABLE otp_attempt_tracking IS 'Tracks OTP verification attempts per phone number to prevent abuse. Blocks phone for 24 hours after 5 failed attempts.';
COMMENT ON COLUMN otp_attempt_tracking.attempt_count IS 'Number of failed OTP attempts. Resets to 0 on successful verification.';
COMMENT ON COLUMN otp_attempt_tracking.blocked_until IS 'Timestamp when the phone block expires. NULL if not blocked.';
COMMENT ON COLUMN otp_attempt_tracking.last_attempt_at IS 'Timestamp of the most recent OTP attempt.';


-- OTP Rate Limiting & Phone Blocking System
-- Tracks OTP attempts per phone number and enforces 5-attempt limit with 24-hour block

CREATE TABLE IF NOT EXISTS otp_attempt_tracking (
    id SERIAL PRIMARY KEY,
    phone VARCHAR(20) NOT NULL UNIQUE,
    attempt_count INT DEFAULT 0,
    last_attempt_at TIMESTAMPTZ,
    blocked_until TIMESTAMPTZ,
    first_attempt_at TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Index for fast phone lookups
CREATE INDEX IF NOT EXISTS idx_otp_tracking_phone ON otp_attempt_tracking(phone);

-- Index for blocked phone queries
CREATE INDEX IF NOT EXISTS idx_otp_tracking_blocked ON otp_attempt_tracking(blocked_until) WHERE blocked_until IS NOT NULL;

-- Index for active attempts
CREATE INDEX IF NOT EXISTS idx_otp_tracking_active ON otp_attempt_tracking(attempt_count) WHERE attempt_count > 0;

COMMENT ON TABLE otp_attempt_tracking IS 'Tracks OTP verification attempts per phone number to prevent abuse. Blocks phone for 24 hours after 5 failed attempts.';
COMMENT ON COLUMN otp_attempt_tracking.attempt_count IS 'Number of failed OTP attempts. Resets to 0 on successful verification.';
COMMENT ON COLUMN otp_attempt_tracking.blocked_until IS 'Timestamp when the phone block expires. NULL if not blocked.';
COMMENT ON COLUMN otp_attempt_tracking.last_attempt_at IS 'Timestamp of the most recent OTP attempt.';
