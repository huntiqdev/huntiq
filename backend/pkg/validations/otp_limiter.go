package validations

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// MaxOTPAttempts is the maximum number of failed OTP attempts before blocking
	MaxOTPAttempts = 5
	
	// OTPBlockDuration is how long a phone number is blocked after exceeding max attempts
	OTPBlockDuration = 24 * time.Hour
)

// OTPLimitStatus represents the current OTP attempt status for a phone number
type OTPLimitStatus struct {
	IsBlocked          bool
	RemainingAttempts  int
	BlockedUntil       *time.Time
	CurrentAttempts    int
}

// CheckOTPLimit verifies if a phone number is allowed to request/verify OTP
// Returns the current status including remaining attempts and block status
func CheckOTPLimit(ctx context.Context, db *pgxpool.Pool, phone string) (*OTPLimitStatus, error) {
	var attemptCount int
	var blockedUntil *time.Time
	var lastAttempt *time.Time

	query := `
		SELECT attempts, blocked_until, last_attempt_at
		FROM (
			SELECT attempts, locked_until AS blocked_until, updated_at AS last_attempt_at
			FROM verification_sessions
			WHERE session_kind = 'otp_attempt' AND identifier = $1
		) s
	`
	
	err := db.QueryRow(ctx, query, phone).Scan(&attemptCount, &blockedUntil, &lastAttempt)
	if err != nil {
		// No record exists - phone is clean, all attempts available
		if err.Error() == "no rows in result set" {
			return &OTPLimitStatus{
				IsBlocked:         false,
				RemainingAttempts: MaxOTPAttempts,
				CurrentAttempts:   0,
			}, nil
		}
		return nil, fmt.Errorf("failed to check OTP limit: %w", err)
	}

	// Check if phone is currently blocked
	if blockedUntil != nil && time.Now().Before(*blockedUntil) {
		return &OTPLimitStatus{
			IsBlocked:         true,
			RemainingAttempts: 0,
			BlockedUntil:      blockedUntil,
			CurrentAttempts:   attemptCount,
		}, nil
	}

	// If block expired, reset the counter
	if blockedUntil != nil && time.Now().After(*blockedUntil) {
		resetQuery := `
			UPDATE verification_sessions
			SET attempts = 0, locked_until = NULL, status = 'active', updated_at = NOW()
			WHERE session_kind = 'otp_attempt' AND identifier = $1
		`
		_, err := db.Exec(ctx, resetQuery, phone)
		if err != nil {
			return nil, fmt.Errorf("failed to reset expired block: %w", err)
		}
		attemptCount = 0
	}

	remaining := MaxOTPAttempts - attemptCount
	if remaining < 0 {
		remaining = 0
	}

	return &OTPLimitStatus{
		IsBlocked:         false,
		RemainingAttempts: remaining,
		CurrentAttempts:   attemptCount,
	}, nil
}

// RecordOTPAttempt records an OTP verification attempt (success or failure)
// If the attempt is successful, resets the counter
// If failed and exceeds max attempts, blocks the phone for 24 hours
func RecordOTPAttempt(ctx context.Context, db *pgxpool.Pool, phone string, success bool) error {
	if success {
		// Success - reset counter
		query := `
			INSERT INTO verification_sessions (session_kind, session_uid, identifier, status, attempts, locked_until, updated_at)
			VALUES ('otp_attempt', 'OA-' || $1, $1, 'active', 0, NULL, NOW())
			ON CONFLICT (session_kind, session_uid)
			DO UPDATE SET
				attempts = 0,
				locked_until = NULL,
				status = 'active',
				updated_at = NOW()
		`
		_, err := db.Exec(ctx, query, phone)
		return err
	}

	// Failure - increment counter
	query := `
		INSERT INTO verification_sessions (session_kind, session_uid, identifier, status, attempts, created_at, updated_at)
		VALUES ('otp_attempt', 'OA-' || $1, $1, 'active', 1, NOW(), NOW())
		ON CONFLICT (session_kind, session_uid)
		DO UPDATE SET
			attempts = verification_sessions.attempts + 1,
			updated_at = NOW()
		RETURNING attempts
	`

	var newCount int
	err := db.QueryRow(ctx, query, phone).Scan(&newCount)
	if err != nil {
		return fmt.Errorf("failed to record OTP attempt: %w", err)
	}

	// If exceeded max attempts, block the phone
	if newCount >= MaxOTPAttempts {
		blockUntil := time.Now().Add(OTPBlockDuration)
		blockQuery := `
			UPDATE verification_sessions
			SET locked_until = $1, expires_at = $1, status = 'locked', updated_at = NOW()
			WHERE session_kind = 'otp_attempt' AND identifier = $2
		`
		_, err := db.Exec(ctx, blockQuery, blockUntil, phone)
		if err != nil {
			return fmt.Errorf("failed to block phone: %w", err)
		}
	}

	return nil
}

// UnblockPhone manually unblocks a phone number (admin override)
func UnblockPhone(ctx context.Context, db *pgxpool.Pool, phone string) error {
	query := `
		UPDATE verification_sessions
		SET attempts = 0, locked_until = NULL, status = 'active', updated_at = NOW()
		WHERE session_kind = 'otp_attempt' AND identifier = $1
	`
	_, err := db.Exec(ctx, query, phone)
	return err
}

// GetBlockedPhones returns a list of currently blocked phone numbers
func GetBlockedPhones(ctx context.Context, db *pgxpool.Pool) ([]string, error) {
	query := `
		SELECT identifier
		FROM verification_sessions
		WHERE session_kind = 'otp_attempt' AND locked_until IS NOT NULL AND locked_until > NOW()
		ORDER BY locked_until DESC
	`
	
	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var phones []string
	for rows.Next() {
		var phone string
		if err := rows.Scan(&phone); err != nil {
			return nil, err
		}
		phones = append(phones, phone)
	}
	
	return phones, rows.Err()
}
