package repository

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/security"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
)

// Normal SMS OTP purposes (completely disjoint from National ID OTP purposes)
var AllowedNormalSMSPurposes = map[string]bool{
	"register":         true,
	"login":            true,
	"reset_password":   true,
	"phone_change":     true,
	"account_security": true,
	"admin_login":      true,
}

// National ID OTP purposes (completely disjoint from Normal SMS OTP purposes)
var AllowedNationalIDPurposes = map[string]bool{
	"national_id_verification":      true,
	"membership_upgrade_kyc":        true,
	"phone_reconciliation_provider": true,
}

type DualOTPRepo struct {
	db     *pgxpool.Pool
	crypto *security.OTPCrypto
}

func NewDualOTPRepo(db *pgxpool.Pool, crypto *security.OTPCrypto) *DualOTPRepo {
	return &DualOTPRepo{db: db, crypto: crypto}
}

func (r *DualOTPRepo) IsDevelopmentDatabase(ctx context.Context) (bool, error) {
	var name string
	if err := r.db.QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil {
		return false, err
	}
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.HasSuffix(name, "_dev") || strings.HasSuffix(name, "_development") || strings.HasSuffix(name, "_test"), nil
}

func generateNumericOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// CreateNormalSMSOTP issues a hashed Normal SMS OTP stored strictly with otp_category='normal_sms'.
// Raw plaintext OTP is NEVER stored in the database.
func (r *DualOTPRepo) CreateNormalSMSOTP(ctx context.Context, phone, email, purpose, userType, requestIP string, userID *int, ttlMinutes int) (string, error) {
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if !AllowedNormalSMSPurposes[purpose] {
		if AllowedNationalIDPurposes[purpose] {
			return "", apperrors.OTPWrongSystem("National ID OTP purposes must use the National ID OTP service, not Normal SMS OTP")
		}
		return "", fmt.Errorf("unsupported normal SMS OTP purpose: %s", purpose)
	}
	if r.crypto == nil {
		return "", errors.New("OTP crypto not configured")
	}
	if ttlMinutes <= 0 || ttlMinutes > 60 {
		ttlMinutes = 10
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	identifier := phone
	if identifier == "" {
		identifier = strings.ToLower(strings.TrimSpace(email))
	}
	if identifier == "" {
		return "", errors.New("phone or email required")
	}

	if phone != "" {
		pCanon, pLocal, pBare, raw, digits := calcPhoneVariants(phone)
		var blockedReason string
		if err := tx.QueryRow(ctx, `
			SELECT reason FROM blocked_phones
			WHERE (phone = $1 OR phone = $2 OR phone = $3 OR phone = $4 OR phone LIKE '%' || $5 || '%')
			  AND is_blocked = TRUE
			LIMIT 1`, pCanon, pLocal, pBare, raw, digits).Scan(&blockedReason); err == nil {
			return "", fmt.Errorf("this phone number is blocked for security reasons: %s", blockedReason)
		}

		// Rate limit: max 12 normal SMS OTP requests/hour global and 5/hour per purpose
		var globalHourly int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM otp_codes
			WHERE otp_category = 'normal_sms'
			  AND (phone = $1 OR phone = $2 OR phone = $3 OR phone = $4 OR phone LIKE '%' || $5 || '%')
			  AND created_at > NOW() - INTERVAL '1 hour'`,
			pCanon, pLocal, pBare, raw, digits).Scan(&globalHourly); err != nil {
			return "", err
		}
		if globalHourly >= 12 {
			return "", apperrors.New(apperrors.ErrOTPRateLimitOTP, "too many OTP requests this hour — please wait before requesting another code", 429)
		}

		var purposeHourly int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM otp_codes
			WHERE otp_category = 'normal_sms'
			  AND purpose = $6
			  AND (phone = $1 OR phone = $2 OR phone = $3 OR phone = $4 OR phone LIKE '%' || $5 || '%')
			  AND created_at > NOW() - INTERVAL '1 hour'`,
			pCanon, pLocal, pBare, raw, digits, purpose).Scan(&purposeHourly); err != nil {
			return "", err
		}
		if purposeHourly >= 5 {
			return "", apperrors.New(apperrors.ErrOTPRateLimitOTP, "too many OTP requests for this action — please wait before retrying", 429)
		}
	}

	plainCode, err := generateNumericOTP()
	if err != nil {
		return "", err
	}

	canonID := identifier
	if phone != "" {
		pCanon, _, _, _, _ := calcPhoneVariants(phone)
		canonID = pCanon
	}
	codeHash := r.crypto.HashOTP("normal_sms", canonID, purpose, plainCode)
	expiresAt := time.Now().Add(time.Duration(ttlMinutes) * time.Minute)

	if phone != "" {
		pCanon, pLocal, pBare, raw, digits := calcPhoneVariants(phone)
		_, _ = tx.Exec(ctx, `
			UPDATE otp_codes SET used = TRUE, status = 'expired'
			WHERE otp_category = 'normal_sms' AND purpose = $6 AND used = FALSE
			  AND (phone = $1 OR phone = $2 OR phone = $3 OR phone = $4 OR phone LIKE '%' || $5 || '%')`,
			pCanon, pLocal, pBare, raw, digits, purpose)
		_, err = tx.Exec(ctx, `
			INSERT INTO otp_codes (phone, email, code, code_encrypted, code_hash, otp_category, purpose, user_type, request_ip, user_id, expires_at, status, used)
			VALUES ($1, NULL, '[HASHED]', '[HASHED]', $2, 'normal_sms', $3, $4, $5, $6, $7, 'pending', FALSE)`,
			canonID, codeHash, purpose, userType, requestIP, userID, expiresAt)
	} else {
		_, _ = tx.Exec(ctx, `
			UPDATE otp_codes SET used = TRUE, status = 'expired'
			WHERE otp_category = 'normal_sms' AND LOWER(email) = LOWER($1) AND purpose = $2 AND used = FALSE`,
			canonID, purpose)
		_, err = tx.Exec(ctx, `
			INSERT INTO otp_codes (phone, email, code, code_encrypted, code_hash, otp_category, purpose, user_type, request_ip, user_id, expires_at, status, used)
			VALUES (NULL, $1, '[HASHED]', '[HASHED]', $2, 'normal_sms', $3, $4, $5, $6, $7, 'pending', FALSE)`,
			canonID, codeHash, purpose, userType, requestIP, userID, expiresAt)
	}
	if err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return plainCode, nil
}

