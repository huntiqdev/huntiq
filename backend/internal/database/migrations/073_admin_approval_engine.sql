-- Central, database-backed approval records for high-impact administrative
-- actions. Approval completion records authorization evidence only; each
-- domain operation must still consume that approval transactionally.

CREATE TABLE IF NOT EXISTS admin_approval_policies (
    action_key TEXT PRIMARY KEY,
    target_type TEXT NOT NULL CHECK (length(target_type) BETWEEN 1 AND 80),
    request_permission TEXT NOT NULL,
    approval_permission TEXT NOT NULL,
    risk_level TEXT NOT NULL CHECK (risk_level IN ('high', 'critical')),
    required_approvals SMALLINT NOT NULL CHECK (required_approvals BETWEEN 2 AND 3),
    version INTEGER NOT NULL DEFAULT 1 CHECK (version > 0),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    updated_by INT REFERENCES users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO admin_approval_policies
    (action_key, target_type, request_permission, approval_permission, risk_level, required_approvals)
VALUES
    ('finance.refund.execute', 'refund_request', 'finance.refunds.request', 'finance.refunds.approve', 'critical', 2),
    ('finance.adjustment.create', 'financial_adjustment', 'finance.adjustments.request', 'finance.adjustments.approve', 'critical', 2),
    ('admin.role.elevate', 'admin_account', 'admin.roles.request', 'admin.roles.approve', 'high', 2),
    ('security.policy.change', 'security_policy', 'security.policy.request', 'security.policy.approve', 'high', 2),
    ('accounts.mass_restrict', 'account_batch', 'accounts.restrictions.request', 'accounts.restrictions.approve', 'high', 2),
    ('identity.override', 'identity_case', 'identity.override.request', 'identity.override.approve', 'high', 2),
    ('platform.data.destroy', 'data_operation', 'platform.data.destroy.request', 'platform.data.destroy.approve', 'critical', 2)
ON CONFLICT (action_key) DO NOTHING;

CREATE TABLE IF NOT EXISTS admin_approval_requests (
    id BIGSERIAL PRIMARY KEY,
    action_key TEXT NOT NULL REFERENCES admin_approval_policies(action_key) ON DELETE RESTRICT,
    policy_version INTEGER NOT NULL CHECK (policy_version > 0),
    requester_admin_id INT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    target_type TEXT NOT NULL CHECK (length(target_type) BETWEEN 1 AND 80),
    target_id TEXT NOT NULL CHECK (length(target_id) BETWEEN 1 AND 160),
    reason TEXT NOT NULL CHECK (length(reason) BETWEEN 5 AND 2000),
    evidence JSONB NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(evidence) = 'array'),
    risk_level TEXT NOT NULL CHECK (risk_level IN ('high', 'critical')),
    request_permission TEXT NOT NULL,
    approval_permission TEXT NOT NULL,
    required_approvals SMALLINT NOT NULL CHECK (required_approvals BETWEEN 2 AND 3),
    approval_count SMALLINT NOT NULL DEFAULT 0 CHECK (approval_count BETWEEN 0 AND required_approvals),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'cancelled', 'consumed')),
    correlation_id TEXT NOT NULL UNIQUE CHECK (length(correlation_id) BETWEEN 16 AND 64),
    idempotency_key TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    result JSONB NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(result) = 'object'),
    UNIQUE (requester_admin_id, idempotency_key),
    CHECK ((status = 'pending' AND resolved_at IS NULL) OR (status <> 'pending' AND resolved_at IS NOT NULL)),
    CHECK (status <> 'approved' OR approval_count >= required_approvals)
);

CREATE INDEX IF NOT EXISTS idx_admin_approval_requests_status_created
    ON admin_approval_requests(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_admin_approval_requests_requester_created
    ON admin_approval_requests(requester_admin_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_admin_approval_requests_action_status
    ON admin_approval_requests(action_key, status, created_at DESC);

CREATE TABLE IF NOT EXISTS admin_approval_decisions (
    id BIGSERIAL PRIMARY KEY,
    request_id BIGINT NOT NULL REFERENCES admin_approval_requests(id) ON DELETE RESTRICT,
    approver_admin_id INT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    decision TEXT NOT NULL CHECK (decision IN ('approve', 'reject')),
    reason TEXT NOT NULL CHECK (length(reason) BETWEEN 5 AND 2000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (request_id, approver_admin_id)
);

CREATE INDEX IF NOT EXISTS idx_admin_approval_decisions_request
    ON admin_approval_decisions(request_id, created_at);

CREATE OR REPLACE FUNCTION prevent_admin_approval_self_decision()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM admin_approval_requests r
        WHERE r.id = NEW.request_id AND r.requester_admin_id = NEW.approver_admin_id
    ) THEN
        RAISE EXCEPTION 'requesters cannot decide their own approval requests';
    END IF;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS trg_admin_approval_no_self_decision ON admin_approval_decisions;
CREATE TRIGGER trg_admin_approval_no_self_decision
    BEFORE INSERT ON admin_approval_decisions
    FOR EACH ROW EXECUTE FUNCTION prevent_admin_approval_self_decision();

CREATE OR REPLACE FUNCTION protect_admin_approval_decision_history()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'approval decision history is append-only';
END;
$$;

DROP TRIGGER IF EXISTS trg_admin_approval_decisions_append_only ON admin_approval_decisions;
CREATE TRIGGER trg_admin_approval_decisions_append_only
    BEFORE UPDATE OR DELETE ON admin_approval_decisions
    FOR EACH ROW EXECUTE FUNCTION protect_admin_approval_decision_history();

COMMENT ON TABLE admin_approval_policies IS
    'Versioned server-side risk and approval-count policy. Policy updates must be performed through a separately authorized, audited governance workflow.';
COMMENT ON TABLE admin_approval_requests IS
    'High-risk administrative approval requests. Approved records are authorization evidence and do not execute the target operation.';
COMMENT ON TABLE admin_approval_decisions IS
    'Append-only individual approval decisions; the requester cannot decide their own request.';
