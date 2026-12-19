-- Central PostgreSQL authority for one active authenticated session per account.
-- Legacy refresh/admin session rows are intentionally left in place until the first
-- successful login replaces them; tokens without an auth_session_id_hash are rejected.
CREATE TABLE IF NOT EXISTS user_auth_sessions (
    user_id integer PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    session_id_hash character varying(64) NOT NULL UNIQUE,
    generation bigint NOT NULL DEFAULT 1,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    expires_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);

ALTER TABLE user_refresh_tokens
    ADD COLUMN IF NOT EXISTS auth_session_id_hash character varying(64);
ALTER TABLE admin_sessions
    ADD COLUMN IF NOT EXISTS auth_session_id_hash character varying(64);

CREATE INDEX IF NOT EXISTS idx_user_refresh_tokens_auth_session
    ON user_refresh_tokens (user_id, auth_session_id_hash)
    WHERE is_revoked IS FALSE;
CREATE INDEX IF NOT EXISTS idx_admin_sessions_auth_session
    ON admin_sessions (user_id, auth_session_id_hash)
    WHERE revoked_at IS NULL;
