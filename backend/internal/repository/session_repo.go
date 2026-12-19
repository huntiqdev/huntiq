package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

var (
	ErrSessionNotFound = errors.New("refresh token not found")
	ErrSessionRevoked  = errors.New("refresh token has been revoked")
	ErrSessionExpired  = errors.New("refresh token has expired")
)

type SessionRepo struct {
	db *pgxpool.Pool
}

func NewSessionRepo(db *pgxpool.Pool) *SessionRepo {
	return &SessionRepo{db: db}
}

// CreateRefreshToken stores a newly issued refresh token in the database
func (r *SessionRepo) CreateRefreshToken(ctx context.Context, token *models.UserRefreshToken) error {
	query := `
		INSERT INTO user_refresh_tokens (
			id, user_id, family_id, token_hash, parent_token_hash,
		is_revoked, expires_at, user_agent, ip_address, created_at, last_used_at,
			auth_session_id_hash
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	if token.ID == uuid.Nil {
		token.ID = uuid.New()
	}
	now := time.Now()
	if token.CreatedAt.IsZero() {
		token.CreatedAt = now
	}
	if token.LastUsedAt.IsZero() {
		token.LastUsedAt = now
	}

	_, err := r.db.Exec(ctx, query,
		token.ID,
		token.UserID,
		token.FamilyID,
		token.TokenHash,
		token.ParentTokenHash,
		token.IsRevoked,
		token.ExpiresAt,
		token.UserAgent,
		token.IPAddress,
		token.CreatedAt,
		token.LastUsedAt,
		token.AuthSessionIDHash,
	)
	return err
}

// GetRefreshTokenByHash retrieves a refresh token record by its SHA-256 hash
func (r *SessionRepo) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*models.UserRefreshToken, error) {
	query := `
		SELECT id, user_id, family_id, token_hash, COALESCE(parent_token_hash, ''),
		       is_revoked, COALESCE(revocation_reason, ''), revoked_at,
		       expires_at, COALESCE(user_agent, ''), COALESCE(ip_address, ''),
		       created_at, last_used_at, COALESCE(auth_session_id_hash, '')
		FROM user_refresh_tokens
		WHERE token_hash = $1
	`
	row := r.db.QueryRow(ctx, query, tokenHash)

	var t models.UserRefreshToken
	err := row.Scan(
		&t.ID,
		&t.UserID,
		&t.FamilyID,
		&t.TokenHash,
		&t.ParentTokenHash,
		&t.IsRevoked,
		&t.RevocationReason,
		&t.RevokedAt,
		&t.ExpiresAt,
		&t.UserAgent,
		&t.IPAddress,
		&t.CreatedAt,
		&t.LastUsedAt,
		&t.AuthSessionIDHash,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}
	return &t, nil
}

// RotateRefreshToken atomically consumes the old refresh token and inserts the new one
func (r *SessionRepo) RotateRefreshToken(ctx context.Context, oldTokenID uuid.UUID, newToken *models.UserRefreshToken) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Serialize rotation against login replacement. A stale refresh token must not
	// mint credentials after a different session becomes authoritative.
	var currentHash string
	var sessionValid bool
	if err := tx.QueryRow(ctx, `SELECT session_id_hash, expires_at > NOW() FROM user_auth_sessions WHERE user_id = $1 FOR UPDATE`, newToken.UserID).Scan(&currentHash, &sessionValid); err != nil {
		return ErrSessionRevoked
	}
	if !sessionValid || currentHash != newToken.AuthSessionIDHash {
		return ErrSessionRevoked
	}

	// 1. Mark old token as revoked/rotated
	updateQuery := `
		UPDATE user_refresh_tokens
		SET is_revoked = TRUE,
		    revocation_reason = 'rotated',
		    revoked_at = NOW(),
		    last_used_at = NOW()
		WHERE id = $1 AND is_revoked = FALSE
	`
	tag, err := tx.Exec(ctx, updateQuery, oldTokenID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrSessionRevoked
	}

	// 2. Insert new token in the same transaction
	insertQuery := `
		INSERT INTO user_refresh_tokens (
			id, user_id, family_id, token_hash, parent_token_hash,
			is_revoked, expires_at, user_agent, ip_address, created_at, last_used_at,
			auth_session_id_hash
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	if newToken.ID == uuid.Nil {
		newToken.ID = uuid.New()
	}
	now := time.Now()
	if newToken.CreatedAt.IsZero() {
		newToken.CreatedAt = now
	}
	if newToken.LastUsedAt.IsZero() {
		newToken.LastUsedAt = now
	}

	_, err = tx.Exec(ctx, insertQuery,
		newToken.ID,
		newToken.UserID,
		newToken.FamilyID,
		newToken.TokenHash,
		newToken.ParentTokenHash,
		newToken.IsRevoked,
		newToken.ExpiresAt,
		newToken.UserAgent,
		newToken.IPAddress,
		newToken.CreatedAt,
		newToken.LastUsedAt,
		newToken.AuthSessionIDHash,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// ReplaceActiveSession commits the account-wide last-login-wins transition.
// Credential rows are prepared before this transaction; a failed replacement
// leaves the old authority row and its credentials unchanged.
func (r *SessionRepo) ReplaceActiveSession(ctx context.Context, userID int, sessionIDHash string, expiresAt time.Time, refreshToken *models.UserRefreshToken, keepAdminSessionID *int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var lockedUserID int
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&lockedUserID); err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO user_auth_sessions (user_id, session_id_hash, generation, created_at, expires_at, updated_at)
		VALUES ($1, $2, 1, NOW(), $3, NOW())
		ON CONFLICT (user_id) DO UPDATE
		SET session_id_hash = EXCLUDED.session_id_hash,
		    generation = user_auth_sessions.generation + 1,
		    created_at = NOW(), expires_at = EXCLUDED.expires_at, updated_at = NOW()
	`, userID, sessionIDHash, expiresAt)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `UPDATE user_refresh_tokens SET is_revoked = TRUE, revocation_reason = 'session_replaced', revoked_at = NOW() WHERE user_id = $1 AND is_revoked = FALSE`, userID)
	if err != nil {
		return err
	}
	if refreshToken != nil {
		if refreshToken.ID == uuid.Nil {
			refreshToken.ID = uuid.New()
		}
		now := time.Now()
		if refreshToken.CreatedAt.IsZero() {
			refreshToken.CreatedAt = now
		}
		if refreshToken.LastUsedAt.IsZero() {
			refreshToken.LastUsedAt = now
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO user_refresh_tokens (
				id, user_id, family_id, token_hash, parent_token_hash, is_revoked,
				expires_at, user_agent, ip_address, created_at, last_used_at, auth_session_id_hash
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		`, refreshToken.ID, refreshToken.UserID, refreshToken.FamilyID, refreshToken.TokenHash,
			refreshToken.ParentTokenHash, refreshToken.IsRevoked, refreshToken.ExpiresAt,
			refreshToken.UserAgent, refreshToken.IPAddress, refreshToken.CreatedAt,
			refreshToken.LastUsedAt, refreshToken.AuthSessionIDHash)
	}
	if err != nil {
		return err
	}
	if keepAdminSessionID == nil {
		_, err = tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at = NOW(), revocation_reason = 'session_replaced' WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	} else {
		_, err = tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at = NOW(), revocation_reason = 'session_replaced' WHERE user_id = $1 AND revoked_at IS NULL AND id <> $2`, userID, *keepAdminSessionID)
	}
	if err != nil {
		return err
	}
	if keepAdminSessionID != nil {
		if _, err = tx.Exec(ctx, `UPDATE admin_sessions SET auth_session_id_hash = $1 WHERE id = $2 AND user_id = $3 AND revoked_at IS NULL`, sessionIDHash, *keepAdminSessionID, userID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ValidateActiveSession rejects missing, expired, replaced, or unknown sessions.
func (r *SessionRepo) ValidateActiveSession(ctx context.Context, userID int, sessionIDHash string) error {
	var valid bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM user_auth_sessions s
			JOIN users u ON u.id = s.user_id
			WHERE s.user_id = $1 AND s.session_id_hash = $2
			  AND s.expires_at > NOW() AND u.is_active = TRUE
		)
	`, userID, sessionIDHash).Scan(&valid)
	if err != nil {
		return err
	}
	if !valid {
		return ErrSessionRevoked
	}
	return nil
}