// VerifyNormalSMSOTP verifies a Normal SMS OTP against code_hash with constant-time comparison and purpose+category isolation.
func (r *DualOTPRepo) VerifyNormalSMSOTP(ctx context.Context, phone, email, candidateCode, purpose string) error {
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if !AllowedNormalSMSPurposes[purpose] {
		if AllowedNationalIDPurposes[purpose] {
			return apperrors.OTPWrongSystem("cannot verify a National ID OTP via the Normal SMS OTP channel")
		}
		return apperrors.OTPExpired()
	}
	if r.crypto == nil {
		return errors.New("OTP crypto not configured")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return apperrors.OTPExpired()
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var rowID, attempts, maxAttempts int
	var storedHash, legacyEncrypted string
	var expiresAt time.Time
	var lockedUntil *time.Time
	var canonID string

	if phone != "" {
		pCanon, pLocal, pBare, raw, digits := calcPhoneVariants(phone)
		canonID = pCanon
		err = tx.QueryRow(ctx, `
			SELECT id, COALESCE(code_hash, ''), COALESCE(code_encrypted, ''), attempts, COALESCE(max_attempts, 5), expires_at, locked_until
			FROM otp_codes
			WHERE otp_category = 'normal_sms'
			  AND purpose = $6
			  AND used = FALSE
			  AND (phone = $1 OR phone = $2 OR phone = $3 OR phone = $4 OR phone LIKE '%' || $5 || '%')
			ORDER BY created_at DESC LIMIT 1
			FOR UPDATE`,
			pCanon, pLocal, pBare, raw, digits, purpose).Scan(
			&rowID, &storedHash, &legacyEncrypted, &attempts, &maxAttempts, &expiresAt, &lockedUntil,
		)
	} else {
		canonID = strings.ToLower(strings.TrimSpace(email))
		err = tx.QueryRow(ctx, `
			SELECT id, COALESCE(code_hash, ''), COALESCE(code_encrypted, ''), attempts, COALESCE(max_attempts, 5), expires_at, locked_until
			FROM otp_codes
			WHERE otp_category = 'normal_sms'
			  AND purpose = $2
			  AND used = FALSE
			  AND LOWER(email) = LOWER($1)
			ORDER BY created_at DESC LIMIT 1
			FOR UPDATE`,
			canonID, purpose).Scan(
			&rowID, &storedHash, &legacyEncrypted, &attempts, &maxAttempts, &expiresAt, &lockedUntil,
		)
	}
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.OTPExpired()
		}
		return apperrors.OTPExpired()
	}

	if lockedUntil != nil && lockedUntil.After(time.Now()) {
		return apperrors.OTPLocked(30)
	}
	if time.Now().After(expiresAt) {
		_, _ = tx.Exec(ctx, `UPDATE otp_codes SET used = TRUE, status = 'expired' WHERE id = $1`, rowID)
		_ = tx.Commit(ctx)
		return apperrors.OTPExpired()
	}

	matched := false
	if storedHash != "" {
		matched = r.crypto.VerifyOTPHash("normal_sms", canonID, purpose, candidateCode, storedHash)
	} else if legacyEncrypted != "" && legacyEncrypted != "[HASHED]" {
		if plain, decErr := r.crypto.DecryptOTP(legacyEncrypted); decErr == nil {
			matched = (plain == candidateCode)
		}
	}

	if !matched {
		newAttempts := attempts + 1
		if maxAttempts <= 0 {
			maxAttempts = 5
		}
		if newAttempts >= maxAttempts {
			_, _ = tx.Exec(ctx, `UPDATE otp_codes SET attempts = $1, locked_until = NOW() + INTERVAL '30 minutes', status = 'locked' WHERE id = $2`, newAttempts, rowID)
			_ = tx.Commit(ctx)
			return apperrors.OTPLocked(30)
		}
		_, _ = tx.Exec(ctx, `UPDATE otp_codes SET attempts = $1 WHERE id = $2`, newAttempts, rowID)
		_ = tx.Commit(ctx)
		return apperrors.OTPInvalid(maxAttempts - newAttempts)
	}

	_, err = tx.Exec(ctx, `UPDATE otp_codes SET used = TRUE, status = 'verified', verified_at = NOW() WHERE id = $1`, rowID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *DualOTPRepo) InvalidateNormalSMSOTP(ctx context.Context, phone, purpose string) error {
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if !AllowedNormalSMSPurposes[purpose] || strings.TrimSpace(phone) == "" {
		return errors.New("invalid OTP identity or purpose")
	}
	pCanon, pLocal, pBare, raw, digits := calcPhoneVariants(phone)
	_, err := r.db.Exec(ctx, `
		UPDATE otp_codes
		SET used = TRUE, status = 'expired'
		WHERE otp_category = 'normal_sms'
		  AND purpose = $6
		  AND used = FALSE
		  AND (phone = $1 OR phone = $2 OR phone = $3 OR phone = $4 OR phone LIKE '%' || $5 || '%')`,
		pCanon, pLocal, pBare, raw, digits, purpose)
	return err
}

