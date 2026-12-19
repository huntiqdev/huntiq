-- User-submitted references are claims only. Finance may resolve a case only
-- after recording independent provider or settlement evidence and a second
-- administrator reviews it.

CREATE TABLE IF NOT EXISTS payment_verification_cases (
    id BIGSERIAL PRIMARY KEY,
    payment_order_id INT NOT NULL REFERENCES payment_orders(id) ON DELETE RESTRICT,
    order_id VARCHAR(64) NOT NULL REFERENCES payment_orders(order_id) ON DELETE RESTRICT,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    provider_code VARCHAR(50) NOT NULL,
    submitted_reference VARCHAR(128) NOT NULL CHECK (length(btrim(submitted_reference)) BETWEEN 1 AND 128),
    reference_normalized VARCHAR(128) NOT NULL,
    duplicate_of_case_id BIGINT REFERENCES payment_verification_cases(id) ON DELETE RESTRICT,
    status VARCHAR(32) NOT NULL DEFAULT 'awaiting_investigation'
        CHECK (status IN ('awaiting_investigation', 'evidence_recorded', 'verified', 'rejected')),
    investigation_notes TEXT NOT NULL DEFAULT '',
    evidence_source VARCHAR(32),
    evidence_reference VARCHAR(500),
    verified_amount NUMERIC(12,2),
    verified_currency VARCHAR(10),
    provider_transaction_id VARCHAR(128),
    investigator_admin_id INT REFERENCES users(id) ON DELETE RESTRICT,
    reviewer_admin_id INT REFERENCES users(id) ON DELETE RESTRICT,
    decision_reason TEXT NOT NULL DEFAULT '',
    correlation_id VARCHAR(64) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (evidence_source IS NULL OR evidence_source IN ('provider_query', 'settlement_record')),
    CHECK (status <> 'evidence_recorded' OR (
        evidence_source IS NOT NULL AND evidence_reference IS NOT NULL AND
        verified_amount IS NOT NULL AND verified_currency IS NOT NULL AND
        provider_transaction_id IS NOT NULL AND investigator_admin_id IS NOT NULL
    )),
    CHECK (status <> 'verified' OR (
        reviewer_admin_id IS NOT NULL AND investigator_admin_id IS NOT NULL AND
        reviewer_admin_id <> investigator_admin_id AND decision_reason <> ''
    ))
);

CREATE INDEX IF NOT EXISTS idx_payment_verification_cases_status_created
    ON payment_verification_cases(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_payment_verification_cases_user_created
    ON payment_verification_cases(user_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_payment_verification_cases_one_open_per_order
    ON payment_verification_cases(payment_order_id)
    WHERE status IN ('awaiting_investigation', 'evidence_recorded');

-- The first claimant is retained for duplicate detection. Duplicate user
-- submissions are recorded as cases but cannot displace the first claim.
CREATE TABLE IF NOT EXISTS payment_manual_reference_claims (
    provider_code VARCHAR(50) NOT NULL,
    reference_normalized VARCHAR(128) NOT NULL,
    first_case_id BIGINT NOT NULL REFERENCES payment_verification_cases(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(provider_code, reference_normalized)
);

CREATE TABLE IF NOT EXISTS payment_verification_events (
    id BIGSERIAL PRIMARY KEY,
    case_id BIGINT NOT NULL REFERENCES payment_verification_cases(id) ON DELETE RESTRICT,
    event_type VARCHAR(40) NOT NULL CHECK (event_type IN ('reference_submitted', 'evidence_recorded', 'verified', 'rejected')),
    actor_user_id INT REFERENCES users(id) ON DELETE RESTRICT,
    actor_admin_id INT REFERENCES users(id) ON DELETE RESTRICT,
    details JSONB NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(details) = 'object'),
    correlation_id VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK ((actor_user_id IS NULL) <> (actor_admin_id IS NULL))
);

CREATE INDEX IF NOT EXISTS idx_payment_verification_events_case
    ON payment_verification_events(case_id, created_at);

CREATE OR REPLACE FUNCTION prevent_payment_verification_event_mutation()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'payment verification events are append-only';
END;
$$;

DROP TRIGGER IF EXISTS payment_verification_events_no_update ON payment_verification_events;
CREATE TRIGGER payment_verification_events_no_update
    BEFORE UPDATE OR DELETE ON payment_verification_events
    FOR EACH ROW EXECUTE FUNCTION prevent_payment_verification_event_mutation();

COMMENT ON TABLE payment_verification_cases IS
    'Finance exception cases. A submitted user reference is an unverified claim and cannot itself confirm payment.';
COMMENT ON TABLE payment_verification_events IS
    'Append-only user and finance audit history for payment verification exceptions.';
