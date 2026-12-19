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
)

type IdentityRepo struct {
	db *pgxpool.Pool
}

func NewIdentityRepo(db *pgxpool.Pool) *IdentityRepo {
	return &IdentityRepo{db: db}
}

// CreateIdentityVerification registers an official national identity verification record.
func (r *IdentityRepo) CreateIdentityVerification(ctx context.Context, v *models.IdentityVerification) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Check if credential hash is already registered to another user (anti-duplicate account rule)
	var existingUserID int
	err = tx.QueryRow(ctx, `SELECT user_id FROM identity_verifications WHERE credential_id_hash = $1`, v.CredentialIDHash).Scan(&existingUserID)
	if err == nil {
		if existingUserID != v.UserID {
			return fmt.Errorf("credential already registered to another individual account")
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	metaBytes, _ := json.Marshal(v.VerificationMetadata)

	query := `
		INSERT INTO identity_verifications (
			user_id, provider_code, credential_type, credential_id_hash, id_masked,
			full_legal_name, phone_matched, phone_match_status, auth_reference,
			status, consent_recorded, consent_timestamp, verification_metadata,
			verified_at, expires_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, NOW(), NOW()
		)
		ON CONFLICT (credential_id_hash) DO UPDATE SET
			full_legal_name = EXCLUDED.full_legal_name,
			provider_code = EXCLUDED.provider_code,
			auth_reference = EXCLUDED.auth_reference,
			status = EXCLUDED.status,
			phone_matched = EXCLUDED.phone_matched,
			phone_match_status = EXCLUDED.phone_match_status,
			verified_at = EXCLUDED.verified_at,
			verification_metadata = EXCLUDED.verification_metadata,
			updated_at = NOW()
		RETURNING id
	`
	err = tx.QueryRow(ctx, query,
		v.UserID, v.ProviderCode, v.CredentialType, v.CredentialIDHash, v.IDMasked,
		v.FullLegalName, v.PhoneMatched, v.PhoneMatchStatus, v.AuthReference,
		v.Status, v.ConsentRecorded, v.ConsentTimestamp, metaBytes,
		v.VerifiedAt, v.ExpiresAt,
	).Scan(&v.ID)
	if err != nil {
		return err
	}

	// Never overwrite users.name / display_name on identity verification.
	// Only update authoritative verification metadata.
	if v.Status == models.IdentityStatusVerified {
		_, err = tx.Exec(ctx, `
			UPDATE users
			SET identity_verified = true,
			    identity_verification_status = 'verified',
			    legal_name = $1,
			    legal_name_verified_at = COALESCE(legal_name_verified_at, NOW()),
			    identity_provider_reference = COALESCE(NULLIF($2,''), identity_provider_reference),
			    updated_at = NOW()
			WHERE id = $3`, v.FullLegalName, v.AuthReference, v.UserID)
		if err != nil {
			return fmt.Errorf("failed to mark user identity verified: %w", err)
		}
	}

	return tx.Commit(ctx)
}

// GetIdentityVerificationByUserID fetches the verification record for a user.
func (r *IdentityRepo) GetIdentityVerificationByUserID(ctx context.Context, userID int) (*models.IdentityVerification, error) {
	var v models.IdentityVerification
	var metaBytes []byte

	query := `
		SELECT id, user_id, provider_code, credential_type, id_masked, full_legal_name,
		       phone_matched, phone_match_status, auth_reference, status, consent_recorded,
		       consent_timestamp, verification_metadata, exception_reason, reviewed_by,
		       verified_at, expires_at, created_at, updated_at
		FROM identity_verifications
		WHERE user_id = $1
		ORDER BY id DESC
		LIMIT 1
	`
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&v.ID, &v.UserID, &v.ProviderCode, &v.CredentialType, &v.IDMasked, &v.FullLegalName,
		&v.PhoneMatched, &v.PhoneMatchStatus, &v.AuthReference, &v.Status, &v.ConsentRecorded,
		&v.ConsentTimestamp, &metaBytes, &v.ExceptionReason, &v.ReviewedBy,
		&v.VerifiedAt, &v.ExpiresAt, &v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if len(metaBytes) > 0 {
		_ = json.Unmarshal(metaBytes, &v.VerificationMetadata)
	}

	return &v, nil
}

// UpdateIdentityStatus allows KYC Officers to resolve identity exceptions with an audit trail.
func (r *IdentityRepo) UpdateIdentityStatus(ctx context.Context, id int64, status string, reviewerID int, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID int
	err = tx.QueryRow(ctx, `
		UPDATE identity_verifications
		SET status = $1, reviewed_by = $2, exception_reason = $3,
		    verified_at = CASE WHEN $1 = 'verified' THEN NOW() ELSE verified_at END,
		    updated_at = NOW()
		WHERE id = $4
		RETURNING user_id
	`, status, reviewerID, reason, id).Scan(&userID)
	if err != nil {
		return err
	}
	if userID == reviewerID {
		return errors.New("maker-checker separation: reviewer cannot approve or resolve their own identity verification")
	}

	isVerified := status == models.IdentityStatusVerified
	idStatus := status
	if isVerified {
		idStatus = "verified"
	}
	_, err = tx.Exec(ctx, `UPDATE users SET identity_verified = $1, identity_verification_status = $2, updated_at = NOW() WHERE id = $3`, isVerified, idStatus, userID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// ListPendingIdentityVerifications returns paginated pending identity records for review.
func (r *IdentityRepo) ListPendingIdentityVerifications(ctx context.Context, limit, offset int) ([]models.IdentityVerification, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	var total int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM identity_verifications WHERE status = 'pending' OR status = 'escalated'`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, provider_code, credential_type, id_masked, full_legal_name,
		       phone_matched, phone_match_status, auth_reference, status, consent_recorded,
		       consent_timestamp, exception_reason, reviewed_by, verified_at, expires_at, created_at, updated_at
		FROM identity_verifications
		WHERE status = 'pending' OR status = 'escalated'
		ORDER BY created_at ASC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.IdentityVerification
	for rows.Next() {
		var v models.IdentityVerification
		if err := rows.Scan(
			&v.ID, &v.UserID, &v.ProviderCode, &v.CredentialType, &v.IDMasked, &v.FullLegalName,
			&v.PhoneMatched, &v.PhoneMatchStatus, &v.AuthReference, &v.Status, &v.ConsentRecorded,
			&v.ConsentTimestamp, &v.ExceptionReason, &v.ReviewedBy, &v.VerifiedAt, &v.ExpiresAt,
			&v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, v)
	}

	return list, total, nil
}

// RecordVerifiedPhone stores an OTP-verified phone proof tied to the authenticated user for integrated KYC upgrades.
func (r *IdentityRepo) RecordVerifiedPhone(ctx context.Context, userID int, phone, purpose string) error {
	if purpose == "" {
		purpose = "tier_upgrade"
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO verification_sessions (session_kind, session_uid, user_id, purpose, identifier, status, verified_at, expires_at, created_at, updated_at)
		VALUES ('phone_verified', 'PV-' || $1::text || '-' || $2, $1, $3, $2, 'verified', NOW(), NOW() + INTERVAL '24 hours', NOW(), NOW())
		ON CONFLICT (session_kind, session_uid) DO UPDATE SET verified_at = NOW(), expires_at = NOW() + INTERVAL '24 hours', status = 'verified', updated_at = NOW()
	`, userID, phone, purpose)
	if err != nil {
		return fmt.Errorf("record phone verification: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE users
		SET integrated_phone_verified = true,
		    integrated_verified_phone = $1,
		    integrated_phone_verified_at = NOW(),
		    updated_at = NOW()
		WHERE id = $2
	`, phone, userID)
	if err != nil {
		return fmt.Errorf("update user integrated phone status: %w", err)
	}

	return tx.Commit(ctx)
}

// HasVerifiedPhoneForUpgrade verifies server-side whether the user has an active verified integrated phone.
func (r *IdentityRepo) HasVerifiedPhoneForUpgrade(ctx context.Context, userID int, candidatePhone string) (bool, string, error) {
	var userFlag bool
	var storedPhone string
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(integrated_phone_verified, false), COALESCE(integrated_verified_phone, '')
		FROM users WHERE id = $1
	`, userID).Scan(&userFlag, &storedPhone)
	if err != nil {
		return false, "", err
	}

	var recentPhone string
	err2 := r.db.QueryRow(ctx, `
		SELECT identifier
		FROM verification_sessions
		WHERE session_kind = 'phone_verified' AND user_id = $1 AND expires_at > NOW()
		ORDER BY verified_at DESC
		LIMIT 1
	`, userID).Scan(&recentPhone)
	if err2 == nil && recentPhone != "" {
		return true, recentPhone, nil
	}

	if userFlag && storedPhone != "" {
		return true, storedPhone, nil
	}
	return false, storedPhone, nil
}

// GetUpgradeKYCRequirements evaluates authoritative National ID, Gold->Premium carry-over pass,
// and direct-Premium integrated phone requirements for a given user & upgrade target.
func (r *IdentityRepo) GetUpgradeKYCRequirements(ctx context.Context, userID int, track, targetTier string) (*models.UpgradeKYCRequirements, error) {
	trackClean := strings.ToLower(strings.TrimSpace(track))
	if trackClean != "buyer" {
		trackClean = "seller"
	}
	targetClean := strings.ToLower(strings.TrimSpace(targetTier))
	if targetClean != "gold" && targetClean != "premium" && targetClean != "ultra" {
		targetClean = "gold"
	}

	var accountPhone, sellerTier, buyerTier, memTier, idStatus, storedVerifiedPhone string
	var legalName *string
	var userIDVerified, integratedPhoneVerified bool
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(phone, ''),
		       CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (tier_expires_at IS NOT NULL AND tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(tier::text, 'normal') END,
		       CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (buyer_tier_expires_at IS NOT NULL AND buyer_tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(buyer_tier::text, 'normal') END,
		       CASE WHEN membership_expires_at IS NOT NULL AND membership_expires_at <= NOW() THEN 'normal' ELSE COALESCE(membership_tier, 'normal') END,
		       COALESCE(identity_verification_status, 'unverified'),
		       legal_name,
		       COALESCE(identity_verified, false),
		       COALESCE(integrated_phone_verified, false),
		       COALESCE(integrated_verified_phone, '')
		FROM users
		WHERE id = $1
	`, userID).Scan(&accountPhone, &sellerTier, &buyerTier, &memTier, &idStatus, &legalName, &userIDVerified, &integratedPhoneVerified, &storedVerifiedPhone)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	effUser := models.User{MembershipTier: memTier, Tier: sellerTier, BuyerTier: buyerTier}
	currentTier := effUser.EffectiveTier()

	req := &models.UpgradeKYCRequirements{
		Track:                trackClean,
		CurrentTier:          currentTier,
		TargetTier:           targetClean,
		AccountPhone:         accountPhone,
		RequiresNationalID:   true,
		MissingRequirements:  []string{},
		IsEligibleToCheckout: false,
	}

	if idStatus == "verified" && legalName != nil && strings.TrimSpace(*legalName) != "" {
		req.HasVerifiedNationalID = true
		req.FullLegalName = *legalName
		if idVer, idErr := r.GetIdentityVerificationByUserID(ctx, userID); idErr == nil && idVer != nil {
			req.NationalIDMasked = idVer.IDMasked
			req.IdentityAuthReference = idVer.AuthReference
			req.IdentityProviderCode = idVer.ProviderCode
			if idVer.VerifiedAt != nil {
				formatted := idVer.VerifiedAt.Format(time.RFC3339)
				req.IdentityVerifiedAt = &formatted
			}
		}
	} else {
		_ = userIDVerified
	}

	// Strict progressive carry-over: verified National ID on Gold carries forward to Premium & ULTRA.
	if (targetClean == "premium" || targetClean == "ultra") && (currentTier == "gold" || currentTier == "premium") && req.HasVerifiedNationalID {
		req.CanCarryOverNationalID = true
	}

	hasPhone, verifiedPhone, _ := r.HasVerifiedPhoneForUpgrade(ctx, userID, "")
	if hasPhone {
		req.HasIntegratedPhoneVerified = true
		req.IntegratedVerifiedPhone = verifiedPhone
	} else if integratedPhoneVerified && storedVerifiedPhone != "" {
		req.HasIntegratedPhoneVerified = true
		req.IntegratedVerifiedPhone = storedVerifiedPhone
	}

	if !req.HasVerifiedNationalID {
		req.MissingRequirements = append(req.MissingRequirements, "national_id")
	}

	req.IsEligibleToCheckout = len(req.MissingRequirements) == 0
	return req, nil
}
