-- Prompt B: keep user claims, simulator references, and real provider references distinct.

ALTER TABLE payment_orders
    ADD COLUMN IF NOT EXISTS simulator_tx_id VARCHAR(128),
    ADD COLUMN IF NOT EXISTS simulator_display_reference VARCHAR(128),
    ADD COLUMN IF NOT EXISTS user_submitted_reference VARCHAR(128),
    ADD COLUMN IF NOT EXISTS settlement_reference VARCHAR(128),
    ADD COLUMN IF NOT EXISTS verification_source VARCHAR(40);

CREATE UNIQUE INDEX IF NOT EXISTS idx_payment_orders_simulator_tx_id
    ON payment_orders (simulator_tx_id)
    WHERE simulator_tx_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_payment_orders_user_reference
    ON payment_orders (user_submitted_reference)
    WHERE user_submitted_reference IS NOT NULL;

CREATE TABLE IF NOT EXISTS payment_simulator_decisions (
    id BIGSERIAL PRIMARY KEY,
    payment_order_id INTEGER NOT NULL REFERENCES payment_orders(id) ON DELETE RESTRICT,
    order_id VARCHAR(64) NOT NULL REFERENCES payment_orders(order_id) ON DELETE RESTRICT,
    action VARCHAR(16) NOT NULL CHECK (action IN ('approved', 'rejected', 'expired')),
    simulator_tx_id VARCHAR(128),
    display_reference VARCHAR(128),
    reason TEXT NOT NULL,
    actor_admin_id INTEGER NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    correlation_id VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (payment_order_id)
);

CREATE INDEX IF NOT EXISTS idx_payment_simulator_decisions_actor
    ON payment_simulator_decisions (actor_admin_id, created_at DESC);

CREATE OR REPLACE FUNCTION prevent_payment_simulator_decision_mutation()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'payment simulator decisions are append-only';
END;
$$;

DROP TRIGGER IF EXISTS payment_simulator_decisions_no_update ON payment_simulator_decisions;
CREATE TRIGGER payment_simulator_decisions_no_update
    BEFORE UPDATE OR DELETE ON payment_simulator_decisions
    FOR EACH ROW EXECUTE FUNCTION prevent_payment_simulator_decision_mutation();

COMMENT ON TABLE payment_simulator_decisions IS
    'Append-only, development-only decisions for explicitly marked simulator payment orders. Never evidence of real funds received.';
COMMENT ON COLUMN payment_orders.provider_tx_id IS
    'Provider-issued transaction reference only; simulator and user-submitted references use separate columns.';
