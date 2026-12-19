package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

type ContactPrivacyRepo struct{ db *pgxpool.Pool }

func NewContactPrivacyRepo(db *pgxpool.Pool) *ContactPrivacyRepo {
	return &ContactPrivacyRepo{db: db}
}

func (r *ContactPrivacyRepo) GetPreferences(ctx context.Context, userID int) (*models.ContactPreferences, error) {
	p := &models.ContactPreferences{PhoneVisibility: "private"}
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(p.phone_visibility, 'private'),
		       COALESCE(p.phone_request_requires_verified, FALSE),
		       COALESCE(p.updated_at, u.updated_at)
		FROM users u
		LEFT JOIN user_contact_preferences p ON p.user_id = u.id
		WHERE u.id = $1`, userID).Scan(&p.PhoneVisibility, &p.PhoneRequestRequiresVerified, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ContactPrivacyRepo) SetPreferences(ctx context.Context, userID int, next models.ContactPreferences, ip string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(9372, $1)`, userID); err != nil {
		return err
	}

	var oldVisibility string
	var oldVerifiedOnly bool
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(p.phone_visibility, 'private'),
		       COALESCE(p.phone_request_requires_verified, FALSE)
	FROM users u
	LEFT JOIN user_contact_preferences p ON p.user_id = u.id
	WHERE u.id = $1
	FOR UPDATE OF u`, userID).Scan(&oldVisibility, &oldVerifiedOnly)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO user_contact_preferences (user_id, phone_visibility, phone_request_requires_verified, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id) DO UPDATE SET
		    phone_visibility = EXCLUDED.phone_visibility,
		    phone_request_requires_verified = EXCLUDED.phone_request_requires_verified,
		    updated_at = NOW()`, userID, next.PhoneVisibility, next.PhoneRequestRequiresVerified)
	if err != nil {
		return err
	}

	if oldVisibility != next.PhoneVisibility || oldVerifiedOnly != next.PhoneRequestRequiresVerified {
		if _, err = tx.Exec(ctx, `
			UPDATE contact_requests
			SET status = 'revoked', updated_at = NOW()
			WHERE owner_id = $1 AND status IN ('pending', 'approved')`, userID); err != nil {
			return err
		}
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs (domain, action, actor_user_id, target_user_id, entity_type, entity_id, status, ip_address, details)
		VALUES ('contact', 'CONTACT_PREFERENCES_CHANGED', $1, $1, 'user_contact_preferences', $1, 'recorded', NULLIF($2, ''),
		        jsonb_build_object('old_phone_visibility', $3, 'new_phone_visibility', $4,
		                           'old_verified_only', $5, 'new_verified_only', $6))`,
		userID, ip, oldVisibility, next.PhoneVisibility, oldVerifiedOnly, next.PhoneRequestRequiresVerified)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *ContactPrivacyRepo) CreatePhoneRequest(ctx context.Context, ownerID, requesterID int, productID *int, ip string) (*models.ContactRequest, error) {
	if ownerID == requesterID {
		return nil, errors.New("cannot request access to your own phone number")
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Serialize this requester's rate-limit check so parallel requests cannot race past it.
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(9371, $1)`, requesterID); err != nil {
		return nil, err
	}

	var visibility string
	var verifiedOnly bool
	var ownerActive bool
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(p.phone_visibility, 'private'),
		       COALESCE(p.phone_request_requires_verified, FALSE),
		       COALESCE(u.is_active, FALSE)
		FROM users u
		LEFT JOIN user_contact_preferences p ON p.user_id = u.id
		WHERE u.id = $1
		FOR UPDATE OF u`, ownerID).Scan(&visibility, &verifiedOnly, &ownerActive)
	if err != nil {
		return nil, errors.New("contact owner not found")
	}
	if !ownerActive {
		return nil, errors.New("contact owner is unavailable")
	}
	if visibility != "approval" {
		return nil, errors.New("owner is not accepting phone access requests")
	}

	if productID != nil {
		var listingVisible bool
		err = tx.QueryRow(ctx, `
			SELECT EXISTS (
			    SELECT 1 FROM products p JOIN users u ON u.id = p.seller_id
			    WHERE p.id = $1 AND p.seller_id = $2 AND p.status = 'approved'
			      AND p.availability_status = 'available' AND u.is_active = TRUE
			      AND (p.expires_at IS NULL OR p.expires_at > NOW())
			)`, *productID, ownerID).Scan(&listingVisible)
		if err != nil {
			return nil, err
		}
		if !listingVisible {
			return nil, errors.New("listing is unavailable")
		}
	}

	var requesterVerified bool
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(phone_verified_at IS NOT NULL, FALSE)
		FROM users WHERE id = $1 AND is_active = TRUE`, requesterID).Scan(&requesterVerified)
	if err != nil {
		return nil, errors.New("requesting account is unavailable")
	}
	if verifiedOnly && !requesterVerified {
		return nil, errors.New("owner accepts requests from phone-verified accounts only")
	}

	// Return the existing pending request idempotently before counting new attempts.
	var existing models.ContactRequest
	var existingProductID *int
	err = tx.QueryRow(ctx, `
		SELECT id, owner_id, requester_id, product_id, status, created_at, expires_at
		FROM contact_requests
		WHERE owner_id = $1 AND requester_id = $2 AND product_id IS NOT DISTINCT FROM $3
		  AND status = 'pending' AND expires_at > NOW()
		LIMIT 1`, ownerID, requesterID, productID).Scan(
		&existing.ID, &existing.OwnerID, &existing.RequesterID, &existingProductID,
		&existing.Status, &existing.CreatedAt, &existing.ExpiresAt,
	)
	if err == nil {
		existing.ProductID = existingProductID
		return &existing, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE contact_requests SET status = 'expired', updated_at = NOW()
		WHERE owner_id = $1 AND requester_id = $2 AND product_id IS NOT DISTINCT FROM $3
		  AND status = 'pending' AND expires_at <= NOW()`, ownerID, requesterID, productID)
	if err != nil {
		return nil, err
	}
	var recentRequests int
	err = tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM contact_requests
		WHERE requester_id = $1 AND created_at > NOW() - INTERVAL '24 hours'`, requesterID).Scan(&recentRequests)
	if err != nil {
		return nil, err
	}
	if recentRequests >= 5 {
		return nil, errors.New("contact request rate limit reached")
	}

	var result models.ContactRequest
	err = tx.QueryRow(ctx, `
		INSERT INTO contact_requests (owner_id, requester_id, product_id)
		VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING
		RETURNING id, owner_id, requester_id, product_id, status, created_at, expires_at`,
		ownerID, requesterID, productID).Scan(
		&result.ID, &result.OwnerID, &result.RequesterID, &result.ProductID,
		&result.Status, &result.CreatedAt, &result.ExpiresAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		// A concurrent identical request won the partial unique index.
		err = tx.QueryRow(ctx, `
			SELECT id, owner_id, requester_id, product_id, status, created_at, expires_at
			FROM contact_requests
			WHERE owner_id = $1 AND requester_id = $2 AND product_id IS NOT DISTINCT FROM $3
			  AND status = 'pending' AND expires_at > NOW()
			LIMIT 1`, ownerID, requesterID, productID).Scan(
			&result.ID, &result.OwnerID, &result.RequesterID, &result.ProductID,
			&result.Status, &result.CreatedAt, &result.ExpiresAt,
		)
	}
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs (domain, action, actor_user_id, target_user_id, entity_type, entity_id, status, ip_address, details)
		VALUES ('contact', 'PHONE_ACCESS_REQUESTED', $1, $2, 'contact_request', $3, 'recorded', NULLIF($4, ''),
		        jsonb_build_object('product_id', $5))`, requesterID, ownerID, result.ID, ip, productID)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *ContactPrivacyRepo) ListIncoming(ctx context.Context, ownerID, limit int) ([]models.ContactRequest, error) {
	rows, err := r.db.Query(ctx, `
		SELECT cr.id, cr.owner_id, cr.requester_id,
		       COALESCE(NULLIF(u.display_name, ''), u.name, ''), cr.product_id,
		       COALESCE(p.title, ''),
		       CASE WHEN cr.status = 'pending' AND cr.expires_at <= NOW() THEN 'expired' ELSE cr.status END,
		       cr.created_at, cr.expires_at
		FROM contact_requests cr
		JOIN users u ON u.id = cr.requester_id
		LEFT JOIN products p ON p.id = cr.product_id
		WHERE cr.owner_id = $1 AND cr.status IN ('pending', 'approved', 'rejected', 'revoked', 'expired')
		ORDER BY cr.created_at DESC LIMIT $2`, ownerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.ContactRequest
	for rows.Next() {
		var item models.ContactRequest
		if err := rows.Scan(&item.ID, &item.OwnerID, &item.RequesterID, &item.RequesterDisplayName,
			&item.ProductID, &item.ProductTitle, &item.Status, &item.CreatedAt, &item.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *ContactPrivacyRepo) ListMine(ctx context.Context, requesterID, limit int) ([]models.ContactRequest, error) {
	rows, err := r.db.Query(ctx, `
		SELECT cr.id, cr.owner_id, cr.requester_id,
		       COALESCE(NULLIF(u.display_name, ''), u.name, ''), cr.product_id,
		       COALESCE(p.title, ''),
		       CASE WHEN cr.status = 'pending' AND cr.expires_at <= NOW() THEN 'expired' ELSE cr.status END,
		       cr.created_at, cr.expires_at
		FROM contact_requests cr
		JOIN users u ON u.id = cr.owner_id
		LEFT JOIN products p ON p.id = cr.product_id
		WHERE cr.requester_id = $1
		ORDER BY cr.created_at DESC LIMIT $2`, requesterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.ContactRequest
	for rows.Next() {
		var item models.ContactRequest
		if err := rows.Scan(&item.ID, &item.OwnerID, &item.RequesterID, &item.RequesterDisplayName,
			&item.ProductID, &item.ProductTitle, &item.Status, &item.CreatedAt, &item.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *ContactPrivacyRepo) ResolveRequest(ctx context.Context, ownerID int, requestID int64, decision, ip string) error {
	if decision != "approved" && decision != "rejected" {
		return errors.New("decision must be approved or rejected")
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var requesterID int
	err = tx.QueryRow(ctx, `
		UPDATE contact_requests
		SET status = $1, updated_at = NOW()
		WHERE id = $2 AND owner_id = $3 AND status = 'pending' AND expires_at > NOW()
		RETURNING requester_id`, decision, requestID, ownerID).Scan(&requesterID)
	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New("contact request not found, already resolved, or expired")
	}
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs (domain, action, actor_user_id, target_user_id, entity_type, entity_id, status, ip_address)
		VALUES ('contact', $1, $2, $3, 'contact_request', $4, 'recorded', NULLIF($5, ''))`,
		"PHONE_ACCESS_REQUEST_"+decision, ownerID, requesterID, requestID, ip)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *ContactPrivacyRepo) PhoneForRequest(ctx context.Context, requesterID int, requestID int64, ip string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var phone string
	var ownerID int
	err = tx.QueryRow(ctx, `
		SELECT u.phone, u.id
		FROM contact_requests cr
		JOIN users u ON u.id = cr.owner_id
		JOIN users requester ON requester.id = cr.requester_id
		LEFT JOIN user_contact_preferences cp ON cp.user_id = u.id
		WHERE cr.id = $1 AND cr.requester_id = $2 AND cr.expires_at > NOW()
		  AND u.is_active = TRUE
		  AND (COALESCE(cp.phone_visibility, 'private') = 'public'
		       OR (COALESCE(cp.phone_visibility, 'private') = 'approval' AND cr.status = 'approved'))
		  AND (COALESCE(cp.phone_visibility, 'private') <> 'approval'
		       OR NOT COALESCE(cp.phone_request_requires_verified, FALSE)
		       OR requester.phone_verified_at IS NOT NULL)
		  AND (COALESCE(cp.phone_visibility, 'private') <> 'approval' OR requester.is_active = TRUE)`,
		requestID, requesterID).Scan(&phone, &ownerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errors.New("phone access is not approved or is no longer available")
	}
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs (domain, action, actor_user_id, target_user_id, entity_type, entity_id, status, ip_address)
		VALUES ('contact', 'APPROVED_PHONE_ACCESSED', $1, $2, 'contact_request', $3, 'recorded', NULLIF($4, ''))`,
		requesterID, ownerID, requestID, ip)
	if err != nil {
		return "", fmt.Errorf("record phone access audit: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return "", err
	}
	return phone, nil
}
