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

// NIDPRepo inherits BaseRepo and manages polymorphic National ID KYC & Phone Reconciliation
// sessions inside `verification_sessions` (`identity_kyc`, `phone_reconcile`) and `audit_logs` (`identity`, `phone_change`).
type NIDPRepo struct {
	BaseRepo
}

func NewNIDPRepo(db *pgxpool.Pool) *NIDPRepo {
	return &NIDPRepo{BaseRepo: NewBaseRepo(db)}
}

func (r *NIDPRepo) UpdateUserIdentityStatus(ctx context.Context, userID int, status string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users
		SET identity_verification_status = $1, updated_at = NOW()
		WHERE id = $2 AND identity_verification_status != 'verified'`, status, userID)
	return err
}

func (r *NIDPRepo) RejectIdentitySession(ctx context.Context, sessionID, userID int, reason string) error {
	patch := MarshalJSONB(map[string]interface{}{"failure_reason": reason})
	_, err := r.db.Exec(ctx, `
		UPDATE verification_sessions
		SET status = 'rejected', payload = payload || $1, updated_at = NOW()
		WHERE id = $2 AND session_kind = 'identity_kyc'`, patch, sessionID)
	if err != nil {
		return err
	}
	return r.UpdateUserIdentityStatus(ctx, userID, "rejected")
}

func (r *NIDPRepo) CreateIdentitySession(ctx context.Context, s *models.IdentityVerificationSession) error {
	payload := map[string]interface{}{
		"target_tier":       s.TargetTier,
		"credential_type":   s.CredentialType,
		"id_masked":         s.IDMasked,
		"consent_recorded":  s.ConsentRecorded,
		"consent_timestamp": s.ConsentTimestamp,
		"provider_tx_id":    s.ProviderTxID,
		"request_nonce":     s.RequestNonce,
		"signature_verified": s.SignatureVerified,
		"phone_match_status": s.PhoneMatchStatus,
		"failure_reason":    s.FailureReason,
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO verification_sessions (
			session_kind, session_uid, user_id, purpose, provider_code, identifier,
			secret_hash, secret_encrypted, status, payload, expires_at
		) VALUES ('identity_kyc', $1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id::int, created_at, updated_at`,
		s.SessionUID, s.UserID, s.TargetTier, s.ProviderCode, s.IDMasked,
		s.CredentialIDHash, s.CredentialIDEncrypted, s.Status, MarshalJSONB(payload), s.ExpiresAt,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
}

