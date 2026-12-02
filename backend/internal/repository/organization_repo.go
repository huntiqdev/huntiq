package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

type OrganizationRepo struct {
	db *pgxpool.Pool
}

func NewOrganizationRepo(db *pgxpool.Pool) *OrganizationRepo {
	return &OrganizationRepo{db: db}
}

// CreateOrganization creates a company or government entity and links the registering user as the owner.
func (r *OrganizationRepo) CreateOrganization(ctx context.Context, org *models.Organization, ownerUserID int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var existingOrgID int
	var existingStatus string
	err = tx.QueryRow(ctx, `
		SELECT o.id, o.verification_status
		FROM organization_members m
		JOIN organizations o ON o.id = m.organization_id
		WHERE m.user_id = $1 AND m.is_active = true
		LIMIT 1
	`, ownerUserID).Scan(&existingOrgID, &existingStatus)
	if err == nil {
		if existingStatus != models.OrgStatusRejected {
			return errors.New("you already belong to an active organization")
		}
		_, _ = tx.Exec(ctx, `UPDATE organization_members SET is_active = false WHERE user_id = $1 AND organization_id = $2`, ownerUserID, existingOrgID)
	}

	query := `
		INSERT INTO organizations (
			name, entity_type, registration_number, tin_number, official_address,
			official_email, official_phone, publishing_authority_evidence,
			verification_status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW()
		) RETURNING id, created_at, updated_at
	`
	err = tx.QueryRow(ctx, query,
		org.Name, org.EntityType, org.RegistrationNumber, org.TINNumber, org.OfficialAddress,
		org.OfficialEmail, org.OfficialPhone, org.PublishingAuthorityEvidence,
		models.OrgStatusSubmitted,
	).Scan(&org.ID, &org.CreatedAt, &org.UpdatedAt)
	if err != nil {
		return err
	}

	// Add user as organization owner
	_, err = tx.Exec(ctx, `
		INSERT INTO organization_members (organization_id, user_id, org_role, is_active, joined_at)
		VALUES ($1, $2, 'owner', true, NOW())
	`, org.ID, ownerUserID)
	if err != nil {
		return fmt.Errorf("failed to add owner membership: %w", err)
	}

	// Update user's entity type and organization reference
	_, err = tx.Exec(ctx, `
		UPDATE users
		SET organization_id = $1, account_entity_type = $2, business_name = $3, updated_at = NOW()
		WHERE id = $4
	`, org.ID, org.EntityType, org.Name, ownerUserID)
	if err != nil {
		return fmt.Errorf("failed to link user organization: %w", err)
	}

	return tx.Commit(ctx)
}

