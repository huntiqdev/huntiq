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
