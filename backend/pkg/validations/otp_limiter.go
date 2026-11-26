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
		SELECT attempt_count, blocked_until, last_attempt_at
		FROM otp_attempt_tracking
		WHERE phone = $1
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
			UPDATE otp_attempt_tracking
			SET attempt_count = 0, blocked_until = NULL, updated_at = NOW()
			WHERE phone = $1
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
			INSERT INTO otp_attempt_tracking (phone, attempt_count, last_attempt_at, updated_at)
			VALUES ($1, 0, NOW(), NOW())
			ON CONFLICT (phone) 
			DO UPDATE SET 
				attempt_count = 0,
				blocked_until = NULL,
				last_attempt_at = NOW(),
				updated_at = NOW()
		`
		_, err := db.Exec(ctx, query, phone)
		return err
	}

	// Failure - increment counter
	query := `
		INSERT INTO otp_attempt_tracking (phone, attempt_count, last_attempt_at, first_attempt_at, updated_at)
		VALUES ($1, 1, NOW(), NOW(), NOW())
		ON CONFLICT (phone) 
		DO UPDATE SET 
			attempt_count = otp_attempt_tracking.attempt_count + 1,
			last_attempt_at = NOW(),
			updated_at = NOW()
		RETURNING attempt_count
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
			UPDATE otp_attempt_tracking
			SET blocked_until = $1, updated_at = NOW()
			WHERE phone = $2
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
		UPDATE otp_attempt_tracking
		SET attempt_count = 0, blocked_until = NULL, updated_at = NOW()
		WHERE phone = $1
	`
	_, err := db.Exec(ctx, query, phone)
	return err
}

// GetBlockedPhones returns a list of currently blocked phone numbers
func GetBlockedPhones(ctx context.Context, db *pgxpool.Pool) ([]string, error) {
	query := `
		SELECT phone
		FROM otp_attempt_tracking
		WHERE blocked_until IS NOT NULL AND blocked_until > NOW()
		ORDER BY blocked_until DESC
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
