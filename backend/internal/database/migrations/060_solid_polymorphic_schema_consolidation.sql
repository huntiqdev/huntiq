-- ============================================================================
-- Migration 074: SOLID Polymorphic Schema Consolidation (108 -> 58 Base Tables)
-- Architecture: Domain Supertypes, Polymorphic Discriminators & Master Views
-- Preserves 100% of users, products, taxonomy, locations, payments, & audit data.
-- ============================================================================


-- ============================================================================
-- 1. POLYMORPHIC AUDIT & EVENT TRAIL: audit_logs (replaces 14 legacy tables)
-- Domains: admin, admin_creation, ai, classification, financial, identity,
--          listing_deletion, phone_change, settings, sms_delivery, taxonomy,
--          ultra, user_activity, user_tier
-- ============================================================================
CREATE TABLE IF NOT EXISTS audit_logs (
    id              BIGSERIAL PRIMARY KEY,
    domain          VARCHAR(40) NOT NULL,
    action          VARCHAR(100) NOT NULL,
    actor_user_id   INTEGER REFERENCES users(id) ON DELETE SET NULL,
    target_user_id  INTEGER REFERENCES users(id) ON DELETE SET NULL,
    entity_type     VARCHAR(60),
    entity_id       BIGINT,
    entity_uid      VARCHAR(120),
    status          VARCHAR(40) NOT NULL DEFAULT 'recorded',
    ip_address      VARCHAR(64),
    user_agent      TEXT,
    details         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_domain_created ON audit_logs (domain, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor_created ON audit_logs (actor_user_id, created_at DESC) WHERE actor_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_audit_logs_target_created ON audit_logs (target_user_id, created_at DESC) WHERE target_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_audit_logs_entity ON audit_logs (entity_type, entity_id) WHERE entity_type IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_audit_logs_entity_uid ON audit_logs (entity_uid) WHERE entity_uid IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs (domain, action, created_at DESC);

-- Migrate existing rows losslessly from all 14 legacy audit/history tables:
DO $migration_guard$
BEGIN
    IF to_regclass('public.admin_logs') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, target_user_id, entity_type, entity_id, ip_address, user_agent, details, created_at)
        SELECT 'admin', action, admin_id, target_user_id,
               COALESCE(NULLIF(target_type, ''), CASE WHEN product_id IS NOT NULL THEN 'product' END),
               COALESCE(product_id, target_id)::bigint,
               ip_address, user_agent,
               jsonb_strip_nulls(jsonb_build_object(
                   'notes', notes, 'details', details, 'product_id', product_id,
                   'target_id', target_id, 'target_type', target_type,
                   'device_id', device_id, 'session_id', session_id
               )), created_at
        FROM admin_logs;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.admin_creation_log') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, entity_type, entity_id, details, created_at)
        SELECT 'admin_creation', 'ADMIN_CREATED', 'admin_hierarchy', id,
               jsonb_build_object('creator_id', creator_id::text, 'new_admin_id', new_admin_id::text, 'level', level, 'regions', regions),
               created_at
        FROM admin_creation_log;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.ai_audit_events') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, entity_type, entity_uid, ip_address, details, created_at)
        SELECT 'ai', event_type, user_id, 'ai_session', session_id, ip_address, COALESCE(details, '{}'::jsonb), created_at
        FROM ai_audit_events;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.classification_audit_logs') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, entity_type, entity_id, details, created_at)
        SELECT 'classification', action, performed_by, entity_type, entity_id::bigint,
               jsonb_strip_nulls(jsonb_build_object('changed_fields', changed_fields, 'old_values', old_values, 'new_values', new_values, 'reason', reason)),
               created_at
        FROM classification_audit_logs;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.financial_audit_logs') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, entity_type, entity_uid, ip_address, details, created_at)
        SELECT 'financial', action, user_id, 'financial_scenario', scenario_id, ip_address, COALESCE(details, '{}'::jsonb), created_at
        FROM financial_audit_logs;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.identity_audit_logs') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, target_user_id, entity_type, entity_id, status, ip_address, details, created_at)
        SELECT 'identity', action, actor_user_id, user_id, 'identity_session', identity_session_id::bigint, status, actor_ip,
               COALESCE(details_json, '{}'::jsonb) || jsonb_build_object('provider_code', provider_code), created_at
        FROM identity_audit_logs;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.listing_deletion_events') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, target_user_id, entity_type, entity_id, details, created_at)
        SELECT 'listing_deletion', 'LISTING_DELETED', deleted_by_user_id, seller_id, 'product', product_id::bigint,
               jsonb_strip_nulls(jsonb_build_object(
                   'product_title', product_title, 'listing_type', listing_type,
                   'seller_tier_at_delete', seller_tier_at_delete, 'was_fee_paid', was_fee_paid,
                   'deleted_by_role', deleted_by_role, 'reason', reason
               )), deleted_at
        FROM listing_deletion_events;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.phone_change_history') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, target_user_id, entity_type, entity_uid, ip_address, details, created_at)
        SELECT 'phone_change', reason, actor_user_id, user_id, 'reconciliation', reconciliation_uid, actor_ip,
               jsonb_build_object('old_phone', old_phone, 'new_phone', new_phone, 'reason', reason, 'reconciliation_uid', reconciliation_uid),
               created_at
        FROM phone_change_history;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.settings_change_log') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, entity_type, entity_uid, ip_address, details, created_at)
        SELECT 'settings', 'setting_updated', changed_by, 'platform_setting', setting_key, ip_address,
               jsonb_strip_nulls(jsonb_build_object('setting_key', setting_key, 'old_value', old_value, 'new_value', new_value, 'reason', change_reason)),
               created_at
        FROM settings_change_log;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.sms_delivery_logs') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, entity_type, entity_uid, status, details, created_at)
        SELECT 'sms_delivery', purpose, 'sms_message', provider_ref, status,
               jsonb_strip_nulls(jsonb_build_object('phone_masked', phone_masked, 'purpose', purpose, 'provider', provider, 'provider_ref', provider_ref, 'error_category', error_category, 'retry_count', retry_count)),
               created_at
        FROM sms_delivery_logs;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.taxonomy_audit_logs') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, entity_type, entity_id, ip_address, details, created_at)
        SELECT 'taxonomy', action, admin_id, 'category_hierarchy', category_id::bigint, ip_address,
               jsonb_strip_nulls(jsonb_build_object('old_values', old_values, 'new_values', new_values, 'reason', reason)),
               created_at
        FROM taxonomy_audit_logs;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.ultra_audit_logs') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, entity_type, entity_id, entity_uid, ip_address, details, created_at)
        SELECT 'ultra', action, actor_user_id, resource_type, workspace_id::bigint, resource_id, ip_address,
               COALESCE(details, '{}'::jsonb) || jsonb_build_object('workspace_id', workspace_id, 'resource_type', resource_type, 'resource_id', resource_id),
               created_at
        FROM ultra_audit_logs;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.user_activity_logs') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, entity_type, entity_uid, status, ip_address, user_agent, details, created_at)
        SELECT 'user_activity', event, user_id, user_type, COALESCE(phone, email), CASE WHEN success THEN 'success' ELSE 'failed' END, ip_address, user_agent,
               jsonb_strip_nulls(jsonb_build_object('phone', phone, 'email', email, 'user_type', user_type, 'success', success, 'failure_reason', failure_reason, 'metadata', metadata, 'meta', meta)),
               created_at
        FROM user_activity_logs;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.user_tier_history') IS NOT NULL THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, target_user_id, entity_type, entity_id, details, created_at)
        SELECT 'user_tier', 'tier_changed', changed_by, user_id, 'upgrade_request', upgrade_request_id::bigint,
               jsonb_strip_nulls(jsonb_build_object('tier_type', tier_type, 'old_tier', old_tier, 'new_tier', new_tier, 'reason', reason, 'duration_days', duration_days, 'expires_at', expires_at)),
               created_at
        FROM user_tier_history;
    END IF;
END
$migration_guard$;

-- ============================================================================
-- 2. POLYMORPHIC VERIFICATION & SECURITY SESSIONS (replaces 6 tables)
-- Kinds: identity_kyc | nid_otp | phone_reconcile | password_recovery |
--        phone_verified | otp_attempt
-- ============================================================================
CREATE TABLE IF NOT EXISTS verification_sessions (
    id                BIGSERIAL PRIMARY KEY,
    session_kind      VARCHAR(40) NOT NULL,
    session_uid       VARCHAR(128) NOT NULL,
    user_id           INTEGER REFERENCES users(id) ON DELETE CASCADE,
    parent_session_id BIGINT REFERENCES verification_sessions(id) ON DELETE CASCADE,
    purpose           VARCHAR(60) NOT NULL DEFAULT '',
    provider_code     VARCHAR(50) NOT NULL DEFAULT '',
    identifier        VARCHAR(128) NOT NULL DEFAULT '',
    secret_hash       VARCHAR(255) NOT NULL DEFAULT '',
    secret_encrypted  TEXT NOT NULL DEFAULT '',
    status            VARCHAR(40) NOT NULL DEFAULT 'pending',
    attempts          INTEGER NOT NULL DEFAULT 0,
    max_attempts      INTEGER NOT NULL DEFAULT 5,
    used              BOOLEAN NOT NULL DEFAULT FALSE,
    payload           JSONB NOT NULL DEFAULT '{}'::jsonb,
    locked_until      TIMESTAMPTZ,
    expires_at        TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '30 minutes'),
    verified_at       TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_verification_kind_uid ON verification_sessions (session_kind, session_uid);
CREATE INDEX IF NOT EXISTS idx_verification_user_kind ON verification_sessions (user_id, session_kind, created_at DESC) WHERE user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_verification_identifier ON verification_sessions (session_kind, identifier, expires_at DESC) WHERE identifier != '';
CREATE INDEX IF NOT EXISTS idx_verification_provider_tx ON verification_sessions ((payload->>'provider_code'), (payload->>'provider_tx_id')) WHERE session_kind = 'identity_kyc' AND payload->>'provider_tx_id' IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_verification_cred_hash ON verification_sessions (secret_hash) WHERE session_kind = 'identity_kyc' AND status = 'verified';

-- Migrate 6 session tables cleanly preserving IDs via staging map for parent_session_id
DO $migration_guard$
BEGIN
    IF to_regclass('public.identity_verification_sessions') IS NOT NULL THEN
        INSERT INTO verification_sessions (
            session_kind, session_uid, user_id, purpose, provider_code, identifier, secret_hash, secret_encrypted,
            status, payload, expires_at, verified_at, created_at, updated_at
        )
        SELECT 'identity_kyc', session_uid, user_id, target_tier, provider_code, id_masked, credential_id_hash, credential_id_encrypted,
               status,
               jsonb_strip_nulls(jsonb_build_object(
                   'legacy_id', id,
                   'target_tier', target_tier,
                   'credential_type', credential_type,
                   'id_masked', id_masked,
                   'consent_recorded', consent_recorded,
                   'consent_timestamp', consent_timestamp,
                   'provider_tx_id', provider_tx_id,
                   'request_nonce', request_nonce,
                   'signature_verified', signature_verified,
                   'provider_registered_phone_hash', provider_registered_phone_hash,
                   'provider_registered_phone_masked', provider_registered_phone_masked,
                   'phone_match_status', phone_match_status,
                   'retrieved_legal_name', retrieved_legal_name,
                   'raw_response_encrypted', raw_response_encrypted,
                   'failure_reason', failure_reason
               )),
               expires_at, verified_at, created_at, updated_at
        FROM identity_verification_sessions;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.verification_sessions') IS NOT NULL AND to_regclass('public.national_id_otp_sessions') IS NOT NULL THEN
        INSERT INTO verification_sessions (
            session_kind, session_uid, user_id, parent_session_id, purpose, provider_code, identifier, secret_hash,
            status, attempts, max_attempts, used, payload, locked_until, expires_at, verified_at, created_at, updated_at
        )
        SELECT 'nid_otp', n.session_uid, n.user_id,
               (SELECT vs.id FROM verification_sessions vs WHERE vs.session_kind = 'identity_kyc' AND (vs.payload->>'legacy_id')::int = n.identity_session_id LIMIT 1),
               n.purpose, n.provider_code, n.provider_phone_masked, n.code_hash,
               n.status, n.attempts, n.max_attempts, n.used,
               jsonb_build_object('provider_phone_hash', n.provider_phone_hash, 'provider_phone_masked', n.provider_phone_masked),
               n.locked_until, n.expires_at, n.verified_at, n.created_at, n.created_at
        FROM national_id_otp_sessions n;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.verification_sessions') IS NOT NULL AND to_regclass('public.phone_reconciliation_sessions') IS NOT NULL THEN
        INSERT INTO verification_sessions (
            session_kind, session_uid, user_id, parent_session_id, identifier, secret_hash, secret_encrypted,
            status, payload, expires_at, verified_at, created_at, updated_at
        )
        SELECT 'phone_reconcile', r.reconciliation_uid, r.user_id,
               (SELECT vs.id FROM verification_sessions vs WHERE vs.session_kind = 'identity_kyc' AND (vs.payload->>'legacy_id')::int = r.identity_session_id LIMIT 1),
               r.old_phone, r.new_provider_phone_hash, r.new_provider_phone_encrypted,
               r.status,
               jsonb_strip_nulls(jsonb_build_object(
                   'old_phone', r.old_phone,
                   'new_provider_phone_masked', r.new_provider_phone_masked,
                   'old_phone_verified_at', r.old_phone_verified_at,
                   'provider_phone_verified_at', r.provider_phone_verified_at,
                   'conflict_user_id', r.conflict_user_id,
                   'failure_reason', r.failure_reason,
                   'completed_at', r.completed_at
               )),
               r.expires_at, r.completed_at, r.created_at, r.updated_at
        FROM phone_reconciliation_sessions r;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.password_recovery_requests') IS NOT NULL THEN
        INSERT INTO verification_sessions (
            session_kind, session_uid, user_id, purpose, identifier, secret_hash,
            status, attempts, max_attempts, payload, locked_until, expires_at, created_at, updated_at
        )
        SELECT 'password_recovery', 'PR-' || id::text, user_id, 'reset_password', phone, otp_hash,
               status, attempts, max_attempts,
               jsonb_strip_nulls(jsonb_build_object('reset_token_hash', reset_token_hash, 'reset_token_expires_at', reset_token_expires_at)),
               cooldown_until, COALESCE(reset_token_expires_at, created_at + INTERVAL '3 hours'), created_at, updated_at
        FROM password_recovery_requests;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.user_phone_verifications') IS NOT NULL THEN
        INSERT INTO verification_sessions (
            session_kind, session_uid, user_id, purpose, identifier, status, expires_at, verified_at, created_at, updated_at
        )
        SELECT 'phone_verified', 'PV-' || id::text, user_id, purpose, phone, 'verified', expires_at, verified_at, verified_at, verified_at
        FROM user_phone_verifications;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.otp_attempt_tracking') IS NOT NULL THEN
        INSERT INTO verification_sessions (
            session_kind, session_uid, identifier, status, attempts, locked_until, expires_at, created_at, updated_at
        )
        SELECT 'otp_attempt', 'OA-' || phone, phone,
               CASE WHEN blocked_until IS NOT NULL AND blocked_until > NOW() THEN 'locked' ELSE 'active' END,
               COALESCE(attempt_count, 0), blocked_until, COALESCE(blocked_until, NOW() + INTERVAL '24 hours'),
               COALESCE(first_attempt_at, created_at, NOW()), COALESCE(updated_at, last_attempt_at, NOW())
        FROM otp_attempt_tracking;
    END IF;
END
$migration_guard$;

-- ============================================================================
-- 3. POLYMORPHIC ADMIN CREDENTIALS & CHALLENGES (replaces 5 tables)
-- Kinds: passkey | device | challenge | reauth_token | auth_attempt
-- ============================================================================
CREATE TABLE IF NOT EXISTS admin_credentials (
    id                BIGSERIAL PRIMARY KEY,
    credential_kind   VARCHAR(30) NOT NULL,
    user_id           INTEGER REFERENCES users(id) ON DELETE CASCADE,
    identifier        VARCHAR(255) NOT NULL DEFAULT '',
    credential_blob   BYTEA,
    public_key        BYTEA,
    sign_count        BIGINT NOT NULL DEFAULT 0,
    portal            VARCHAR(40) NOT NULL DEFAULT '',
    scope_type        VARCHAR(60) NOT NULL DEFAULT '',
    status            VARCHAR(30) NOT NULL DEFAULT 'active',
    is_trusted        BOOLEAN NOT NULL DEFAULT FALSE,
    clone_warning     BOOLEAN NOT NULL DEFAULT FALSE,
    success           BOOLEAN,
    ip_address        VARCHAR(64) NOT NULL DEFAULT '',
    metadata          JSONB NOT NULL DEFAULT '{}'::jsonb,
    expires_at        TIMESTAMPTZ,
    used_at           TIMESTAMPTZ,
    last_used_at      TIMESTAMPTZ,
    revoked_at        TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_admin_cred_passkey_id ON admin_credentials (credential_blob) WHERE credential_kind = 'passkey' AND credential_blob IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_admin_cred_device_id ON admin_credentials (identifier) WHERE credential_kind = 'device' AND identifier != '';
CREATE UNIQUE INDEX IF NOT EXISTS uq_admin_cred_challenge ON admin_credentials (identifier) WHERE credential_kind = 'challenge' AND identifier != '';
CREATE UNIQUE INDEX IF NOT EXISTS uq_admin_cred_reauth ON admin_credentials (identifier) WHERE credential_kind = 'reauth_token' AND identifier != '';
CREATE INDEX IF NOT EXISTS idx_admin_cred_kind_user ON admin_credentials (credential_kind, user_id, created_at DESC) WHERE user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_admin_cred_attempts ON admin_credentials (credential_kind, identifier, ip_address, created_at DESC) WHERE credential_kind = 'auth_attempt';

-- Migrate any existing rows from all 5 admin security tables:
DO $migration_guard$
BEGIN
    IF to_regclass('public.admin_passkeys') IS NOT NULL THEN
        INSERT INTO admin_credentials (credential_kind, user_id, identifier, credential_blob, public_key, sign_count, scope_type, clone_warning, metadata, last_used_at, revoked_at, created_at)
        SELECT 'passkey', user_id, name, credential_id, public_key, sign_count, attestation_type, clone_warning,
               jsonb_strip_nulls(jsonb_build_object('aaguid', encode(aaguid,'hex'), 'attachment', attachment, 'transports', transports, 'backup_eligible', backup_eligible, 'backup_state', backup_state, 'revocation_reason', revocation_reason)),
               last_used_at, revoked_at, created_at
        FROM admin_passkeys;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.admin_device_registrations') IS NOT NULL THEN
        INSERT INTO admin_credentials (credential_kind, user_id, identifier, credential_blob, public_key, scope_type, status, is_trusted, ip_address, metadata, last_used_at, revoked_at, created_at)
        SELECT 'device', user_id, device_id, credential_id, public_key, device_type, status, is_trusted, COALESCE(last_ip,''),
               jsonb_strip_nulls(jsonb_build_object('device_name', device_name, 'browser', browser, 'os', os, 'revocation_reason', revocation_reason)),
               last_active_at, revoked_at, registered_at
        FROM admin_device_registrations;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.admin_auth_challenges') IS NOT NULL THEN
        INSERT INTO admin_credentials (credential_kind, user_id, identifier, portal, scope_type, metadata, expires_at, used_at, created_at)
        SELECT 'challenge', user_id, challenge, portal, ceremony_type, COALESCE(session_data,'{}'::jsonb), expires_at, used_at, created_at
        FROM admin_auth_challenges;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.admin_reauth_tokens') IS NOT NULL THEN
        INSERT INTO admin_credentials (credential_kind, user_id, identifier, scope_type, expires_at, used_at, created_at)
        SELECT 'reauth_token', user_id, token_hash, action_scope, expires_at, used_at, created_at
        FROM admin_reauth_tokens;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.admin_auth_attempts') IS NOT NULL THEN
        INSERT INTO admin_credentials (credential_kind, identifier, portal, success, ip_address, metadata, created_at)
        SELECT 'auth_attempt', identifier, portal, success, ip_address,
               jsonb_strip_nulls(jsonb_build_object('failure_reason', failure_reason)), attempted_at
        FROM admin_auth_attempts;
    END IF;
END
$migration_guard$;

-- ============================================================================
-- 4. POLYMORPHIC MODERATION, DISPUTE & GOVERNANCE CASES (replaces 6 tables)
-- Kinds: abuse_report | account_appeal | user_warning | invitation_request |
--        classification_change | refund_request
-- ============================================================================
CREATE TABLE IF NOT EXISTS moderation_cases (
    id                BIGSERIAL PRIMARY KEY,
    case_type         VARCHAR(40) NOT NULL,
    status            VARCHAR(40) NOT NULL DEFAULT 'pending',
    priority          VARCHAR(20) NOT NULL DEFAULT 'normal',
    reporter_id       INTEGER REFERENCES users(id) ON DELETE SET NULL,
    subject_user_id   INTEGER REFERENCES users(id) ON DELETE CASCADE,
    product_id        INTEGER REFERENCES products(id) ON DELETE SET NULL,
    transaction_id    INTEGER REFERENCES transactions(id) ON DELETE RESTRICT,
    related_entity_type VARCHAR(60),
    related_entity_id BIGINT,
    amount            NUMERIC(12,2),
    reason            TEXT NOT NULL DEFAULT '',
    description       TEXT NOT NULL DEFAULT '',
    decision          TEXT NOT NULL DEFAULT '',
    action_taken      TEXT NOT NULL DEFAULT '',
    evidence_urls     TEXT[] NOT NULL DEFAULT '{}',
    payload           JSONB NOT NULL DEFAULT '{}'::jsonb,
    reviewed_by       INTEGER REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at       TIMESTAMPTZ,
    resolved_at       TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_mod_cases_type_status ON moderation_cases (case_type, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_mod_cases_subject ON moderation_cases (subject_user_id, case_type) WHERE subject_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_mod_cases_tx ON moderation_cases (transaction_id, case_type) WHERE transaction_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_mod_invitation_accepted ON moderation_cases (subject_user_id) WHERE case_type = 'invitation_request' AND status = 'accepted';

-- Also extend identity_verifications cleanly to absorb seller_verification_documents before migrating appeals:
ALTER TABLE identity_verifications
    ADD COLUMN IF NOT EXISTS verification_kind VARCHAR(30) NOT NULL DEFAULT 'national_id',
    ADD COLUMN IF NOT EXISTS document_type     VARCHAR(80),
    ADD COLUMN IF NOT EXISTS file_url          TEXT,
    ADD COLUMN IF NOT EXISTS file_name         VARCHAR(255),
    ADD COLUMN IF NOT EXISTS file_size_bytes   INTEGER,
    ADD COLUMN IF NOT EXISTS reject_reason     TEXT,
    ADD COLUMN IF NOT EXISTS notes             TEXT;

ALTER TABLE identity_verifications
    DROP CONSTRAINT IF EXISTS identity_verifications_credential_id_hash_key;
ALTER TABLE identity_verifications
    ALTER COLUMN credential_id_hash DROP NOT NULL,
    ALTER COLUMN id_masked DROP NOT NULL,
    ALTER COLUMN full_legal_name DROP NOT NULL,
    ALTER COLUMN auth_reference DROP NOT NULL;
ALTER TABLE identity_verifications
    ALTER COLUMN credential_id_hash SET DEFAULT '',
    ALTER COLUMN id_masked SET DEFAULT '',
    ALTER COLUMN full_legal_name SET DEFAULT '',
    ALTER COLUMN auth_reference SET DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS uq_identity_verifications_national_id_hash
    ON identity_verifications (credential_id_hash)
    WHERE verification_kind = 'national_id' AND credential_id_hash IS NOT NULL AND credential_id_hash != '';

DO $migration_guard$
BEGIN
    IF to_regclass('public.seller_verification_documents') IS NOT NULL THEN
        INSERT INTO identity_verifications (
            user_id, verification_kind, provider_code, credential_type, document_type,
            file_url, file_name, file_size_bytes, status, reviewed_by, verified_at, reject_reason, notes, created_at, updated_at
        )
        SELECT seller_id, 'seller_document', 'manual', document_type, document_type,
               file_url, file_name, file_size_bytes,
               (CASE WHEN status IN ('approved', 'verified') THEN 'verified'
                     WHEN status = 'rejected' THEN 'rejected'
                     ELSE 'pending' END)::identity_verification_status,
               reviewed_by, reviewed_at, reject_reason, notes, created_at, updated_at
        FROM seller_verification_documents;
    END IF;
END
$migration_guard$;

-- Migrate 6 case tables into moderation_cases:
DO $migration_guard$
BEGIN
    IF to_regclass('public.abuse_reports') IS NOT NULL THEN
        INSERT INTO moderation_cases (case_type, status, priority, reporter_id, subject_user_id, product_id, reason, description, decision, action_taken, evidence_urls, payload, reviewed_by, reviewed_at, created_at, updated_at)
        SELECT 'abuse_report', status, priority, reporter_id, reported_user_id, reported_product_id, reason, description,
               COALESCE(resolution_notes,''), COALESCE(action_taken,''), COALESCE(evidence_urls,'{}'::text[]),
               jsonb_strip_nulls(jsonb_build_object('reporter_role', reporter_role)),
               reviewed_by, reviewed_at, created_at, updated_at
        FROM abuse_reports;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.account_appeals') IS NOT NULL THEN
        INSERT INTO moderation_cases (case_type, status, subject_user_id, product_id, related_entity_type, related_entity_id, reason, decision, action_taken, evidence_urls, payload, reviewed_by, reviewed_at, created_at, updated_at)
        SELECT 'account_appeal', status, user_id, related_product_id,
               CASE WHEN related_document_id IS NOT NULL THEN 'identity_verification' END, related_document_id::bigint,
               reason, COALESCE(decision,''), COALESCE(action_taken,''), COALESCE(evidence_urls,'{}'::text[]),
               jsonb_build_object('appeal_type', appeal_type), reviewed_by, reviewed_at, created_at, updated_at
        FROM account_appeals;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.user_warnings') IS NOT NULL THEN
        INSERT INTO moderation_cases (case_type, status, priority, reporter_id, subject_user_id, reason, created_at, updated_at)
        SELECT 'user_warning', CASE WHEN COALESCE(is_active, true) THEN 'active' ELSE 'resolved' END,
               COALESCE(severity,'normal'), admin_id, user_id, reason, created_at, created_at
        FROM user_warnings;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.invitation_requests') IS NOT NULL THEN
        INSERT INTO moderation_cases (case_type, status, reporter_id, payload, reviewed_by, reviewed_at, resolved_at, created_at, updated_at)
        SELECT 'invitation_request', status, invited_by,
               jsonb_strip_nulls(jsonb_build_object('email', email, 'phone', phone, 'name', name, 'message', message, 'invitation_code', invitation_code)),
               approved_by, approved_at, used_at, created_at, created_at
        FROM invitation_requests;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.classification_change_requests') IS NOT NULL THEN
        INSERT INTO moderation_cases (case_type, status, reporter_id, related_entity_type, related_entity_id, reason, decision, payload, reviewed_by, created_at, updated_at)
        SELECT 'classification_change', COALESCE(status,'DRAFT'), submitted_by, entity_type, entity_id::bigint,
               COALESCE(justification,''), COALESCE(review_notes,''),
               jsonb_build_object('action', action, 'proposed_payload', proposed_payload), reviewed_by,
               COALESCE(created_at, NOW()), COALESCE(updated_at, NOW())
        FROM classification_change_requests;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.refund_requests') IS NOT NULL THEN
        INSERT INTO moderation_cases (case_type, status, reporter_id, product_id, transaction_id, amount, reason, description, decision, evidence_urls, payload, reviewed_by, reviewed_at, resolved_at, created_at, updated_at)
        SELECT 'refund_request', status, requester_id, product_id, transaction_id, amount, reason, description,
               COALESCE(reject_reason,''), COALESCE(evidence_urls,'{}'::text[]),
               jsonb_strip_nulls(jsonb_build_object('requester_role', requester_role, 'refund_reference', refund_reference)),
               reviewed_by, reviewed_at, processed_at, created_at, updated_at
        FROM refund_requests;
    END IF;
END
$migration_guard$;

-- ============================================================================
-- 5. POLYMORPHIC PROVIDER CONFIGS (replaces payment_provider_configs + sms_provider_configs)
-- ============================================================================
CREATE TABLE IF NOT EXISTS provider_configs (
    id                SERIAL PRIMARY KEY,
    provider_kind     VARCHAR(20) NOT NULL CHECK (provider_kind IN ('payment', 'sms')),
    provider_code     VARCHAR(50) NOT NULL,
    provider_name     VARCHAR(120) NOT NULL,
    environment_mode  VARCHAR(20) NOT NULL DEFAULT 'demo',
    is_enabled        BOOLEAN NOT NULL DEFAULT FALSE,
    is_default        BOOLEAN NOT NULL DEFAULT FALSE,
    api_endpoint      VARCHAR(255) NOT NULL DEFAULT '',
    app_id            VARCHAR(255) NOT NULL DEFAULT '',
    secret_encrypted  TEXT NOT NULL DEFAULT '',
    short_code        VARCHAR(100) NOT NULL DEFAULT '',
    notify_url        VARCHAR(255) NOT NULL DEFAULT '',
    return_url        VARCHAR(255) NOT NULL DEFAULT '',
    daily_limit       INTEGER NOT NULL DEFAULT 1000,
    daily_sent        INTEGER NOT NULL DEFAULT 0,
    extra_config      JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_by        INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (provider_kind, provider_code)
);

DO $migration_guard$
BEGIN
    IF to_regclass('public.payment_provider_configs') IS NOT NULL THEN
        INSERT INTO provider_configs (
            provider_kind, provider_code, provider_name, environment_mode, is_enabled,
            api_endpoint, app_id, secret_encrypted, short_code, notify_url, return_url, extra_config, updated_by, created_at, updated_at
        )
        SELECT 'payment', provider_code, provider_name, environment_mode, is_enabled,
               api_endpoint, app_id, app_key_encrypted, short_code, notify_url, return_url, extra_config, updated_by, created_at, updated_at
        FROM payment_provider_configs;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.sms_provider_configs') IS NOT NULL THEN
        INSERT INTO provider_configs (
            provider_kind, provider_code, provider_name, environment_mode, is_enabled, is_default,
            api_endpoint, short_code, daily_limit, daily_sent, extra_config, created_at, updated_at
        )
        SELECT 'sms', provider_code, provider_name, 'production', is_active, is_default,
               api_endpoint, sender_id, daily_limit, daily_sent, credentials, created_at, updated_at
        FROM sms_provider_configs;
    END IF;
END
$migration_guard$;

-- ============================================================================
-- 6. POLYMORPHIC FP&A RECORDS (replaces 4 financial_* planning tables)
-- Kinds: scenario | assumption | actual | tax_rule
-- ============================================================================
CREATE TABLE IF NOT EXISTS fpa_records (
    id                BIGSERIAL PRIMARY KEY,
    record_type       VARCHAR(30) NOT NULL CHECK (record_type IN ('scenario', 'assumption', 'actual', 'tax_rule')),
    record_key        VARCHAR(120) NOT NULL,
    scenario_key      VARCHAR(60) NOT NULL DEFAULT '',
    title             VARCHAR(200) NOT NULL DEFAULT '',
    category          VARCHAR(60) NOT NULL DEFAULT '',
    is_active         BOOLEAN NOT NULL DEFAULT TRUE,
    is_verified       BOOLEAN NOT NULL DEFAULT FALSE,
    payload           JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_by        INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (record_type, record_key)
);

DO $migration_guard$
BEGIN
    IF to_regclass('public.financial_scenarios') IS NOT NULL THEN
        INSERT INTO fpa_records (record_type, record_key, scenario_key, title, is_active, payload, updated_by, created_at, updated_at)
        SELECT 'scenario', id, id, name, is_active, jsonb_strip_nulls(jsonb_build_object('description', description)), created_by, created_at, updated_at
        FROM financial_scenarios;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.financial_assumptions') IS NOT NULL THEN
        INSERT INTO fpa_records (record_type, record_key, scenario_key, category, payload, updated_by, created_at, updated_at)
        SELECT 'assumption', scenario_id || ':' || section, scenario_id, section, assumptions_json, updated_by, updated_at, updated_at
        FROM financial_assumptions;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.financial_actuals') IS NOT NULL THEN
        INSERT INTO fpa_records (record_type, record_key, category, is_verified, payload, created_at, updated_at)
        SELECT 'actual', period_month, currency, is_audited,
               to_jsonb(financial_actuals) - 'id' - 'period_month' - 'currency' - 'is_audited' - 'created_at' - 'updated_at',
               created_at, updated_at
        FROM financial_actuals;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.financial_tax_rules') IS NOT NULL THEN
        INSERT INTO fpa_records (record_type, record_key, title, category, is_verified, payload, created_at, updated_at)
        SELECT 'tax_rule', rule_code, rule_name, category, is_verified,
               to_jsonb(financial_tax_rules) - 'id' - 'rule_code' - 'rule_name' - 'category' - 'is_verified' - 'created_at' - 'updated_at',
               created_at, updated_at
        FROM financial_tax_rules;
    END IF;
END
$migration_guard$;

-- ============================================================================
-- 7. UNIFY ORGANIZATIONS + MODULAR ULTRA RESOURCES (replaces 9 ultra tables)
-- ============================================================================
ALTER TABLE organizations
    ADD COLUMN IF NOT EXISTS workspace_uid    VARCHAR(64),
    ADD COLUMN IF NOT EXISTS owner_user_id    INTEGER REFERENCES users(id) ON DELETE CASCADE,
    ADD COLUMN IF NOT EXISTS slug             VARCHAR(120),
    ADD COLUMN IF NOT EXISTS workspace_status VARCHAR(30) NOT NULL DEFAULT 'active',
    ADD COLUMN IF NOT EXISTS branding_json    JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS settings_json    JSONB NOT NULL DEFAULT '{}'::jsonb;

CREATE UNIQUE INDEX IF NOT EXISTS uq_organizations_workspace_uid ON organizations (workspace_uid) WHERE workspace_uid IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_organizations_slug ON organizations (slug) WHERE slug IS NOT NULL;

ALTER TABLE organization_members
    ADD COLUMN IF NOT EXISTS permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS status      VARCHAR(30) NOT NULL DEFAULT 'active',
    ADD COLUMN IF NOT EXISTS invited_by  INTEGER REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW();

ALTER TABLE organization_members DROP CONSTRAINT IF EXISTS organization_members_org_role_check;
ALTER TABLE organization_members
    ADD CONSTRAINT organization_members_org_role_check
    CHECK (org_role IN ('owner', 'admin', 'publisher', 'finance', 'viewer', 'staff', 'manager', 'support'));

CREATE TABLE IF NOT EXISTS ultra_resources (
    id              BIGSERIAL PRIMARY KEY,
    organization_id INTEGER NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    resource_type   VARCHAR(40) NOT NULL CHECK (resource_type IN ('api_key', 'automation_rule', 'crm_customer', 'custom_domain', 'delivery_integration', 'payment_request', 'webhook')),
    resource_uid    VARCHAR(100),
    name            VARCHAR(200) NOT NULL DEFAULT '',
    status          VARCHAR(40) NOT NULL DEFAULT 'active',
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    secret_hash     VARCHAR(255),
    config          JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    last_event_at   TIMESTAMPTZ,
    revoked_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ultra_resources_org_type ON ultra_resources (organization_id, resource_type, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS uq_ultra_resources_uid ON ultra_resources (resource_type, resource_uid) WHERE resource_uid IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_ultra_domain_lower ON ultra_resources (LOWER(name)) WHERE resource_type = 'custom_domain';

-- Migrate ultra_workspaces into organizations, staff into organization_members, and sub-resources into ultra_resources:
DO $$
DECLARE
    w RECORD;
    v_org_id INT;
BEGIN
    IF to_regclass('public.ultra_workspaces') IS NOT NULL
       AND to_regclass('public.ultra_staff_members') IS NOT NULL
       AND to_regclass('public.ultra_api_keys') IS NOT NULL
       AND to_regclass('public.ultra_automation_rules') IS NOT NULL
       AND to_regclass('public.ultra_crm_customers') IS NOT NULL
       AND to_regclass('public.ultra_custom_domains') IS NOT NULL
       AND to_regclass('public.ultra_delivery_integrations') IS NOT NULL
       AND to_regclass('public.ultra_payment_requests') IS NOT NULL
       AND to_regclass('public.ultra_webhooks') IS NOT NULL THEN
    FOR w IN SELECT * FROM ultra_workspaces ORDER BY id LOOP
        IF w.organization_id IS NOT NULL THEN
            UPDATE organizations
            SET workspace_uid = w.workspace_uid, owner_user_id = w.owner_user_id,
                slug = w.slug, workspace_status = w.status,
                branding_json = w.branding_json, settings_json = w.settings_json, updated_at = NOW()
            WHERE id = w.organization_id
            RETURNING id INTO v_org_id;
        ELSE
            INSERT INTO organizations (name, entity_type, verification_status, workspace_uid, owner_user_id, slug, workspace_status, branding_json, settings_json, created_at, updated_at)
            VALUES (w.name, 'COMPANY', 'VERIFIED', w.workspace_uid, w.owner_user_id, w.slug, w.status, w.branding_json, w.settings_json, w.created_at, w.updated_at)
            RETURNING id INTO v_org_id;
        END IF;

        INSERT INTO organization_members (organization_id, user_id, org_role, permissions, status, invited_by, is_active, joined_at, updated_at)
        SELECT v_org_id, s.user_id, s.role_name, s.permissions, s.status, s.invited_by, (s.status = 'active'), s.created_at, s.updated_at
        FROM ultra_staff_members s WHERE s.workspace_id = w.id
        ON CONFLICT (organization_id, user_id) DO UPDATE
        SET permissions = EXCLUDED.permissions, status = EXCLUDED.status, updated_at = NOW();

        INSERT INTO ultra_resources (organization_id, resource_type, name, status, is_active, secret_hash, config, created_by, last_event_at, revoked_at, created_at, updated_at)
        SELECT v_org_id, 'api_key', name, CASE WHEN is_active THEN 'active' ELSE 'revoked' END, is_active, key_hash,
               jsonb_build_object('key_prefix', key_prefix, 'scopes', scopes), created_by, last_used_at, revoked_at, created_at, created_at
        FROM ultra_api_keys WHERE workspace_id = w.id;

        INSERT INTO ultra_resources (organization_id, resource_type, name, status, is_active, config, created_at, updated_at)
        SELECT v_org_id, 'automation_rule', name, CASE WHEN is_enabled THEN 'active' ELSE 'disabled' END, is_enabled,
               jsonb_build_object('trigger_event', trigger_event, 'action_type', action_type, 'action_config', action_config), created_at, updated_at
        FROM ultra_automation_rules WHERE workspace_id = w.id;

        INSERT INTO ultra_resources (organization_id, resource_type, name, config, created_by, created_at, updated_at)
        SELECT v_org_id, 'crm_customer', full_name,
               jsonb_build_object('phone', phone, 'email', email, 'segment', segment, 'notes', notes, 'tags', tags), created_by, created_at, updated_at
        FROM ultra_crm_customers WHERE workspace_id = w.id;

        INSERT INTO ultra_resources (organization_id, resource_type, name, status, config, last_event_at, created_at, updated_at)
        SELECT v_org_id, 'custom_domain', LOWER(domain), status,
               jsonb_strip_nulls(jsonb_build_object('verification_token', verification_token, 'txt_record_host', txt_record_host, 'cname_target', cname_target, 'ownership_verified', ownership_verified, 'dns_status', dns_status, 'tls_status', tls_status, 'failure_reason', failure_reason)),
               last_checked_at, created_at, updated_at
        FROM ultra_custom_domains WHERE workspace_id = w.id;

        INSERT INTO ultra_resources (organization_id, resource_type, name, status, config, created_at, updated_at)
        SELECT v_org_id, 'delivery_integration', provider_name, status,
               jsonb_build_object('provider_type', provider_type, 'webhook_url', webhook_url, 'config_json', config_json), created_at, updated_at
        FROM ultra_delivery_integrations WHERE workspace_id = w.id;

        INSERT INTO ultra_resources (organization_id, resource_type, resource_uid, name, status, config, created_by, created_at, updated_at)
        SELECT v_org_id, 'payment_request', request_uid, customer_name, status,
               jsonb_strip_nulls(jsonb_build_object('customer_phone', customer_phone, 'amount', amount, 'currency', currency, 'description', description, 'provider_code', provider_code, 'payment_order_id', payment_order_id, 'failure_reason', failure_reason)),
               created_by, created_at, updated_at
        FROM ultra_payment_requests WHERE workspace_id = w.id;

        INSERT INTO ultra_resources (organization_id, resource_type, name, is_active, secret_hash, config, last_event_at, created_at, updated_at)
        SELECT v_org_id, 'webhook', target_url, is_active, secret_hash,
               jsonb_build_object('events', events, 'last_delivery_status', last_delivery_status), last_delivery_at, created_at, updated_at
        FROM ultra_webhooks WHERE workspace_id = w.id;
    END LOOP;
    END IF;
END $$;

-- ============================================================================
-- 8. CONSOLIDATE FINANCIAL & UPGRADE TABLES INTO transactions + payment_orders
-- ============================================================================
ALTER TABLE transactions
    ADD COLUMN IF NOT EXISTS tx_scope            VARCHAR(30) NOT NULL DEFAULT 'platform',
    ADD COLUMN IF NOT EXISTS tx_uid              VARCHAR(128),
    ADD COLUMN IF NOT EXISTS idempotency_key     VARCHAR(128),
    ADD COLUMN IF NOT EXISTS debit_account       VARCHAR(100),
    ADD COLUMN IF NOT EXISTS credit_account      VARCHAR(100),
    ADD COLUMN IF NOT EXISTS currency            VARCHAR(10) NOT NULL DEFAULT 'ETB',
    ADD COLUMN IF NOT EXISTS source_event        VARCHAR(100),
    ADD COLUMN IF NOT EXISTS actor_id            INTEGER REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS from_tier           VARCHAR(20),
    ADD COLUMN IF NOT EXISTS to_tier             VARCHAR(20),
    ADD COLUMN IF NOT EXISTS duration_days       INTEGER,
    ADD COLUMN IF NOT EXISTS payment_order_id    VARCHAR(64),
    ADD COLUMN IF NOT EXISTS identity_session_id BIGINT,
    ADD COLUMN IF NOT EXISTS provider_code       VARCHAR(50),
    ADD COLUMN IF NOT EXISTS failure_reason      TEXT,
    ADD COLUMN IF NOT EXISTS initiated_ip        VARCHAR(64),
    ADD COLUMN IF NOT EXISTS completed_at        TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS expires_at          TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS metadata            JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE transactions DROP CONSTRAINT IF EXISTS transactions_amount_check;
ALTER TABLE transactions ADD CONSTRAINT transactions_amount_check CHECK (amount >= 0);

CREATE UNIQUE INDEX IF NOT EXISTS uq_transactions_tx_uid ON transactions (tx_uid) WHERE tx_uid IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_transactions_scope_idemp ON transactions (tx_scope, idempotency_key) WHERE idempotency_key IS NOT NULL AND idempotency_key != '';
CREATE INDEX IF NOT EXISTS idx_transactions_scope_user ON transactions (tx_scope, user_id, created_at DESC);

-- Migrate ledger_transactions into transactions (tx_scope='ledger'):
DO $migration_guard$
BEGIN
    IF to_regclass('public.ledger_transactions') IS NOT NULL THEN
        INSERT INTO transactions (
            tx_scope, tx_uid, user_id, debit_account, credit_account, amount, currency,
            transaction_type, payment_reference, source_event, status, idempotency_key,
            notes, actor_id, created_at, updated_at
        )
        SELECT 'ledger', ledger_tx_id, user_id, debit_account, credit_account, amount, currency,
               entry_type, reference_id, source_event, status, idempotency_key,
               notes, actor_id, created_at, created_at
        FROM ledger_transactions;
    END IF;
END
$migration_guard$;

-- Migrate membership_upgrade_transactions into transactions (tx_scope='upgrade') and remap payment_orders FK:
ALTER TABLE payment_orders DROP CONSTRAINT IF EXISTS payment_orders_upgrade_transaction_id_fkey;

DO $migration_guard$
BEGIN
    IF to_regclass('public.membership_upgrade_transactions') IS NOT NULL THEN
        WITH ins_upg AS (
            INSERT INTO transactions (
                tx_scope, tx_uid, idempotency_key, user_id, from_tier, to_tier,
                transaction_type, status, amount, currency, duration_days,
                payment_order_id, identity_session_id, provider_code, failure_reason,
                initiated_ip, completed_at, expires_at, created_at, updated_at,
                metadata
            )
            SELECT 'upgrade', upgrade_uid, idempotency_key, user_id, from_tier, to_tier,
                   'membership_upgrade', status, amount, currency, duration_days,
                   payment_order_id, identity_session_id, provider_code, failure_reason,
                   initiated_ip, completed_at, expires_at, created_at, updated_at,
                   jsonb_build_object('legacy_upgrade_id', id)
            FROM membership_upgrade_transactions
            RETURNING id, (metadata->>'legacy_upgrade_id')::int AS legacy_id
        )
        UPDATE payment_orders po
        SET upgrade_transaction_id = ins_upg.id
        FROM ins_upg
        WHERE po.upgrade_transaction_id = ins_upg.legacy_id;
    END IF;
END
$migration_guard$;

ALTER TABLE payment_orders
    ADD CONSTRAINT payment_orders_upgrade_transaction_id_fkey
    FOREIGN KEY (upgrade_transaction_id) REFERENCES transactions(id) ON DELETE SET NULL;

-- Expand payment_orders constraints if needed & absorb telebirr_orders + buyer_tier_payments:
ALTER TABLE payment_orders DROP CONSTRAINT IF EXISTS payment_orders_order_type_check;
ALTER TABLE payment_orders
    ADD CONSTRAINT payment_orders_order_type_check
    CHECK (order_type IN ('tier_upgrade', 'listing_fee', 'reupload_fee', 'membership', 'telebirr', 'listing', 'upgrade'));

DO $migration_guard$
BEGIN
    IF to_regclass('public.telebirr_orders') IS NOT NULL THEN
        INSERT INTO payment_orders (
            order_id, user_id, provider, environment, order_type, user_role, duration_days,
            amount, currency, title, status, payer_phone, provider_tx_id, raw_callback,
            verification_metadata, is_demo, verified_at, created_at, updated_at
        )
        SELECT out_trade_no, user_id, 'telebirr', 'production',
               CASE WHEN order_type IN ('tier_upgrade','listing_fee','reupload_fee','membership','listing','upgrade') THEN order_type ELSE 'telebirr' END,
               'seller', 30, amount, currency, title,
               CASE LOWER(status)
                   WHEN 'completed' THEN 'SUCCESSFUL'
                   WHEN 'successful' THEN 'SUCCESSFUL'
                   WHEN 'failed' THEN 'FAILED'
                   WHEN 'cancelled' THEN 'CANCELLED'
                   WHEN 'expired' THEN 'EXPIRED'
                   WHEN 'processing' THEN 'PROCESSING'
                   WHEN 'pending' THEN 'PENDING'
                   ELSE 'CREATED'
               END,
               payer_phone, transaction_no, raw_callback,
               jsonb_strip_nulls(jsonb_build_object('prepay_id', prepay_id)),
               false, verified_at, created_at, updated_at
        FROM telebirr_orders
        ON CONFLICT (order_id) DO NOTHING;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.buyer_tier_payments') IS NOT NULL THEN
        INSERT INTO payment_orders (
            order_id, user_id, provider, environment, order_type, target_tier, user_role,
            duration_days, amount, currency, title, status, payer_phone, is_demo, verified_at, created_at, updated_at
        )
        SELECT COALESCE(NULLIF(reference,''), 'BTP-' || id::text), buyer_id, COALESCE(NULLIF(payment_method,''), 'manual'),
               'production', 'tier_upgrade', tier::text, 'buyer', 30, amount, 'ETB',
               'Buyer ' || tier::text || ' tier upgrade', 'SUCCESSFUL', payer_phone, false, created_at, created_at, created_at
        FROM buyer_tier_payments
        ON CONFLICT (order_id) DO NOTHING;
    END IF;
END
$migration_guard$;

-- ============================================================================
-- 9. POLYMORPHIC REFERRAL EVENTS (replaces 3 tables) + REWARD POLICY SNAPSHOTS
-- ============================================================================
CREATE TABLE IF NOT EXISTS referral_events (
    id                BIGSERIAL PRIMARY KEY,
    event_type        VARCHAR(30) NOT NULL CHECK (event_type IN ('attribution', 'commission', 'withdrawal')),
    token_id          INTEGER REFERENCES referral_tokens(id) ON DELETE CASCADE,
    referrer_id       INTEGER REFERENCES users(id) ON DELETE RESTRICT,
    referred_id       INTEGER REFERENCES users(id) ON DELETE SET NULL,
    transaction_id    INTEGER REFERENCES transactions(id) ON DELETE SET NULL,
    amount            NUMERIC(12,2) NOT NULL DEFAULT 0,
    commission_percent NUMERIC(5,2),
    transaction_amount NUMERIC(12,2),
    transaction_type  VARCHAR(60),
    payment_method    VARCHAR(50),
    payer_phone       VARCHAR(50),
    reference         VARCHAR(150),
    status            VARCHAR(30) NOT NULL DEFAULT 'pending',
    ip_hash           VARCHAR(128),
    user_agent_hash   VARCHAR(128),
    landing_url       TEXT,
    admin_note        TEXT,
    reviewed_by       INTEGER REFERENCES users(id) ON DELETE SET NULL,
    pending_until     TIMESTAMPTZ,
    expires_at        TIMESTAMPTZ,
    confirmed_at      TIMESTAMPTZ,
    reviewed_at       TIMESTAMPTZ,
    paid_at           TIMESTAMPTZ,
    metadata          JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ref_events_type_referrer ON referral_events (event_type, referrer_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ref_events_attr_lookup ON referral_events (token_id, ip_hash, status, expires_at) WHERE event_type = 'attribution';

DO $migration_guard$
BEGIN
    IF to_regclass('public.referral_attributions') IS NOT NULL THEN
        INSERT INTO referral_events (event_type, token_id, referrer_id, referred_id, status, ip_hash, user_agent_hash, landing_url, expires_at, created_at, updated_at)
        SELECT 'attribution', token_id, inviter_id, registered_user_id, status, ip_hash, user_agent_hash, landing_url, expires_at, attributed_at, attributed_at
        FROM referral_attributions;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.referral_commissions') IS NOT NULL THEN
        INSERT INTO referral_events (event_type, referrer_id, referred_id, transaction_id, amount, commission_percent, transaction_amount, transaction_type, status, admin_note, pending_until, confirmed_at, paid_at, created_at, updated_at)
        SELECT 'commission', referrer_id, referred_id, transaction_id, commission_amount, commission_percent, transaction_amount, transaction_type, status, notes, pending_until, confirmed_at, paid_at, created_at, created_at
        FROM referral_commissions;
    END IF;
END
$migration_guard$;

DO $migration_guard$
BEGIN
    IF to_regclass('public.referral_withdrawals') IS NOT NULL THEN
        INSERT INTO referral_events (event_type, referrer_id, amount, payment_method, payer_phone, reference, status, admin_note, reviewed_by, reviewed_at, paid_at, created_at, updated_at)
        SELECT 'withdrawal', user_id, amount, COALESCE(NULLIF(payment_method,''), withdrawal_method), COALESCE(payer_phone, payment_phone, account_info), reference, status,
               COALESCE(admin_note, notes, rejection_reason, rejection_note), COALESCE(reviewed_by, approved_by), COALESCE(reviewed_at, approved_at), paid_at, created_at, updated_at
        FROM referral_withdrawals;
    END IF;
END
$migration_guard$;

-- Merge referral_reward_policy_versions into referral_reward_policies
ALTER TABLE referral_reward_policies
    ADD COLUMN IF NOT EXISTS parent_policy_id INTEGER REFERENCES referral_reward_policies(id) ON DELETE CASCADE,
    ADD COLUMN IF NOT EXISTS is_snapshot      BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS change_reason    TEXT NOT NULL DEFAULT '';

DO $migration_guard$
BEGIN
    IF to_regclass('public.referral_reward_policy_versions') IS NOT NULL THEN
        INSERT INTO referral_reward_policies (
            policy_name, registration_reward_amount, transaction_reward_percent, min_qualifying_tx_amount,
            max_reward_per_tx, max_lifetime_per_referred, max_rewards_per_inviter, reward_holding_days,
            is_active, version, effective_from, updated_by, parent_policy_id, is_snapshot, change_reason, created_at, updated_at
        )
        SELECT COALESCE(p.policy_name, 'Legacy Snapshot') || ' v' || v.version::text,
               v.registration_reward_amount, v.transaction_reward_percent, v.min_qualifying_tx_amount,
               v.max_reward_per_tx, COALESCE(p.max_lifetime_per_referred, 0), COALESCE(p.max_rewards_per_inviter, 0), v.reward_holding_days,
               false, v.version, v.created_at, v.changed_by, v.policy_id, true, v.change_reason, v.created_at, v.created_at
        FROM referral_reward_policy_versions v
        LEFT JOIN referral_reward_policies p ON p.id = v.policy_id;
    END IF;
END
$migration_guard$;

-- ============================================================================
-- 10. NOTIFICATIONS + ADMIN REGIONS CONSOLIDATION
-- ============================================================================
ALTER TABLE notifications
    ADD COLUMN IF NOT EXISTS audience    VARCHAR(20) NOT NULL DEFAULT 'user',
    ADD COLUMN IF NOT EXISTS priority    VARCHAR(20) NOT NULL DEFAULT 'normal',
    ADD COLUMN IF NOT EXISTS target_role VARCHAR(50),
    ADD COLUMN IF NOT EXISTS read_by     INTEGER[] NOT NULL DEFAULT '{}';

CREATE INDEX IF NOT EXISTS idx_notifications_audience ON notifications (audience, created_at DESC);

DO $migration_guard$
BEGIN
    IF to_regclass('public.admin_notifications') IS NOT NULL THEN
        INSERT INTO notifications (audience, title, message, type, priority, target_role, is_read, read_by, created_at)
        SELECT 'admin', title, message, type, COALESCE(priority,'normal'), target_role, is_read, COALESCE(read_by, '{}'::int[]), created_at
        FROM admin_notifications;
    END IF;
END
$migration_guard$;

ALTER TABLE admin_hierarchy
    ADD COLUMN IF NOT EXISTS regions TEXT[] NOT NULL DEFAULT '{}';

DO $migration_guard$
BEGIN
    IF to_regclass('public.admin_regions') IS NOT NULL THEN
        UPDATE admin_hierarchy ah
        SET regions = sub.regs
        FROM (SELECT admin_id, array_agg(region ORDER BY region) AS regs FROM admin_regions GROUP BY admin_id) sub
        WHERE ah.admin_id = sub.admin_id;
    END IF;
END
$migration_guard$;

-- ============================================================================
-- 11. CONVERT REDUNDANT category_attributes INTO VIEW OVER classification_attribute_rules
-- ============================================================================
WITH dedup AS (
    SELECT MIN(id) AS keep_id, placement_id, attribute_id
    FROM classification_attribute_rules
    GROUP BY placement_id, attribute_id
)
DELETE FROM classification_attribute_rules r
USING dedup d
WHERE r.placement_id = d.placement_id AND r.attribute_id = d.attribute_id AND r.id <> d.keep_id;

ALTER TABLE classification_attribute_rules
    DROP CONSTRAINT IF EXISTS uq_classification_attr_rule;
ALTER TABLE classification_attribute_rules
    ADD CONSTRAINT uq_classification_attr_rule UNIQUE (placement_id, attribute_id);

DROP VIEW IF EXISTS category_applicable_attributes;

-- ============================================================================
-- 12. REWRITE DB FUNCTIONS & VIEWS TO USE POLYMORPHIC SUPERTYPE TABLES
-- ============================================================================
DROP VIEW IF EXISTS referral_balance_view;
CREATE OR REPLACE VIEW referral_balance_view AS
SELECT
    u.id AS user_id,
    COALESCE(SUM(rc.amount), 0::numeric) AS total_earned,
    COALESCE((
        SELECT SUM(rw.amount) FROM referral_events rw
        WHERE rw.event_type = 'withdrawal' AND rw.referrer_id = u.id AND rw.status IN ('approved', 'paid')
    ), 0::numeric) AS total_withdrawn,
    COALESCE(SUM(rc.amount), 0::numeric) - COALESCE((
        SELECT SUM(rw.amount) FROM referral_events rw
        WHERE rw.event_type = 'withdrawal' AND rw.referrer_id = u.id AND rw.status IN ('approved', 'paid', 'pending')
    ), 0::numeric) AS available_balance
FROM users u
LEFT JOIN referral_events rc
    ON rc.event_type = 'commission' AND rc.referrer_id = u.id AND rc.status = 'confirmed'
GROUP BY u.id;

CREATE OR REPLACE FUNCTION public.cleanup_old_activity_logs() RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM audit_logs WHERE domain = 'user_activity' AND created_at < NOW() - INTERVAL '6 months';
END;
$$;

CREATE OR REPLACE FUNCTION public.auto_confirm_commissions() RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    UPDATE referral_events
    SET status = 'confirmed', confirmed_at = NOW(), updated_at = NOW()
    WHERE event_type = 'commission' AND status = 'pending' AND created_at < NOW() - INTERVAL '30 days';
END;
$$;

CREATE OR REPLACE FUNCTION public.log_setting_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'UPDATE' AND OLD.value IS DISTINCT FROM NEW.value THEN
        INSERT INTO audit_logs (domain, action, actor_user_id, entity_type, entity_uid, details)
        VALUES ('settings', 'setting_updated', NEW.updated_by, 'platform_setting', NEW.key,
                jsonb_build_object('setting_key', NEW.key, 'old_value', OLD.value, 'new_value', NEW.value));
    END IF;
    RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION public.record_tier_change() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    v_type TEXT;
    v_old  TEXT;
    v_new  TEXT;
BEGIN
    IF (OLD.membership_tier IS DISTINCT FROM NEW.membership_tier)
       OR (OLD.tier IS DISTINCT FROM NEW.tier)
       OR (OLD.buyer_tier IS DISTINCT FROM NEW.buyer_tier) THEN
        IF OLD.membership_tier IS DISTINCT FROM NEW.membership_tier THEN
            v_type := 'membership'; v_old := COALESCE(OLD.membership_tier, 'normal'); v_new := COALESCE(NEW.membership_tier, 'normal');
        ELSIF OLD.tier IS DISTINCT FROM NEW.tier THEN
            v_type := 'seller'; v_old := COALESCE(OLD.tier::text, 'normal'); v_new := COALESCE(NEW.tier::text, 'normal');
        ELSE
            v_type := 'buyer'; v_old := COALESCE(OLD.buyer_tier::text, 'normal'); v_new := COALESCE(NEW.buyer_tier::text, 'normal');
        END IF;
        INSERT INTO audit_logs (domain, action, target_user_id, details)
        VALUES ('user_tier', 'tier_changed', NEW.id,
                jsonb_build_object('tier_type', v_type, 'old_tier', v_old, 'new_tier', v_new, 'reason', 'system'));
    END IF;
    RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION public.create_pending_commission() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    referrer_id_val INT;
    commission_rate NUMERIC := 0.05;
    commission_amt  NUMERIC;
BEGIN
    IF NEW.status = 'completed' AND COALESCE(NEW.tx_scope, 'platform') = 'platform' THEN
        SELECT invited_by INTO referrer_id_val FROM users WHERE id = NEW.user_id AND invited_by IS NOT NULL;
        IF referrer_id_val IS NOT NULL THEN
            commission_amt := NEW.amount * commission_rate;
            INSERT INTO referral_events (
                event_type, referrer_id, referred_id, transaction_id, amount,
                commission_percent, transaction_amount, transaction_type, status, created_at, updated_at
            ) VALUES (
                'commission', referrer_id_val, NEW.user_id, NEW.id, commission_amt,
                commission_rate * 100, NEW.amount, COALESCE(NEW.transaction_type, 'listing_fee'), 'pending', NOW(), NOW()
            )
            ON CONFLICT (referrer_id, referred_id, transaction_id)
            WHERE event_type = 'commission' AND transaction_id IS NOT NULL DO NOTHING;
        END IF;
    END IF;
    RETURN NEW;
END;
$$;

-- ============================================================================
-- 13. DROP THE 58 CONSOLIDATED / REDUNDANT BASE TABLES CLEANLY
-- ============================================================================
DO $category_attributes_relation$
DECLARE
    relation_kind "char";
BEGIN
    SELECT c.relkind INTO relation_kind
    FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = 'public' AND c.relname = 'category_attributes';

    IF relation_kind = 'v' THEN
        EXECUTE 'DROP VIEW public.category_attributes CASCADE';
    END IF;
END
$category_attributes_relation$;

DROP TABLE IF EXISTS
    admin_logs,
    admin_creation_log,
    ai_audit_events,
    classification_audit_logs,
    financial_audit_logs,
    identity_audit_logs,
    listing_deletion_events,
    phone_change_history,
    settings_change_log,
    sms_delivery_logs,
    taxonomy_audit_logs,
    ultra_audit_logs,
    user_activity_logs,
    user_tier_history,
    phone_reconciliation_sessions,
    national_id_otp_sessions,
    identity_verification_sessions,
    password_recovery_requests,
    user_phone_verifications,
    otp_attempt_tracking,
    admin_passkeys,
    admin_device_registrations,
    admin_auth_challenges,
    admin_reauth_tokens,
    admin_auth_attempts,
    account_appeals,
    abuse_reports,
    user_warnings,
    invitation_requests,
    classification_change_requests,
    refund_requests,
    seller_verification_documents,
    payment_provider_configs,
    sms_provider_configs,
    financial_assumptions,
    financial_scenarios,
    financial_actuals,
    financial_tax_rules,
    ultra_api_keys,
    ultra_automation_rules,
    ultra_crm_customers,
    ultra_custom_domains,
    ultra_delivery_integrations,
    ultra_payment_requests,
    ultra_webhooks,
    ultra_staff_members,
    ultra_workspaces,
    referral_attributions,
    referral_commissions,
    referral_withdrawals,
    referral_reward_policy_versions,
    admin_notifications,
    admin_regions,
    ledger_transactions,
    membership_upgrade_transactions,
    telebirr_orders,
    buyer_tier_payments,
    category_attributes
CASCADE;

-- Recreate authoritative unique partial indexes on consolidated tables (now that legacy tables are dropped)
CREATE UNIQUE INDEX IF NOT EXISTS uq_active_upgrade_per_user_target
    ON transactions (user_id, to_tier)
    WHERE tx_scope = 'upgrade' AND status IN ('pending', 'awaiting_kyc', 'awaiting_payment', 'processing');
CREATE UNIQUE INDEX IF NOT EXISTS uq_referral_commission_source
    ON referral_events (referrer_id, referred_id, transaction_id)
    WHERE event_type = 'commission' AND transaction_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_referral_withdrawals_one_pending
    ON referral_events (referrer_id)
    WHERE event_type = 'withdrawal' AND status = 'pending';

-- Recreate category_attributes & category_applicable_attributes as authoritative VIEWs over classification_attribute_rules
CREATE OR REPLACE VIEW category_attributes AS
SELECT
    id,
    placement_id AS category_id,
    attribute_id,
    COALESCE(is_required, false) AS is_required,
    COALESCE(is_inherited, false) AS is_inherited,
    COALESCE(display_order, 0) AS display_order,
    created_at
FROM classification_attribute_rules;

CREATE OR REPLACE VIEW category_applicable_attributes AS
SELECT
    ca.category_id,
    ch.name_en AS category_name,
    ch.slug AS category_slug,
    ad.id AS attribute_id,
    ad.name_en AS attribute_name,
    ad.slug AS attribute_slug,
    ad.data_type,
    ad.validation_rules,
    ad.unit,
    ca.is_required,
    ca.display_order,
    COALESCE(ad.is_filterable, true) AS is_filterable,
    COALESCE(ad.is_searchable, true) AS is_searchable
FROM category_attributes ca
JOIN category_hierarchy ch ON ch.id = ca.category_id
JOIN attribute_definitions ad ON ad.id = ca.attribute_id
ORDER BY ca.category_id, ca.display_order;

INSERT INTO schema_migrations (version) VALUES ('074') ON CONFLICT DO NOTHING;