func (r *NIDPRepo) GetIdentitySessionByUID(ctx context.Context, sessionUID string) (*models.IdentityVerificationSession, error) {
	var s models.IdentityVerificationSession
	var rawPayload []byte
	err := r.db.QueryRow(ctx, `
		SELECT id::int, session_uid, user_id, purpose, provider_code, identifier,
		       secret_hash, secret_encrypted, status, payload, expires_at, verified_at, created_at, updated_at
		FROM verification_sessions
		WHERE session_kind = 'identity_kyc' AND session_uid = $1`, strings.TrimSpace(sessionUID),
	).Scan(
		&s.ID, &s.SessionUID, &s.UserID, &s.TargetTier, &s.ProviderCode, &s.IDMasked,
		&s.CredentialIDHash, &s.CredentialIDEncrypted, &s.Status, &rawPayload,
		&s.ExpiresAt, &s.VerifiedAt, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	var p struct {
		TargetTier                    string     `json:"target_tier"`
		CredentialType                string     `json:"credential_type"`
		ConsentRecorded               bool       `json:"consent_recorded"`
		ConsentTimestamp              *time.Time `json:"consent_timestamp"`
		ProviderTxID                  string     `json:"provider_tx_id"`
		RequestNonce                  string     `json:"request_nonce"`
		SignatureVerified             bool       `json:"signature_verified"`
		ProviderRegisteredPhoneHash   string     `json:"provider_registered_phone_hash"`
		ProviderRegisteredPhoneMasked string     `json:"provider_registered_phone_masked"`
		PhoneMatchStatus              string     `json:"phone_match_status"`
		RetrievedLegalName            string     `json:"retrieved_legal_name"`
		FailureReason                 string     `json:"failure_reason"`
	}
	_ = json.Unmarshal(rawPayload, &p)
	if p.TargetTier != "" {
		s.TargetTier = p.TargetTier
	}
	s.CredentialType = p.CredentialType
	s.ConsentRecorded = p.ConsentRecorded
	s.ConsentTimestamp = p.ConsentTimestamp
	s.ProviderTxID = p.ProviderTxID
	s.RequestNonce = p.RequestNonce
	s.SignatureVerified = p.SignatureVerified
	s.ProviderRegisteredPhoneHash = p.ProviderRegisteredPhoneHash
	s.ProviderRegisteredPhoneMasked = p.ProviderRegisteredPhoneMasked
	s.PhoneMatchStatus = p.PhoneMatchStatus
	s.RetrievedLegalName = p.RetrievedLegalName
	s.FailureReason = p.FailureReason
	return &s, nil
}

func (r *NIDPRepo) GetLatestIdentitySessionByUser(ctx context.Context, userID int) (*models.IdentityVerificationSession, error) {
	var uid string
	err := r.db.QueryRow(ctx, `
		SELECT session_uid FROM verification_sessions
		WHERE session_kind = 'identity_kyc' AND user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID).Scan(&uid)
	if err != nil {
		return nil, err
	}
	return r.GetIdentitySessionByUID(ctx, uid)
}

func (r *NIDPRepo) GetActiveReconciliationByUser(ctx context.Context, userID int) (*models.PhoneReconciliationSession, error) {
	var uid string
	err := r.db.QueryRow(ctx, `
		SELECT session_uid FROM verification_sessions
		WHERE session_kind = 'phone_reconcile' AND user_id = $1
		  AND status IN ('pending', 'old_verified', 'provider_verified', 'both_verified')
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
	details["provider_code"] = providerCode
	var entID *int64
	if sessionID != nil {
		v := int64(*sessionID)
		entID = &v
	}
	return r.WriteAudit(ctx, AuditEvent{
		Domain:       "identity",
		Action:       action,
		ActorUserID:  actorUserID,
		TargetUserID: userID,
		EntityType:   "identity_session",
		EntityID:     entID,
		Status:       status,
		IPAddress:    actorIP,
		Details:      details,
	})
}

func (r *NIDPRepo) RecordProviderCallbackResult(ctx context.Context, sessionUID, providerCode, providerTxID, requestNonce, legalName, provPhoneHash, provPhoneMasked, rawEncrypted, newSessionStatus, phoneMatchStatus, accountPhone string) (*models.IdentityVerificationSession, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if providerTxID != "" {
		var existingID int64
		err = tx.QueryRow(ctx, `
			SELECT id FROM verification_sessions
			WHERE session_kind = 'identity_kyc' AND provider_code = $1
			  AND payload->>'provider_tx_id' = $2 AND session_uid != $3`,
			providerCode, providerTxID, sessionUID).Scan(&existingID)
		if err == nil {
			return nil, errors.New("replay detected: provider transaction ID already consumed")
		}
	}

	var id int64
	var curStatus, credHash string
	var userID int
	var expiresAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, status, secret_hash, expires_at
		FROM verification_sessions
		WHERE session_kind = 'identity_kyc' AND session_uid = $1
		FOR UPDATE`, sessionUID).Scan(&id, &userID, &curStatus, &credHash, &expiresAt)
	if err != nil {
		return nil, fmt.Errorf("identity session not found")
	}
	if curStatus == "verified" {
		return nil, errors.New("replay detected: identity session already verified")
	}
	if time.Now().After(expiresAt) {
		_, _ = tx.Exec(ctx, `UPDATE verification_sessions SET status = 'expired', updated_at = NOW() WHERE id = $1`, id)
		_ = tx.Commit(ctx)
		return nil, errors.New("identity verification session expired")
	}

	if credHash != "" {
		var otherVerifiedUser int
		if err := tx.QueryRow(ctx, `
			SELECT user_id FROM verification_sessions
			WHERE session_kind = 'identity_kyc' AND secret_hash = $1 AND status = 'verified' AND user_id != $2
			LIMIT 1`, credHash, userID).Scan(&otherVerifiedUser); err == nil {
			return nil, errors.New("this National ID is already verified on another HUNTIQ account")
		}
	}

	patchMap := map[string]interface{}{
		"signature_verified":               true,
		"retrieved_legal_name":             legalName,
		"provider_registered_phone_hash":   provPhoneHash,
		"provider_registered_phone_masked": provPhoneMasked,
		"raw_response_encrypted":           rawEncrypted,
		"phone_match_status":               phoneMatchStatus,
	}
	if providerTxID != "" {
		patchMap["provider_tx_id"] = providerTxID
	}
	if requestNonce != "" {
		patchMap["request_nonce"] = requestNonce
	}

	_, err = tx.Exec(ctx, `
		UPDATE verification_sessions
		SET status = $2, payload = payload || $3, updated_at = NOW()
		WHERE id = $1`,
		id, newSessionStatus, MarshalJSONB(patchMap),
	)
	if err != nil {
		return nil, err
	}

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

func (r *NIDPRepo) CompleteIdentityVerification(ctx context.Context, sessionUID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var sessID int64
	var userID int
	var legalName, providerRef, status, idMasked, credHash, credType, providerCode string
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, COALESCE(payload->>'retrieved_legal_name',''),
		       COALESCE(NULLIF(payload->>'provider_tx_id',''), session_uid),
		       status, identifier, secret_hash, COALESCE(payload->>'credential_type','national_id'), provider_code
		FROM verification_sessions
		WHERE session_kind = 'identity_kyc' AND session_uid = $1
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
		UPDATE verification_sessions
		SET status = 'verified', verified_at = $1, updated_at = $1
		WHERE id = $2`, now, sessID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE users
		SET legal_name = $1, legal_name_verified_at = $2, identity_verified = TRUE,
		    identity_verification_status = 'verified', identity_provider_reference = $3, updated_at = $2
		WHERE id = $4`, legalName, now, providerRef, userID)
	if err != nil {
		return err
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO identity_verifications
			(verification_kind, user_id, provider_code, credential_type, credential_id_hash, id_masked, full_legal_name,
			 phone_matched, phone_match_status, auth_reference, status, consent_recorded, consent_timestamp, verified_at, updated_at)
		VALUES ('national_id', $1, $2, $3, $4, $5, $6, TRUE, 'matched', $7, 'verified', TRUE, $8, $8, $8)
		ON CONFLICT (credential_id_hash)
		WHERE verification_kind = 'national_id' AND credential_id_hash IS NOT NULL AND credential_id_hash != ''
		DO UPDATE SET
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
	parentID := int64(p.IdentitySessionID)
	payload := MarshalJSONB(map[string]interface{}{
		"old_phone":                 p.OldPhone,
		"new_provider_phone_masked": p.NewProviderPhoneMasked,
	})
	return r.db.QueryRow(ctx, `
		INSERT INTO verification_sessions (
			session_kind, session_uid, user_id, parent_session_id, identifier,
			secret_hash, secret_encrypted, status, payload, expires_at
		) VALUES ('phone_reconcile', $1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id::int, created_at, updated_at`,
		p.ReconciliationUID, p.UserID, parentID, p.OldPhone,
		p.NewProviderPhoneHash, p.NewProviderPhoneEncrypted, p.Status, payload, p.ExpiresAt,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *NIDPRepo) GetPhoneReconciliationByUID(ctx context.Context, reconUID string) (*models.PhoneReconciliationSession, error) {
	var p models.PhoneReconciliationSession
	var rawPayload []byte
	err := r.db.QueryRow(ctx, `
		SELECT id::int, session_uid, user_id, COALESCE(parent_session_id,0)::int, identifier,
		       secret_hash, secret_encrypted, status, payload, expires_at, verified_at, created_at, updated_at
		FROM verification_sessions
		WHERE session_kind = 'phone_reconcile' AND session_uid = $1`, reconUID,
	).Scan(
		&p.ID, &p.ReconciliationUID, &p.UserID, &p.IdentitySessionID, &p.OldPhone,
		&p.NewProviderPhoneHash, &p.NewProviderPhoneEncrypted, &p.Status, &rawPayload,
		&p.ExpiresAt, &p.CompletedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	var pl struct {
		NewProviderPhoneMasked  string     `json:"new_provider_phone_masked"`
		OldPhoneVerifiedAt      *time.Time `json:"old_phone_verified_at"`
		ProviderPhoneVerifiedAt *time.Time `json:"provider_phone_verified_at"`
		ConflictUserID          *int       `json:"conflict_user_id"`
		FailureReason           string     `json:"failure_reason"`
	}
	_ = json.Unmarshal(rawPayload, &pl)
	p.NewProviderPhoneMasked = pl.NewProviderPhoneMasked
	p.OldPhoneVerifiedAt = pl.OldPhoneVerifiedAt
	p.ProviderPhoneVerifiedAt = pl.ProviderPhoneVerifiedAt
	p.ConflictUserID = pl.ConflictUserID
	p.FailureReason = pl.FailureReason
	return &p, nil
}

func (r *NIDPRepo) MarkReconciliationOldPhoneVerified(ctx context.Context, reconUID string, userID int) (*models.PhoneReconciliationSession, error) {
	_, err := r.db.Exec(ctx, `
		UPDATE verification_sessions
		SET payload = jsonb_set(payload, '{old_phone_verified_at}', to_jsonb(NOW())),
		    status = CASE WHEN payload->>'provider_phone_verified_at' IS NOT NULL THEN 'both_verified' ELSE 'old_verified' END,
		    updated_at = NOW()
		WHERE session_kind = 'phone_reconcile' AND session_uid = $1 AND user_id = $2
		  AND status IN ('pending', 'provider_verified', 'old_verified', 'both_verified')`,
		reconUID, userID)
	if err != nil {
		return nil, err
	}
	return r.GetPhoneReconciliationByUID(ctx, reconUID)
}

func (r *NIDPRepo) MarkReconciliationProviderPhoneVerified(ctx context.Context, reconUID string, userID int) (*models.PhoneReconciliationSession, error) {
	_, err := r.db.Exec(ctx, `
		UPDATE verification_sessions
		SET payload = jsonb_set(payload, '{provider_phone_verified_at}', to_jsonb(NOW())),
		    status = CASE WHEN payload->>'old_phone_verified_at' IS NOT NULL THEN 'both_verified' ELSE 'provider_verified' END,
		    updated_at = NOW()
		WHERE session_kind = 'phone_reconcile' AND session_uid = $1 AND user_id = $2
		  AND status IN ('pending', 'old_verified', 'provider_verified', 'both_verified')`,
		reconUID, userID)
	if err != nil {
		return nil, err
	}
	return r.GetPhoneReconciliationByUID(ctx, reconUID)
}

func (r *NIDPRepo) FinalizePhoneReconciliation(ctx context.Context, reconUID string, userID int, resolvedNewPhone, actorIP string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var recID, idSessionID int64
	var oldPhone, status, oldVerStr, provVerStr string
	var expiresAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, COALESCE(parent_session_id,0), identifier, status,
		       COALESCE(payload->>'old_phone_verified_at',''),
		       COALESCE(payload->>'provider_phone_verified_at',''), expires_at
		FROM verification_sessions
		WHERE session_kind = 'phone_reconcile' AND session_uid = $1 AND user_id = $2
		FOR UPDATE`, reconUID, userID).Scan(&recID, &idSessionID, &oldPhone, &status, &oldVerStr, &provVerStr, &expiresAt)
	if err != nil {
		return fmt.Errorf("reconciliation session not found")
	}
	if status == "completed" {
		return nil
	}
	if time.Now().After(expiresAt) {
		_, _ = tx.Exec(ctx, `UPDATE verification_sessions SET status = 'expired', updated_at = NOW() WHERE id = $1`, recID)
		_ = tx.Commit(ctx)
		return errors.New("phone reconciliation session expired")
	}
	if oldVerStr == "" || provVerStr == "" {
		return apperrors.PhoneReconciliationRequired("both existing HUNTIQ phone OTP and official provider phone OTP must be verified before updating your account phone")
	}

	pCanon, pLocal, pBare, raw, digits := calcPhoneVariants(resolvedNewPhone)
	var conflictUserID int
	err = tx.QueryRow(ctx, `
		SELECT id FROM users
		WHERE id != $1
		  AND (phone = $2 OR phone = $3 OR phone = $4 OR phone = $5 OR phone LIKE '%' || $6 || '%')
		LIMIT 1`, userID, pCanon, pLocal, pBare, raw, digits).Scan(&conflictUserID)
	if err == nil {
		patch := MarshalJSONB(map[string]interface{}{
			"conflict_user_id": conflictUserID,
			"failure_reason":   "Provider-registered phone number already belongs to another HUNTIQ account",
		})
		_, _ = tx.Exec(ctx, `
			UPDATE verification_sessions
			SET status = 'conflict', payload = payload || $1, updated_at = NOW()
			WHERE id = $2`, patch, recID)
		_ = tx.Commit(ctx)
		return apperrors.DuplicatePhoneConflict("this National ID registered phone number already belongs to another HUNTIQ account; silent account merge or overwrite is prohibited")
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	var legalName, providerRef string
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(payload->>'retrieved_legal_name', ''),
		       COALESCE(NULLIF(payload->>'provider_tx_id', ''), session_uid)
		FROM verification_sessions WHERE id = $1 FOR UPDATE`, idSessionID).Scan(&legalName, &providerRef)
	if err != nil || strings.TrimSpace(legalName) == "" {
		return errors.New("verified National ID payload missing legal name")
	}

	now := time.Now()
	_, err = tx.Exec(ctx, `
		UPDATE users
		SET phone = $1, phone_verified_at = $2,
		    integrated_phone_verified = TRUE, integrated_phone_verified_at = $2, integrated_verified_phone = $1,
		    legal_name = $3, legal_name_verified_at = $2,
		    identity_verified = TRUE, identity_verification_status = 'verified', identity_provider_reference = $4,
		    updated_at = $2
		WHERE id = $5`, pCanon, now, legalName, providerRef, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE verification_sessions
		SET status = 'completed', verified_at = $1, updated_at = $1
		WHERE id = $2`, now, recID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE verification_sessions
		SET status = 'verified', payload = jsonb_set(payload, '{phone_match_status}', '"reconciled"'), verified_at = $1, updated_at = $1
		WHERE id = $2`, now, idSessionID)
	if err != nil {
		return err
	}

	if err = WriteAuditTx(ctx, tx, AuditEvent{
		Domain:       "phone_change",
		Action:       "national_id_reconciliation",
		ActorUserID:  &userID,
		TargetUserID: &userID,
		EntityType:   "reconciliation",
		EntityUID:    reconUID,
		IPAddress:    actorIP,
		Details: map[string]interface{}{
			"old_phone":          oldPhone,
			"new_phone":          pCanon,
			"reason":             "national_id_reconciliation",
			"reconciliation_uid": reconUID,
		},
	}); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *NIDPRepo) ListIdentitySessionsAdmin(ctx context.Context, status string, page, limit int) ([]map[string]interface{}, int, error) {
	limit, page, offset := NormalizeLimitPage(limit, page, 30, 100)

	where := "WHERE s.session_kind = 'identity_kyc'"
	var args []interface{}
	if strings.TrimSpace(status) != "" && status != "all" {
		where += " AND s.status = $1"
		args = append(args, status)
	}

	var total int
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM verification_sessions s `+where, args...).Scan(&total)

	args = append(args, limit, offset)
	limitIdx := len(args) - 1
	offsetIdx := len(args)
	rows, err := r.db.Query(ctx, fmt.Sprintf(`
		SELECT s.id::int, s.session_uid, s.user_id, COALESCE(NULLIF(u.display_name,''), u.name), u.phone,
		       COALESCE(s.payload->>'target_tier', s.purpose), s.provider_code, s.identifier, s.status,
		       COALESCE(s.payload->>'phone_match_status',''),
		       COALESCE(s.payload->>'provider_registered_phone_masked',''),
		       COALESCE(s.payload->>'retrieved_legal_name',''),
		       COALESCE((s.payload->>'signature_verified')::bool, false),
		       COALESCE(s.payload->>'failure_reason',''), s.created_at, s.verified_at
		FROM verification_sessions s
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
