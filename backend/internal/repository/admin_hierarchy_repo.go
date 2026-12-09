package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

type AdminHierarchyRepository struct {
	db *pgxpool.Pool
}

func NewAdminHierarchyRepo(db *pgxpool.Pool) *AdminHierarchyRepository {
	return &AdminHierarchyRepository{db: db}
}

// Create creates a new admin hierarchy entry
func (r *AdminHierarchyRepository) Create(ctx context.Context, h *models.AdminHierarchy) error {
	query := `
		INSERT INTO admin_hierarchy 
		(admin_id, level, parent_id, created_by, is_active, can_create, can_suspend, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Exec(ctx, query,
		h.AdminID, h.Level, h.ParentID, h.CreatedBy, h.IsActive,
		h.CanCreate, h.CanSuspend, h.CreatedAt, h.UpdatedAt,
	)
	return err
}

// GetByAdminID retrieves admin hierarchy by admin ID
func (r *AdminHierarchyRepository) GetByAdminID(ctx context.Context, adminID uuid.UUID) (*models.AdminHierarchy, error) {
	query := `
		SELECT admin_id, level, parent_id, created_by, is_active, can_create, can_suspend, 
		       suspended_at, suspended_by, suspension_reason, created_at, updated_at
		FROM admin_hierarchy
		WHERE admin_id = $1
	`
	h := &models.AdminHierarchy{}
	err := r.db.QueryRow(ctx, query, adminID).Scan(
		&h.AdminID, &h.Level, &h.ParentID, &h.CreatedBy, &h.IsActive,
		&h.CanCreate, &h.CanSuspend, &h.SuspendedAt, &h.SuspendedBy,
		&h.SuspensionReason, &h.CreatedAt, &h.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return h, nil
}

// GetSubordinates returns direct subordinates of an admin
func (r *AdminHierarchyRepository) GetSubordinates(ctx context.Context, adminID uuid.UUID) ([]*models.AdminHierarchy, error) {
	query := `
		SELECT admin_id, level, parent_id, created_by, is_active, can_create, can_suspend,
		       suspended_at, suspended_by, suspension_reason, created_at, updated_at
		FROM admin_hierarchy
		WHERE parent_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.db.Query(ctx, query, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subordinates []*models.AdminHierarchy
	for rows.Next() {
		h := &models.AdminHierarchy{}
		err := rows.Scan(
			&h.AdminID, &h.Level, &h.ParentID, &h.CreatedBy, &h.IsActive,
			&h.CanCreate, &h.CanSuspend, &h.SuspendedAt, &h.SuspendedBy,
			&h.SuspensionReason, &h.CreatedAt, &h.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		subordinates = append(subordinates, h)
	}

	return subordinates, rows.Err()
}

// GetDescendants returns all descendants (recursive) of an admin
func (r *AdminHierarchyRepository) GetDescendants(ctx context.Context, adminID uuid.UUID) ([]*models.AdminHierarchy, error) {
	query := `
		WITH RECURSIVE descendants AS (
			SELECT admin_id, level, parent_id, created_by, is_active, can_create, can_suspend,
			       suspended_at, suspended_by, suspension_reason, created_at, updated_at
			FROM admin_hierarchy
			WHERE parent_id = $1
			
			UNION ALL
			
			SELECT ah.admin_id, ah.level, ah.parent_id, ah.created_by, ah.is_active, ah.can_create, ah.can_suspend,
			       ah.suspended_at, ah.suspended_by, ah.suspension_reason, ah.created_at, ah.updated_at
			FROM admin_hierarchy ah
			INNER JOIN descendants d ON ah.parent_id = d.admin_id
		)
		SELECT * FROM descendants
	`
	rows, err := r.db.Query(ctx, query, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var descendants []*models.AdminHierarchy
	for rows.Next() {
		h := &models.AdminHierarchy{}
		err := rows.Scan(
			&h.AdminID, &h.Level, &h.ParentID, &h.CreatedBy, &h.IsActive,
			&h.CanCreate, &h.CanSuspend, &h.SuspendedAt, &h.SuspendedBy,
			&h.SuspensionReason, &h.CreatedAt, &h.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		descendants = append(descendants, h)
	}

	return descendants, rows.Err()
}

// GetHierarchyDepth returns the depth of hierarchy for an admin
func (r *AdminHierarchyRepository) GetHierarchyDepth(ctx context.Context, adminID uuid.UUID) (int, error) {
	query := `
		WITH RECURSIVE ancestors AS (
			SELECT admin_id, parent_id, 0 as depth
			FROM admin_hierarchy
			WHERE admin_id = $1
			
			UNION ALL
			
			SELECT ah.admin_id, ah.parent_id, a.depth + 1
			FROM admin_hierarchy ah
			INNER JOIN ancestors a ON ah.admin_id = a.parent_id
		)
		SELECT COALESCE(MAX(depth), 0) FROM ancestors
	`
	var depth int
	err := r.db.QueryRow(ctx, query, adminID).Scan(&depth)
	return depth, err
}

// SuspendAdmin suspends an admin
func (r *AdminHierarchyRepository) SuspendAdmin(ctx context.Context, adminID, suspendedBy uuid.UUID, reason string) error {
	query := `
		UPDATE admin_hierarchy
		SET is_active = false,
		    suspended_at = $2,
		    suspended_by = $3,
		    suspension_reason = $4,
		    updated_at = $2
		WHERE admin_id = $1
	`
	_, err := r.db.Exec(ctx, query, adminID, time.Now(), suspendedBy, reason)
	return err
}

// ReactivateAdmin reactivates a suspended admin
func (r *AdminHierarchyRepository) ReactivateAdmin(ctx context.Context, adminID uuid.UUID) error {
	query := `
		UPDATE admin_hierarchy
		SET is_active = true,
		    suspended_at = NULL,
		    suspended_by = NULL,
		    suspension_reason = NULL,
		    updated_at = $2
		WHERE admin_id = $1
	`
	_, err := r.db.Exec(ctx, query, adminID, time.Now())
	return err
}

// AssignRegion assigns a region to an admin inside admin_hierarchy.regions
func (r *AdminHierarchyRepository) AssignRegion(ctx context.Context, ar *models.AdminRegion) error {
	query := `
		UPDATE admin_hierarchy
		SET regions = CASE
			WHEN $2 = ANY(regions) THEN regions
			ELSE array_append(regions, $2)
		END,
		updated_at = $3
		WHERE admin_id = $1
	`
	_, err := r.db.Exec(ctx, query, ar.AdminID, ar.Region, ar.CreatedAt)
	return err
}

// GetAdminRegions returns all regions assigned to an admin
func (r *AdminHierarchyRepository) GetAdminRegions(ctx context.Context, adminID uuid.UUID) ([]*models.AdminRegion, error) {
	query := `
		SELECT admin_id, reg, created_at
		FROM admin_hierarchy, unnest(regions) AS reg
		WHERE admin_id = $1
		ORDER BY reg ASC
	`
	rows, err := r.db.Query(ctx, query, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var regions []*models.AdminRegion
	for rows.Next() {
		ar := &models.AdminRegion{}
		err := rows.Scan(&ar.AdminID, &ar.Region, &ar.CreatedAt)
		if err != nil {
			return nil, err
		}
		regions = append(regions, ar)
	}

	return regions, rows.Err()
}

// RemoveAdminRegions removes all regions for an admin
func (r *AdminHierarchyRepository) RemoveAdminRegions(ctx context.Context, adminID uuid.UUID) error {
	query := `UPDATE admin_hierarchy SET regions = '{}'::text[], updated_at = NOW() WHERE admin_id = $1`
	_, err := r.db.Exec(ctx, query, adminID)
	return err
}

// GetRegionAdmins returns all admins assigned to a specific region
func (r *AdminHierarchyRepository) GetRegionAdmins(ctx context.Context, region string) ([]*models.AdminHierarchy, error) {
	query := `
		SELECT admin_id, level, parent_id, created_by, is_active, can_create, can_suspend,
		       suspended_at, suspended_by, suspension_reason, created_at, updated_at
		FROM admin_hierarchy
		WHERE $1 = ANY(regions) AND is_active = true
		ORDER BY created_at ASC
	`
	rows, err := r.db.Query(ctx, query, region)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var admins []*models.AdminHierarchy
	for rows.Next() {
		h := &models.AdminHierarchy{}
		err := rows.Scan(
			&h.AdminID, &h.Level, &h.ParentID, &h.CreatedBy, &h.IsActive,
			&h.CanCreate, &h.CanSuspend, &h.SuspendedAt, &h.SuspendedBy,
			&h.SuspensionReason, &h.CreatedAt, &h.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		admins = append(admins, h)
	}

	return admins, rows.Err()
}

// LogCreation logs the creation of a sub-admin into polymorphic `audit_logs`
func (r *AdminHierarchyRepository) LogCreation(ctx context.Context, l *models.AdminCreationLog) error {
	return (BaseRepo{db: r.db}).WriteAudit(ctx, AuditEvent{
		Domain:     "admin_creation",
		Action:     "ADMIN_CREATED",
		EntityType: "admin_hierarchy",
		EntityUID:  l.NewAdminID.String(),
		Details: map[string]interface{}{
			"creator_id":   l.CreatorID.String(),
			"new_admin_id": l.NewAdminID.String(),
			"level":        l.Level,
			"regions":      l.Regions,
		},
	})
}

// GetCreationHistory returns creation history for an admin from `audit_logs`
func (r *AdminHierarchyRepository) GetCreationHistory(ctx context.Context, creatorID uuid.UUID) ([]*models.AdminCreationLog, error) {
	query := `
		SELECT details->>'creator_id', details->>'new_admin_id', COALESCE(details->>'level',''),
		       ARRAY(SELECT jsonb_array_elements_text(COALESCE(details->'regions','[]'::jsonb))), created_at
		FROM audit_logs
		WHERE domain = 'admin_creation' AND details->>'creator_id' = $1
		ORDER BY created_at DESC
		LIMIT 100
	`
	rows, err := r.db.Query(ctx, query, creatorID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*models.AdminCreationLog
	for rows.Next() {
		l := &models.AdminCreationLog{}
		var cStr, nStr string
		err := rows.Scan(&cStr, &nStr, &l.Level, &l.Regions, &l.CreatedAt)
		if err != nil {
			return nil, err
		}
		l.CreatorID, _ = uuid.Parse(cStr)
		l.NewAdminID, _ = uuid.Parse(nStr)
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

// CountActiveSubordinates counts active subordinates of an admin
func (r *AdminHierarchyRepository) CountActiveSubordinates(ctx context.Context, adminID uuid.UUID) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM admin_hierarchy
		WHERE parent_id = $1 AND is_active = true
	`
	var count int
	err := r.db.QueryRow(ctx, query, adminID).Scan(&count)
	return count, err
}

// UpdateAdminLevel updates the level of an admin
func (r *AdminHierarchyRepository) UpdateAdminLevel(ctx context.Context, adminID uuid.UUID, newLevel string) error {
	query := `
		UPDATE admin_hierarchy
		SET level = $2, updated_at = $3
		WHERE admin_id = $1
	`
	_, err := r.db.Exec(ctx, query, adminID, newLevel, time.Now())
	return err
}

// GetAdminChain returns the full chain of admins from the given admin to the root
func (r *AdminHierarchyRepository) GetAdminChain(ctx context.Context, adminID uuid.UUID) ([]*models.AdminHierarchy, error) {
	query := `
		WITH RECURSIVE chain AS (
			SELECT admin_id, level, parent_id, created_by, is_active, can_create, can_suspend,
			       suspended_at, suspended_by, suspension_reason, created_at, updated_at
			FROM admin_hierarchy
			WHERE admin_id = $1
			
			UNION ALL
			
			SELECT ah.admin_id, ah.level, ah.parent_id, ah.created_by, ah.is_active, ah.can_create, ah.can_suspend,
			       ah.suspended_at, ah.suspended_by, ah.suspension_reason, ah.created_at, ah.updated_at
			FROM admin_hierarchy ah
			INNER JOIN chain c ON ah.admin_id = c.parent_id
		)
		SELECT * FROM chain ORDER BY created_at ASC
	`
	rows, err := r.db.Query(ctx, query, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chain []*models.AdminHierarchy
	for rows.Next() {
		h := &models.AdminHierarchy{}
		err := rows.Scan(
			&h.AdminID, &h.Level, &h.ParentID, &h.CreatedBy, &h.IsActive,
			&h.CanCreate, &h.CanSuspend, &h.SuspendedAt, &h.SuspendedBy,
			&h.SuspensionReason, &h.CreatedAt, &h.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		chain = append(chain, h)
	}

	return chain, rows.Err()
}

// DeleteHierarchy removes an admin from the hierarchy
func (r *AdminHierarchyRepository) DeleteHierarchy(ctx context.Context, adminID uuid.UUID) error {
	// Remove regions first
	if err := r.RemoveAdminRegions(ctx, adminID); err != nil {
		return fmt.Errorf("failed to remove regions: %w", err)
	}

	// Remove hierarchy entry
	query := `DELETE FROM admin_hierarchy WHERE admin_id = $1`
	_, err := r.db.Exec(ctx, query, adminID)
	return err
}