// NormalSMSOTPStatus returns state metadata only; it never reads or returns an OTP value.
func (r *DualOTPRepo) NormalSMSOTPStatus(ctx context.Context, phone, purpose string) (string, time.Time, error) {
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if !AllowedNormalSMSPurposes[purpose] || strings.TrimSpace(phone) == "" {
		return "", time.Time{}, errors.New("invalid OTP identity or purpose")
	}
	pCanon, pLocal, pBare, raw, digits := calcPhoneVariants(phone)
	var status string
	var expiresAt time.Time
	if err := r.db.QueryRow(ctx, `
		SELECT status, expires_at
		FROM otp_codes
		WHERE otp_category='normal_sms' AND purpose=$6
		  AND (phone=$1 OR phone=$2 OR phone=$3 OR phone=$4 OR phone LIKE '%' || $5 || '%')
		ORDER BY created_at DESC
		LIMIT 1`, pCanon, pLocal, pBare, raw, digits, purpose).Scan(&status, &expiresAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "missing", time.Time{}, nil
		}
		return "", time.Time{}, err
	}
	if status == "pending" && time.Now().After(expiresAt) {
		status = "expired"
	}
	return status, expiresAt, nil
}

// CreateNationalIDOTPSession creates an isolated OTP session bound strictly to the identity provider's registered phone.
func (r *DualOTPRepo) CreateNationalIDOTPSession(ctx context.Context, userID int, identitySessionID *int, purpose, providerCode, providerPhoneNormalized, providerPhoneMasked string, ttlMinutes int) (*models.NationalIDOTPSession, string, error) {
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if !AllowedNationalIDPurposes[purpose] {
		return nil, "", apperrors.OTPWrongSystem("Normal SMS OTP purposes cannot be executed via the National ID OTP channel")
	}
	if r.crypto == nil {
		return nil, "", errors.New("OTP crypto not configured")
	}
	if ttlMinutes <= 0 || ttlMinutes > 15 {
		ttlMinutes = 5
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Enforce National ID OTP hourly rate limit (max 5/hour per user)
	var hourlyCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM verification_sessions
		WHERE session_kind = 'nid_otp' AND user_id = $1 AND created_at > NOW() - INTERVAL '1 hour'`, userID).Scan(&hourlyCount); err != nil {
		return nil, "", err
	}
	if hourlyCount >= 5 {
		return nil, "", apperrors.New(apperrors.ErrOTPRateLimitOTP, "too many National ID verification OTP requests — please wait before trying again", 429)
	}

	// Expire any active unused National ID OTP sessions for this user + purpose
	_, _ = tx.Exec(ctx, `
		UPDATE verification_sessions
		SET used = TRUE, status = 'expired', updated_at = NOW()
		WHERE session_kind = 'nid_otp' AND user_id = $1 AND purpose = $2 AND used = FALSE`, userID, purpose)

	plainCode, err := generateNumericOTP()
	if err != nil {
		return nil, "", err
	}
	uidToken, err := security.RandomHexToken(12)
	if err != nil {
		return nil, "", err
	}
	sessionUID := "NID-OTP-" + strings.ToUpper(uidToken)
	phoneHash := r.crypto.HashIdentifier("nidp_phone", providerPhoneNormalized)
	codeHash := r.crypto.HashOTP("national_id", fmt.Sprintf("%d:%s", userID, phoneHash), purpose, plainCode)
	expiresAt := time.Now().Add(time.Duration(ttlMinutes) * time.Minute)

	var parentSessID *int64
	if identitySessionID != nil {
		v := int64(*identitySessionID)
		parentSessID = &v
	}

	var sess models.NationalIDOTPSession
	err = tx.QueryRow(ctx, `
		INSERT INTO verification_sessions
			(session_kind, session_uid, user_id, parent_session_id, purpose, provider_code, identifier, secret_hash, payload, expires_at)
		VALUES ('nid_otp', $1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id::int, session_uid, user_id, parent_session_id::int, purpose, provider_code, identifier, attempts, max_attempts, status, used, expires_at, created_at`,
		sessionUID, userID, parentSessID, purpose, providerCode, providerPhoneMasked, codeHash,
		MarshalJSONB(map[string]interface{}{"provider_phone_hash": phoneHash, "provider_phone_masked": providerPhoneMasked}), expiresAt,
	).Scan(
		&sess.ID, &sess.SessionUID, &sess.UserID, &sess.IdentitySessionID,
		&sess.Purpose, &sess.ProviderCode, &sess.ProviderPhoneMasked,
		&sess.Attempts, &sess.MaxAttempts, &sess.Status, &sess.Used,
		&sess.ExpiresAt, &sess.CreatedAt,
	)
	if err != nil {
		return nil, "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, "", err
	}
	return &sess, plainCode, nil
}

// VerifyNationalIDOTPSession verifies a National ID OTP strictly bound to userID + purpose + provider phone hash.
func (r *DualOTPRepo) VerifyNationalIDOTPSession(ctx context.Context, userID int, sessionUID, purpose, candidateCode string) (*models.NationalIDOTPSession, error) {
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if !AllowedNationalIDPurposes[purpose] {
		return nil, apperrors.OTPWrongSystem("Normal SMS OTP purpose rejected on National ID OTP endpoint")
	}
	if r.crypto == nil {
		return nil, errors.New("OTP crypto not configured")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, apperrors.OTPExpired()
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var sess models.NationalIDOTPSession
	q := `
		SELECT id::int, session_uid, user_id, parent_session_id::int, purpose, provider_code,
		       COALESCE(payload->>'provider_phone_hash',''), identifier, secret_hash,
		       attempts, max_attempts, status, used, locked_until, expires_at, verified_at, created_at
		FROM verification_sessions
		WHERE session_kind = 'nid_otp' AND user_id = $1 AND purpose = $2 AND used = FALSE`
	args := []interface{}{userID, purpose}
	if strings.TrimSpace(sessionUID) != "" {
		q += ` AND session_uid = $3`
		args = append(args, strings.TrimSpace(sessionUID))
	}
	q += ` ORDER BY created_at DESC LIMIT 1 FOR UPDATE`

	if err := tx.QueryRow(ctx, q, args...).Scan(
		&sess.ID, &sess.SessionUID, &sess.UserID, &sess.IdentitySessionID,
		&sess.Purpose, &sess.ProviderCode, &sess.ProviderPhoneHash,
		&sess.ProviderPhoneMasked, &sess.CodeHash, &sess.Attempts,
		&sess.MaxAttempts, &sess.Status, &sess.Used, &sess.LockedUntil,
		&sess.ExpiresAt, &sess.VerifiedAt, &sess.CreatedAt,
	); err != nil {
		return nil, apperrors.OTPExpired()
	}

	if sess.LockedUntil != nil && sess.LockedUntil.After(time.Now()) {
		return nil, apperrors.OTPLocked(30)
	}
	if time.Now().After(sess.ExpiresAt) {
		_, _ = tx.Exec(ctx, `UPDATE verification_sessions SET used = TRUE, status = 'expired', updated_at = NOW() WHERE id = $1`, sess.ID)
		_ = tx.Commit(ctx)
		return nil, apperrors.OTPExpired()
	}

	if !r.crypto.VerifyOTPHash("national_id", fmt.Sprintf("%d:%s", userID, sess.ProviderPhoneHash), purpose, candidateCode, sess.CodeHash) {
		newAttempts := sess.Attempts + 1
		maxAttempts := sess.MaxAttempts
		if maxAttempts <= 0 {
			maxAttempts = 5
		}
		if newAttempts >= maxAttempts {
			_, _ = tx.Exec(ctx, `UPDATE verification_sessions SET attempts = $1, locked_until = NOW() + INTERVAL '30 minutes', status = 'locked', updated_at = NOW() WHERE id = $2`, newAttempts, sess.ID)
			_ = tx.Commit(ctx)
			return nil, apperrors.OTPLocked(30)
		}
		_, _ = tx.Exec(ctx, `UPDATE verification_sessions SET attempts = $1, updated_at = NOW() WHERE id = $2`, newAttempts, sess.ID)
		_ = tx.Commit(ctx)
		return nil, apperrors.OTPInvalid(maxAttempts - newAttempts)
	}

	now := time.Now()
	_, err = tx.Exec(ctx, `
		UPDATE verification_sessions
		SET used = TRUE, status = 'verified', verified_at = $1, updated_at = $1
		WHERE id = $2`, now, sess.ID)
	if err != nil {
		return nil, err
	}
	sess.Used = true
	sess.Status = "verified"
	sess.VerifiedAt = &now
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &sess, nil
}