// UpdatePasswordAndRevokeAll atomically changes a password and removes the
// account's active session authority and all regular/admin credentials.
func (r *SessionRepo) UpdatePasswordAndRevokeAll(ctx context.Context, userID int, passwordHash, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var lockedUserID int
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&lockedUserID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2`, passwordHash, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_auth_sessions WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE user_refresh_tokens SET is_revoked = TRUE, revocation_reason = $1, revoked_at = NOW() WHERE user_id = $2 AND is_revoked = FALSE`, reason, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at = NOW(), revocation_reason = $1 WHERE user_id = $2 AND revoked_at IS NULL`, reason, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RevokeFamily invalidates all refresh tokens belonging to a compromised lineage
func (r *SessionRepo) RevokeFamily(ctx context.Context, familyID uuid.UUID, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var userID int
	var sessionIDHash string
	if err := tx.QueryRow(ctx, `SELECT user_id, COALESCE(auth_session_id_hash, '') FROM user_refresh_tokens WHERE family_id = $1 ORDER BY created_at DESC LIMIT 1`, familyID).Scan(&userID, &sessionIDHash); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	var lockedUserID int
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&lockedUserID); err != nil {
		return err
	}
	if sessionIDHash != "" {
		var currentHash string
		err := tx.QueryRow(ctx, `SELECT session_id_hash FROM user_auth_sessions WHERE user_id = $1 FOR UPDATE`, userID).Scan(&currentHash)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil && currentHash == sessionIDHash {
			if _, err := tx.Exec(ctx, `DELETE FROM user_auth_sessions WHERE user_id = $1 AND session_id_hash = $2`, userID, sessionIDHash); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE user_refresh_tokens SET is_revoked = TRUE, revocation_reason = $1, revoked_at = NOW() WHERE family_id = $2 AND is_revoked = FALSE`, reason, familyID); err != nil {
		return err
	}
	if sessionIDHash != "" {
		if _, err := tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at = NOW(), revocation_reason = $1 WHERE user_id = $2 AND auth_session_id_hash = $3 AND revoked_at IS NULL`, reason, userID, sessionIDHash); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// RevokeByUserID invalidates all active sessions for a user (e.g. on logout-all, password change, account suspension)
func (r *SessionRepo) RevokeByUserID(ctx context.Context, userID int, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var lockedUserID int
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&lockedUserID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM user_auth_sessions WHERE user_id = $1`, userID); err != nil {
		return err
	}
	query := `
		UPDATE user_refresh_tokens
		SET is_revoked = TRUE,
		    revocation_reason = $1,
		    revoked_at = NOW()
		WHERE user_id = $2 AND is_revoked = FALSE
	`
	if _, err = tx.Exec(ctx, query, reason, userID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at = NOW(), revocation_reason = $1 WHERE user_id = $2 AND revoked_at IS NULL`, reason, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RevokeByTokenHash invalidates a specific refresh token (e.g. single session logout)
func (r *SessionRepo) RevokeByTokenHash(ctx context.Context, tokenHash string, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var userID int
	var sessionIDHash string
	if err := tx.QueryRow(ctx, `SELECT user_id, COALESCE(auth_session_id_hash, '') FROM user_refresh_tokens WHERE token_hash = $1`, tokenHash).Scan(&userID, &sessionIDHash); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	var lockedUserID int
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&lockedUserID); err != nil {
		return err
	}
	if sessionIDHash != "" {
		var currentHash string
		err := tx.QueryRow(ctx, `SELECT session_id_hash FROM user_auth_sessions WHERE user_id = $1 FOR UPDATE`, userID).Scan(&currentHash)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil && currentHash == sessionIDHash {
			if _, err := tx.Exec(ctx, `DELETE FROM user_auth_sessions WHERE user_id = $1 AND session_id_hash = $2`, userID, sessionIDHash); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE user_refresh_tokens SET is_revoked = TRUE, revocation_reason = $1, revoked_at = NOW() WHERE token_hash = $2 AND is_revoked = FALSE`, reason, tokenHash); err != nil {
		return err
	}
	if sessionIDHash != "" {
		if _, err := tx.Exec(ctx, `UPDATE user_refresh_tokens SET is_revoked = TRUE, revocation_reason = $1, revoked_at = NOW() WHERE user_id = $2 AND auth_session_id_hash = $3 AND is_revoked = FALSE`, reason, userID, sessionIDHash); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at = NOW(), revocation_reason = $1 WHERE user_id = $2 AND auth_session_id_hash = $3 AND revoked_at IS NULL`, reason, userID, sessionIDHash); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
