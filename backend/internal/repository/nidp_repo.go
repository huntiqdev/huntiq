package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
)

type NIDPRepo struct {
	db *pgxpool.Pool
}

func NewNIDPRepo(db *pgxpool.Pool) *NIDPRepo {
	return &NIDPRepo{db: db}
}

func (r *NIDPRepo) UpdateUserIdentityStatus(ctx context.Context, userID int, status string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users
		SET identity_verification_status = $1, updated_at = NOW()
		WHERE id = $2 AND identity_verification_status != 'verified'`, status, userID)
	return err
}

func (r *NIDPRepo) RejectIdentitySession(ctx context.Context, sessionID, userID int, reason string) error {
	_, err := r.db.Exec(ctx, `UPDATE identity_verification_sessions SET status = 'rejected', failure_reason = $1, updated_at = NOW() WHERE id = $2`, reason, sessionID)
	if err != nil {
		return err
	}
	return r.UpdateUserIdentityStatus(ctx, userID, "rejected")
}

func (r *NIDPRepo) CreateIdentitySession(ctx context.Context, s *models.IdentityVerificationSession) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO identity_verification_sessions
			(session_uid, user_id, target_tier, provider_code, credential_type,
			 credential_id_hash, credential_id_encrypted, id_masked,
			 consent_recorded, consent_timestamp, provider_tx_id, request_nonce,
			 signature_verified, status, phone_match_status, failure_reason, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NULLIF($11,''), NULLIF($12,''), $13, $14, $15, NULLIF($16,''), $17)
		RETURNING id, created_at, updated_at`,
		s.SessionUID, s.UserID, s.TargetTier, s.ProviderCode, s.CredentialType,
		s.CredentialIDHash, s.CredentialIDEncrypted, s.IDMasked,
		s.ConsentRecorded, s.ConsentTimestamp, s.ProviderTxID, s.RequestNonce,
		s.SignatureVerified, s.Status, s.PhoneMatchStatus, s.FailureReason, s.ExpiresAt,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
}

