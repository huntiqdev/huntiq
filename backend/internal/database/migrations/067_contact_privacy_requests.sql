-- Owner-controlled contact visibility and auditable phone access requests.
-- Existing phone visibility is not migrated to public: disclosure now requires owner opt-in.

CREATE TABLE IF NOT EXISTS user_contact_preferences (
    user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    phone_visibility VARCHAR(16) NOT NULL DEFAULT 'private'
        CHECK (phone_visibility IN ('private', 'approval', 'public')),
    phone_request_requires_verified BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS contact_requests (
    id BIGSERIAL PRIMARY KEY,
    owner_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    requester_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id INTEGER REFERENCES products(id) ON DELETE SET NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected', 'revoked', 'expired')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '7 days'),
    CHECK (owner_id <> requester_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_contact_requests_pending
    ON contact_requests (owner_id, requester_id, COALESCE(product_id, 0))
    WHERE status = 'pending';

CREATE INDEX IF NOT EXISTS idx_contact_requests_owner_status
    ON contact_requests (owner_id, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_contact_requests_requester
    ON contact_requests (requester_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_contact_requests_expiry
    ON contact_requests (expires_at)
    WHERE status IN ('pending', 'approved');