// GetOrganizationByID retrieves an organization by ID.
func (r *OrganizationRepo) GetOrganizationByID(ctx context.Context, id int) (*models.Organization, error) {
	var o models.Organization
	query := `
		SELECT id, name, entity_type, registration_number, tin_number, official_address,
		       official_email, official_phone, publishing_authority_evidence, verification_status,
		       reviewed_by, reviewed_at, review_notes, created_at, updated_at
		FROM organizations
		WHERE id = $1
	`
	err := r.db.QueryRow(ctx, query, id).Scan(
		&o.ID, &o.Name, &o.EntityType, &o.RegistrationNumber, &o.TINNumber, &o.OfficialAddress,
		&o.OfficialEmail, &o.OfficialPhone, &o.PublishingAuthorityEvidence, &o.VerificationStatus,
		&o.ReviewedBy, &o.ReviewedAt, &o.ReviewNotes, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// GetUserMembership returns the active organization membership for a user.
func (r *OrganizationRepo) GetUserMembership(ctx context.Context, userID int) (*models.Organization, *models.OrganizationMember, error) {
	var m models.OrganizationMember
	var o models.Organization

	query := `
		SELECT m.id, m.organization_id, m.user_id, m.org_role, m.is_active, m.joined_at,
		       o.id, o.name, o.entity_type, o.registration_number, o.tin_number, o.official_address,
		       o.official_email, o.official_phone, o.publishing_authority_evidence, o.verification_status,
		       o.reviewed_by, o.reviewed_at, o.review_notes, o.created_at, o.updated_at
		FROM organization_members m
		JOIN organizations o ON o.id = m.organization_id
		WHERE m.user_id = $1 AND m.is_active = true
		LIMIT 1
	`
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&m.ID, &m.OrganizationID, &m.UserID, &m.OrgRole, &m.IsActive, &m.JoinedAt,
		&o.ID, &o.Name, &o.EntityType, &o.RegistrationNumber, &o.TINNumber, &o.OfficialAddress,
		&o.OfficialEmail, &o.OfficialPhone, &o.PublishingAuthorityEvidence, &o.VerificationStatus,
		&o.ReviewedBy, &o.ReviewedAt, &o.ReviewNotes, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	return &o, &m, nil
}

// ReviewOrganization records an authorized approval or rejection of an organization.
func (r *OrganizationRepo) ReviewOrganization(ctx context.Context, orgID int, status string, reviewerID int, notes string) error {
	var isMember bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM organization_members WHERE organization_id=$1 AND user_id=$2)`, orgID, reviewerID).Scan(&isMember)
	if err == nil && isMember {
		return errors.New("maker-checker separation: administrator associated with this organization cannot review its verification status")
	}

	_, err = r.db.Exec(ctx, `
		UPDATE organizations
		SET verification_status = $1, reviewed_by = $2, review_notes = $3,
		    reviewed_at = NOW(), updated_at = NOW()
		WHERE id = $4
	`, status, reviewerID, notes, orgID)
	return err
}

// ListOrganizations returns paginated organizations with optional status and entity filtering.
func (r *OrganizationRepo) ListOrganizations(ctx context.Context, status, entityType string, limit, offset int) ([]models.Organization, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	whereClause := "WHERE 1=1"
	var args []interface{}
	idx := 1

	if status != "" {
		whereClause += fmt.Sprintf(" AND verification_status = $%d", idx)
		args = append(args, status)
		idx++
	}
	if entityType != "" {
		whereClause += fmt.Sprintf(" AND entity_type = $%d", idx)
		args = append(args, entityType)
		idx++
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM organizations %s", whereClause)
	var total int
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT id, name, entity_type, registration_number, tin_number, official_address,
		       official_email, official_phone, publishing_authority_evidence, verification_status,
		       reviewed_by, reviewed_at, review_notes, created_at, updated_at
		FROM organizations
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1)

	args = append(args, limit, offset)
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.Organization
	for rows.Next() {
		var o models.Organization
		if err := rows.Scan(
			&o.ID, &o.Name, &o.EntityType, &o.RegistrationNumber, &o.TINNumber, &o.OfficialAddress,
			&o.OfficialEmail, &o.OfficialPhone, &o.PublishingAuthorityEvidence, &o.VerificationStatus,
			&o.ReviewedBy, &o.ReviewedAt, &o.ReviewNotes, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, o)
	}

	return list, total, nil
}

// ListMembers returns all active and inactive staff members belonging to an organization.
func (r *OrganizationRepo) ListMembers(ctx context.Context, orgID int) ([]models.OrganizationMemberDetail, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id, m.organization_id, m.user_id, m.org_role, m.is_active, m.joined_at,
		       COALESCE(NULLIF(u.display_name, ''), u.name, ''),
		       COALESCE(u.phone, ''),
		       COALESCE(u.email, ''),
		       COALESCE(u.identity_verification_status, 'unverified')
		FROM organization_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.organization_id = $1
		ORDER BY CASE m.org_role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 WHEN 'publisher' THEN 2 WHEN 'finance' THEN 3 ELSE 4 END, m.joined_at ASC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.OrganizationMemberDetail
	for rows.Next() {
		var md models.OrganizationMemberDetail
		if err := rows.Scan(
			&md.ID, &md.OrganizationID, &md.UserID, &md.OrgRole, &md.IsActive, &md.JoinedAt,
			&md.DisplayName, &md.Phone, &md.Email, &md.IdentityVerificationStatus,
		); err != nil {
			return nil, err
		}
		members = append(members, md)
	}
	return members, rows.Err()
}

// AddMemberByIdentifier links an existing active non-admin master user to a verified organization.
func (r *OrganizationRepo) AddMemberByIdentifier(ctx context.Context, orgID, actorUserID int, identifier, orgRole string) (*models.OrganizationMemberDetail, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var actorRole, verStatus, entityType string
	err = tx.QueryRow(ctx, `
		SELECT m.org_role, o.verification_status, o.entity_type
		FROM organization_members m
		JOIN organizations o ON o.id = m.organization_id
		WHERE m.organization_id = $1 AND m.user_id = $2 AND m.is_active = true
	`, orgID, actorUserID).Scan(&actorRole, &verStatus, &entityType)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("you are not an active member of this organization")
		}
		return nil, err
	}
	if actorRole != models.OrgRoleOwner && actorRole != models.OrgRoleAdmin {
		return nil, errors.New("only organization owners or admins can add staff members")
	}
	if verStatus != models.OrgStatusVerified {
		return nil, errors.New("organization must be verified before adding multi-staff members")
	}

	var targetUserID int
	var targetActive bool
	var targetRole string
	pCanon, pLocal, pBare, raw, digits := calcPhoneVariants(identifier)
	err = tx.QueryRow(ctx, `
		SELECT id, is_active, role
		FROM users
		WHERE role != 'admin'
		  AND (LOWER(email) = LOWER($1) OR phone = $2 OR phone = $3 OR phone = $4 OR phone = $5 OR phone LIKE '%' || $6 || '%')
		ORDER BY created_at DESC
		LIMIT 1
	`, identifier, pCanon, pLocal, pBare, raw, digits).Scan(&targetUserID, &targetActive, &targetRole)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("no active HUNTIQ master account found for that phone or email")
		}
		return nil, err
	}
	if !targetActive {
		return nil, errors.New("target user account is inactive")
	}

	var otherOrg int
	if err := tx.QueryRow(ctx, `
		SELECT organization_id FROM organization_members
		WHERE user_id = $1 AND is_active = true AND organization_id != $2
		LIMIT 1
	`, targetUserID, orgID).Scan(&otherOrg); err == nil {
		return nil, errors.New("user is already an active member of another organization")
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO organization_members (organization_id, user_id, org_role, is_active, joined_at)
		VALUES ($1, $2, $3, true, NOW())
		ON CONFLICT (organization_id, user_id) DO UPDATE
		SET org_role = CASE WHEN organization_members.org_role = 'owner' THEN 'owner' ELSE EXCLUDED.org_role END,
		    is_active = true
	`, orgID, targetUserID, orgRole)
	if err != nil {
		return nil, fmt.Errorf("failed to add staff member: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE users SET organization_id = $1, account_entity_type = $2, updated_at = NOW()
		WHERE id = $3
	`, orgID, entityType, targetUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to link staff account to organization: %w", err)
	}

	var md models.OrganizationMemberDetail
	err = tx.QueryRow(ctx, `
		SELECT m.id, m.organization_id, m.user_id, m.org_role, m.is_active, m.joined_at,
		       COALESCE(NULLIF(u.display_name, ''), u.name, ''),
		       COALESCE(u.phone, ''),
		       COALESCE(u.email, ''),
		       COALESCE(u.identity_verification_status, 'unverified')
		FROM organization_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.organization_id = $1 AND m.user_id = $2
	`, orgID, targetUserID).Scan(
		&md.ID, &md.OrganizationID, &md.UserID, &md.OrgRole, &md.IsActive, &md.JoinedAt,
		&md.DisplayName, &md.Phone, &md.Email, &md.IdentityVerificationStatus,
	)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &md, nil
}

// UpdateMemberRole updates a staff member's permission role within the organization.
func (r *OrganizationRepo) UpdateMemberRole(ctx context.Context, orgID, actorUserID, targetUserID int, newRole string) error {
	var actorRole, targetRole string
	if err := r.db.QueryRow(ctx, `
		SELECT org_role FROM organization_members WHERE organization_id = $1 AND user_id = $2 AND is_active = true
	`, orgID, actorUserID).Scan(&actorRole); err != nil {
		return errors.New("you are not an active member of this organization")
	}
	if actorRole != models.OrgRoleOwner && actorRole != models.OrgRoleAdmin {
		return errors.New("only organization owners or admins can update staff roles")
	}
	if err := r.db.QueryRow(ctx, `
		SELECT org_role FROM organization_members WHERE organization_id = $1 AND user_id = $2 AND is_active = true
	`, orgID, targetUserID).Scan(&targetRole); err != nil {
		return errors.New("staff member not found in this organization")
	}
	if targetRole == models.OrgRoleOwner {
		return errors.New("cannot demote organization owner")
	}
	if targetRole == models.OrgRoleAdmin && actorRole != models.OrgRoleOwner {
		return errors.New("only the organization owner can change an admin role")
	}

	_, err := r.db.Exec(ctx, `
		UPDATE organization_members SET org_role = $1 WHERE organization_id = $2 AND user_id = $3 AND is_active = true
	`, newRole, orgID, targetUserID)
	return err
}

// RemoveMember deactivates a staff member from an organization (preventing sole-owner removal).
func (r *OrganizationRepo) RemoveMember(ctx context.Context, orgID, actorUserID, targetUserID int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var actorRole, targetRole string
	if err := tx.QueryRow(ctx, `
		SELECT org_role FROM organization_members WHERE organization_id = $1 AND user_id = $2 AND is_active = true
	`, orgID, actorUserID).Scan(&actorRole); err != nil {
		return errors.New("you are not an active member of this organization")
	}
	if actorUserID != targetUserID && actorRole != models.OrgRoleOwner && actorRole != models.OrgRoleAdmin {
		return errors.New("only organization owners or admins can remove staff members")
	}
	if err := tx.QueryRow(ctx, `
		SELECT org_role FROM organization_members WHERE organization_id = $1 AND user_id = $2 AND is_active = true
	`, orgID, targetUserID).Scan(&targetRole); err != nil {
		return errors.New("staff member not found")
	}
	if targetRole == models.OrgRoleOwner {
		var ownerCount int
		_ = tx.QueryRow(ctx, `SELECT COUNT(*) FROM organization_members WHERE organization_id = $1 AND org_role = 'owner' AND is_active = true`, orgID).Scan(&ownerCount)
		if ownerCount <= 1 {
			return errors.New("cannot remove the sole organization owner")
		}
	}
	if targetRole == models.OrgRoleAdmin && actorUserID != targetUserID && actorRole != models.OrgRoleOwner {
		return errors.New("only the organization owner can remove an organization admin")
	}

	_, _ = tx.Exec(ctx, `UPDATE organization_members SET is_active = false WHERE organization_id = $1 AND user_id = $2`, orgID, targetUserID)
	_, _ = tx.Exec(ctx, `UPDATE users SET organization_id = NULL, account_entity_type = 'INDIVIDUAL', updated_at = NOW() WHERE id = $1 AND organization_id = $2`, targetUserID, orgID)
	return tx.Commit(ctx)
}