func (r *NIDPRepo) GetIdentitySessionByUID(ctx context.Context, sessionUID string) (*models.IdentityVerificationSession, error) {
	var s models.IdentityVerificationSession
	var providerTx, reqNonce, provPhoneHash, provPhoneMasked, legalName, failReason *string
	err := r.db.QueryRow(ctx, `
		SELECT id, session_uid, user_id, target_tier, provider_code, credential_type,
		       credential_id_hash, credential_id_encrypted, id_masked,
		       consent_recorded, consent_timestamp, provider_tx_id, request_nonce,
		       signature_verified, status, provider_registered_phone_hash, provider_registered_phone_masked,
		       phone_match_status, retrieved_legal_name, failure_reason, expires_at, verified_at, created_at, updated_at
		FROM identity_verification_sessions
		WHERE session_uid = $1`, strings.TrimSpace(sessionUID)).Scan(
		&s.ID, &s.SessionUID, &s.UserID, &s.TargetTier, &s.ProviderCode, &s.CredentialType,
		&s.CredentialIDHash, &s.CredentialIDEncrypted, &s.IDMasked,
		&s.ConsentRecorded, &s.ConsentTimestamp, &providerTx, &reqNonce,
		&s.SignatureVerified, &s.Status, &provPhoneHash, &provPhoneMasked,
		&s.PhoneMatchStatus, &legalName, &failReason, &s.ExpiresAt, &s.VerifiedAt, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if providerTx != nil {
		s.ProviderTxID = *providerTx
	}
	if reqNonce != nil {
		s.RequestNonce = *reqNonce
	}
	if provPhoneHash != nil {
		s.ProviderRegisteredPhoneHash = *provPhoneHash
	}
	if provPhoneMasked != nil {
		s.ProviderRegisteredPhoneMasked = *provPhoneMasked
	}
	if legalName != nil {
		s.RetrievedLegalName = *legalName
	}
	if failReason != nil {
		s.FailureReason = *failReason
	}
	return &s, nil
}

func (r *NIDPRepo) GetLatestIdentitySessionByUser(ctx context.Context, userID int) (*models.IdentityVerificationSession, error) {
	var uid string
	err := r.db.QueryRow(ctx, `
		SELECT session_uid FROM identity_verification_sessions
		WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID).Scan(&uid)
	if err != nil {
		return nil, err
	}
	return r.GetIdentitySessionByUID(ctx, uid)
}

func (r *NIDPRepo) GetActiveReconciliationByUser(ctx context.Context, userID int) (*models.PhoneReconciliationSession, error) {
	var uid string
	err := r.db.QueryRow(ctx, `
		SELECT reconciliation_uid FROM phone_reconciliation_sessions
		WHERE user_id = $1 AND status IN ('pending', 'old_verified', 'provider_verified', 'both_verified')
		ORDER BY created_at DESC LIMIT 1`, userID).Scan(&uid)
	if err != nil {
		return nil, err
	}
	return r.GetPhoneReconciliationByUID(ctx, uid)
}

func (r *NIDPRepo) LogIdentityAudit(ctx context.Context, userID *int, sessionID *int, action, providerCode, status string, details map[string]interface{}, actorUserID *int, actorIP string) error {
	if details == nil {
		details = map[string]interface{}{}
	}
	raw, _ := json.Marshal(details)
	_, err := r.db.Exec(ctx, `
		INSERT INTO identity_audit_logs
			(user_id, identity_session_id, action, provider_code, status, details_json, actor_user_id, actor_ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		userID, sessionID, action, providerCode, status, raw, actorUserID, actorIP,
	)
	return err
}

// RecordProviderCallbackResult persists verified cryptographic NIDP callback output, checking replay & phone match.
// Does NOT modify display_name / users.name.
func (r *NIDPRepo) RecordProviderCallbackResult(ctx context.Context, sessionUID, providerCode, providerTxID, requestNonce, legalName, provPhoneHash, provPhoneMasked, rawEncrypted, newSessionStatus, phoneMatchStatus, accountPhone string) (*models.IdentityVerificationSession, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Replay protection: ensure provider_tx_id hasn't been processed on a different session
	var existingID int
	if providerTxID != "" {
		err = tx.QueryRow(ctx, `
			SELECT id FROM identity_verification_sessions
			WHERE provider_code = $1 AND provider_tx_id = $2 AND session_uid != $3`,
			providerCode, providerTxID, sessionUID).Scan(&existingID)
		if err == nil {
			return nil, errors.New("replay detected: provider transaction ID already consumed")
		}
	}

	var id int
	var curStatus string
	var userID int
	var expiresAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, status, expires_at
		FROM identity_verification_sessions
		WHERE session_uid = $1
		FOR UPDATE`, sessionUID).Scan(&id, &userID, &curStatus, &expiresAt)
	if err != nil {
		return nil, fmt.Errorf("identity session not found")
	}
	if curStatus == "verified" {
		return nil, errors.New("replay detected: identity session already verified")
	}
	if time.Now().After(expiresAt) {
		_, _ = tx.Exec(ctx, `UPDATE identity_verification_sessions SET status = 'expired', updated_at = NOW() WHERE id = $1`, id)
		_ = tx.Commit(ctx)
		return nil, errors.New("identity verification session expired")
	}

	// Ensure another user doesn't already own this National ID hash as verified
	var otherVerifiedUser int
	var credHash string
	_ = tx.QueryRow(ctx, `SELECT credential_id_hash FROM identity_verification_sessions WHERE id = $1`, id).Scan(&credHash)
	if credHash != "" {
		if err := tx.QueryRow(ctx, `
			SELECT user_id FROM identity_verification_sessions
			WHERE credential_id_hash = $1 AND status = 'verified' AND user_id != $2
			LIMIT 1`, credHash, userID).Scan(&otherVerifiedUser); err == nil {
			return nil, errors.New("this National ID is already verified on another HUNTIQ account")
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE identity_verification_sessions
		SET provider_tx_id = NULLIF($2, ''),
		    request_nonce = COALESCE(NULLIF($3, ''), request_nonce),
		    signature_verified = TRUE,
		    retrieved_legal_name = $4,
		    provider_registered_phone_hash = $5,
		    provider_registered_phone_masked = $6,
		    raw_response_encrypted = $7,
		    status = $8,
		    phone_match_status = $9,
		    updated_at = NOW()
		WHERE id = $1`,
		id, providerTxID, requestNonce, legalName, provPhoneHash, provPhoneMasked, rawEncrypted, newSessionStatus, phoneMatchStatus,
	)
	if err != nil {
		return nil, err
	}

	// Reflect status on user safely without changing display_name or users.name!
	_, err = tx.Exec(ctx, `
		UPDATE users
		SET identity_verification_status = $1,
		    identity_provider_reference = COALESCE(NULLIF($2, ''), identity_provider_reference),
		    updated_at = NOW()
		WHERE id = $3`, newSessionStatus, providerTxID, userID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetIdentitySessionByUID(ctx, sessionUID)
}

// CompleteIdentityVerification marks the identity session verified and records verified LegalName without touching DisplayName.
func (r *NIDPRepo) CompleteIdentityVerification(ctx context.Context, sessionUID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var sessID, userID int
	var legalName, providerRef, status, idMasked, credHash, credType, providerCode string
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, COALESCE(retrieved_legal_name,''), COALESCE(provider_tx_id, session_uid),
		       status, id_masked, credential_id_hash, credential_type, provider_code
		FROM identity_verification_sessions
		WHERE session_uid = $1
		FOR UPDATE`, sessionUID).Scan(&sessID, &userID, &legalName, &providerRef, &status, &idMasked, &credHash, &credType, &providerCode)
	if err != nil {
		return fmt.Errorf("identity session not found")
	}
	if strings.TrimSpace(legalName) == "" {
		return errors.New("cannot complete identity verification without verified provider legal name")
	}
	if status == "rejected" || status == "expired" || status == "unavailable" {
		return fmt.Errorf("cannot verify identity session in status %s", status)
	}

	now := time.Now()
	_, err = tx.Exec(ctx, `
		UPDATE identity_verification_sessions
		SET status = 'verified', verified_at = $1, updated_at = $1
		WHERE id = $2`, now, sessID)
	if err != nil {
		return err
	}

	// CRITICAL INVARIANT: Update legal_name & legal_name_verified_at ONLY; NEVER touch name or display_name!
	_, err = tx.Exec(ctx, `
		UPDATE users
		SET legal_name = $1,
		    legal_name_verified_at = $2,
		    identity_verified = TRUE,
		    identity_verification_status = 'verified',
		    identity_provider_reference = $3,
		    updated_at = $2
		WHERE id = $4`, legalName, now, providerRef, userID)
	if err != nil {
		return err
	}

	// Sync to legacy identity_verifications table safely for audit continuity
	_, _ = tx.Exec(ctx, `
		INSERT INTO identity_verifications
			(user_id, provider_code, credential_type, credential_id_hash, id_masked, full_legal_name,
			 phone_matched, phone_match_status, auth_reference, status, consent_recorded, consent_timestamp, verified_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, TRUE, 'matched', $7, 'verified', TRUE, $8, $8, $8)
		ON CONFLICT (credential_id_hash) DO UPDATE SET
			full_legal_name = EXCLUDED.full_legal_name,
			provider_code = EXCLUDED.provider_code,
			auth_reference = EXCLUDED.auth_reference,
			phone_matched = TRUE,
			phone_match_status = 'matched',
			status = 'verified',
			verified_at = EXCLUDED.verified_at,
			updated_at = EXCLUDED.updated_at`,
		userID, providerCode, credType, credHash, idMasked, legalName, providerRef, now,
	)

	return tx.Commit(ctx)
}

func (r *NIDPRepo) CreatePhoneReconciliationSession(ctx context.Context, p *models.PhoneReconciliationSession) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO phone_reconciliation_sessions
			(reconciliation_uid, user_id, identity_session_id, old_phone,
			 new_provider_phone_masked, new_provider_phone_encrypted, new_provider_phone_hash,
			 status, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at`,
		p.ReconciliationUID, p.UserID, p.IdentitySessionID, p.OldPhone,
		p.NewProviderPhoneMasked, p.NewProviderPhoneEncrypted, p.NewProviderPhoneHash,
		p.Status, p.ExpiresAt,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *NIDPRepo) GetPhoneReconciliationByUID(ctx context.Context, reconUID string) (*models.PhoneReconciliationSession, error) {
	var p models.PhoneReconciliationSession
	err := r.db.QueryRow(ctx, `
		SELECT id, reconciliation_uid, user_id, identity_session_id, old_phone,
		       new_provider_phone_masked, new_provider_phone_encrypted, new_provider_phone_hash,
		       old_phone_verified_at, provider_phone_verified_at, status, conflict_user_id,
		       COALESCE(failure_reason,''), expires_at, completed_at, created_at, updated_at
		FROM phone_reconciliation_sessions
		WHERE reconciliation_uid = $1`, reconUID).Scan(
		&p.ID, &p.ReconciliationUID, &p.UserID, &p.IdentitySessionID, &p.OldPhone,
		&p.NewProviderPhoneMasked, &p.NewProviderPhoneEncrypted, &p.NewProviderPhoneHash,
		&p.OldPhoneVerifiedAt, &p.ProviderPhoneVerifiedAt, &p.Status, &p.ConflictUserID,
		&p.FailureReason, &p.ExpiresAt, &p.CompletedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *NIDPRepo) MarkReconciliationOldPhoneVerified(ctx context.Context, reconUID string, userID int) (*models.PhoneReconciliationSession, error) {
	_, err := r.db.Exec(ctx, `
		UPDATE phone_reconciliation_sessions
		SET old_phone_verified_at = NOW(),
		    status = CASE WHEN provider_phone_verified_at IS NOT NULL THEN 'both_verified' ELSE 'old_verified' END,
		    updated_at = NOW()
		WHERE reconciliation_uid = $1 AND user_id = $2 AND status IN ('pending', 'provider_verified', 'old_verified', 'both_verified')`,
		reconUID, userID)
	if err != nil {
		return nil, err
	}
	return r.GetPhoneReconciliationByUID(ctx, reconUID)
}

func (r *NIDPRepo) MarkReconciliationProviderPhoneVerified(ctx context.Context, reconUID string, userID int) (*models.PhoneReconciliationSession, error) {
	_, err := r.db.Exec(ctx, `
		UPDATE phone_reconciliation_sessions
		SET provider_phone_verified_at = NOW(),
		    status = CASE WHEN old_phone_verified_at IS NOT NULL THEN 'both_verified' ELSE 'provider_verified' END,
		    updated_at = NOW()
		WHERE reconciliation_uid = $1 AND user_id = $2 AND status IN ('pending', 'old_verified', 'provider_verified', 'both_verified')`,
		reconUID, userID)
	if err != nil {
		return nil, err
	}
	return r.GetPhoneReconciliationByUID(ctx, reconUID)
}

// FinalizePhoneReconciliation atomically checks duplicate phone ownership, updates users.phone, records phone_change_history,
// and completes the National ID session (updating legal_name ONLY, never display_name).
func (r *NIDPRepo) FinalizePhoneReconciliation(ctx context.Context, reconUID string, userID int, resolvedNewPhone, actorIP string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var recID, idSessionID int
	var oldPhone, status string
	var oldVerAt, provVerAt *time.Time
	var expiresAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, identity_session_id, old_phone, status, old_phone_verified_at, provider_phone_verified_at, expires_at
		FROM phone_reconciliation_sessions
		WHERE reconciliation_uid = $1 AND user_id = $2
		FOR UPDATE`, reconUID, userID).Scan(&recID, &idSessionID, &oldPhone, &status, &oldVerAt, &provVerAt, &expiresAt)
	if err != nil {
		return fmt.Errorf("reconciliation session not found")
	}
	if status == "completed" {
		return nil
	}
	if time.Now().After(expiresAt) {
		_, _ = tx.Exec(ctx, `UPDATE phone_reconciliation_sessions SET status = 'expired', updated_at = NOW() WHERE id = $1`, recID)
		_ = tx.Commit(ctx)
		return errors.New("phone reconciliation session expired")
	}
	if oldVerAt == nil || provVerAt == nil {
		return apperrors.PhoneReconciliationRequired("both existing HUNTIQ phone OTP and official provider phone OTP must be verified before updating your account phone")
	}

	// Check for duplicate phone conflict against ALL other HUNTIQ accounts
	pCanon, pLocal, pBare, raw, digits := calcPhoneVariants(resolvedNewPhone)
	var conflictUserID int
	err = tx.QueryRow(ctx, `
		SELECT id FROM users
		WHERE id != $1
		  AND (phone = $2 OR phone = $3 OR phone = $4 OR phone = $5 OR phone LIKE '%' || $6 || '%')
		LIMIT 1`, userID, pCanon, pLocal, pBare, raw, digits).Scan(&conflictUserID)
	if err == nil {
		_, _ = tx.Exec(ctx, `
			UPDATE phone_reconciliation_sessions
			SET status = 'conflict', conflict_user_id = $1,
			    failure_reason = 'Provider-registered phone number already belongs to another HUNTIQ account',
			    updated_at = NOW()
			WHERE id = $2`, conflictUserID, recID)
		_ = tx.Commit(ctx)
		return apperrors.DuplicatePhoneConflict("this National ID registered phone number already belongs to another HUNTIQ account; silent account merge or overwrite is prohibited")
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	var legalName, providerRef string
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(retrieved_legal_name, ''), COALESCE(provider_tx_id, session_uid)
		FROM identity_verification_sessions WHERE id = $1 FOR UPDATE`, idSessionID).Scan(&legalName, &providerRef)
	if err != nil || strings.TrimSpace(legalName) == "" {
		return errors.New("verified National ID payload missing legal name")
	}

	now := time.Now()
	_, err = tx.Exec(ctx, `
		UPDATE users
		SET phone = $1,
		    phone_verified_at = $2,
		    integrated_phone_verified = TRUE,
		    integrated_phone_verified_at = $2,
		    integrated_verified_phone = $1,
		    legal_name = $3,
		    legal_name_verified_at = $2,
		    identity_verified = TRUE,
		    identity_verification_status = 'verified',
		    identity_provider_reference = $4,
		    updated_at = $2
		WHERE id = $5`, pCanon, now, legalName, providerRef, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE phone_reconciliation_sessions
		SET status = 'completed', completed_at = $1, updated_at = $1
		WHERE id = $2`, now, recID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE identity_verification_sessions
		SET status = 'verified', phone_match_status = 'reconciled', verified_at = $1, updated_at = $1
		WHERE id = $2`, now, idSessionID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO phone_change_history (user_id, old_phone, new_phone, reason, reconciliation_uid, actor_user_id, actor_ip)
		VALUES ($1, $2, $3, 'national_id_reconciliation', $4, $1, $5)`,
		userID, oldPhone, pCanon, reconUID, actorIP)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *NIDPRepo) ListIdentitySessionsAdmin(ctx context.Context, status string, page, limit int) ([]map[string]interface{}, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	where := ""
	var args []interface{}
	if strings.TrimSpace(status) != "" && status != "all" {
		where = "WHERE s.status = $1"
		args = append(args, status)
	}

	var total int
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM identity_verification_sessions s `+where, args...).Scan(&total)

	args = append(args, limit, offset)
	limitIdx := len(args) - 1
	offsetIdx := len(args)
	rows, err := r.db.Query(ctx, fmt.Sprintf(`
		SELECT s.id, s.session_uid, s.user_id, COALESCE(NULLIF(u.display_name,''), u.name), u.phone,
		       s.target_tier, s.provider_code, s.id_masked, s.status, s.phone_match_status,
		       COALESCE(s.provider_registered_phone_masked,''), COALESCE(s.retrieved_legal_name,''),
		       s.signature_verified, COALESCE(s.failure_reason,''), s.created_at, s.verified_at
		FROM identity_verification_sessions s
		LEFT JOIN users u ON u.id = s.user_id
		%s
		ORDER BY s.created_at DESC
		LIMIT $%d OFFSET $%d`, where, limitIdx, offsetIdx), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []map[string]interface{}
	for rows.Next() {
		var id, uid int
		var sessUID, uName, uPhone, targetTier, prov, idMasked, st, matchSt, provMasked, legal, fail string
		var sigVer bool
		var createdAt time.Time
		var verifiedAt *time.Time
		if err := rows.Scan(&id, &sessUID, &uid, &uName, &uPhone, &targetTier, &prov, &idMasked, &st, &matchSt,
			&provMasked, &legal, &sigVer, &fail, &createdAt, &verifiedAt); err != nil {
			continue
		}
		out = append(out, map[string]interface{}{
			"id": id, "session_uid": sessUID, "user_id": uid, "display_name": uName, "account_phone": uPhone,
			"target_tier": targetTier, "provider_code": prov, "id_masked": idMasked, "status": st,
			"phone_match_status": matchSt, "provider_registered_phone_masked": provMasked,
			"retrieved_legal_name": legal, "signature_verified": sigVer, "failure_reason": fail,
			"created_at": createdAt, "verified_at": verifiedAt,
		})
	}
	return out, total, nil
}
