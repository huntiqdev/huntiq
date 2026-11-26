package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
)

var (
	ErrInsufficientPermissions = errors.New("insufficient permissions for this operation")
	ErrCannotCreateHigherLevel = errors.New("cannot create admin with equal or higher level")
	ErrInvalidRegionScope      = errors.New("invalid region scope for admin level")
	ErrCannotModifyOwnHierarchy = errors.New("cannot modify your own hierarchy")
	ErrRegionNotInScope        = errors.New("region not in your scope")
	ErrMaxDepthExceeded        = errors.New("maximum hierarchy depth exceeded")
)

type AdminHierarchyService struct {
	repo *repository.AdminHierarchyRepository
}

func NewAdminHierarchyService(repo *repository.AdminHierarchyRepository) *AdminHierarchyService {
	return &AdminHierarchyService{repo: repo}
}

// CreateSubAdmin creates a new sub-admin under the creator
func (s *AdminHierarchyService) CreateSubAdmin(ctx context.Context, creatorID, newAdminID uuid.UUID, level string, regions []string) error {
	// Get creator's hierarchy
	creatorHierarchy, err := s.repo.GetByAdminID(ctx, creatorID)
	if err != nil {
		return fmt.Errorf("failed to get creator hierarchy: %w", err)
	}

	// Validate creator can create this level
	if !s.canCreateLevel(creatorHierarchy.Level, level) {
		return ErrCannotCreateHigherLevel
	}

	// Validate regions are within creator's scope
	if !s.areRegionsInScope(creatorHierarchy, regions) {
		return ErrRegionNotInScope
	}

	// Validate region scope matches admin level
	if err := s.validateRegionScope(level, regions); err != nil {
		return err
	}

	// Get depth to check max depth
	depth, err := s.repo.GetHierarchyDepth(ctx, creatorID)
	if err != nil {
		return fmt.Errorf("failed to get hierarchy depth: %w", err)
	}

	if depth >= 5 {
		return ErrMaxDepthExceeded
	}

	// Create hierarchy entry
	hierarchy := &models.AdminHierarchy{
		AdminID:    newAdminID,
		Level:      level,
		ParentID:   &creatorID,
		CreatedBy:  creatorID,
		IsActive:   true,
		CanCreate:  s.getCanCreate(level),
		CanSuspend: s.getCanSuspend(level),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.repo.Create(ctx, hierarchy); err != nil {
		return fmt.Errorf("failed to create hierarchy: %w", err)
	}

	// Assign regions
	for _, region := range regions {
		adminRegion := &models.AdminRegion{
			AdminID:   newAdminID,
			Region:    region,
			CreatedAt: time.Now(),
		}
		if err := s.repo.AssignRegion(ctx, adminRegion); err != nil {
			return fmt.Errorf("failed to assign region %s: %w", region, err)
		}
	}

	// Log creation
	log := &models.AdminCreationLog{
		CreatorID:  creatorID,
		NewAdminID: newAdminID,
		Level:      level,
		Regions:    regions,
		CreatedAt:  time.Now(),
	}

	if err := s.repo.LogCreation(ctx, log); err != nil {
		return fmt.Errorf("failed to log creation: %w", err)
	}

	return nil
}

// canCreateLevel checks if creator level can create target level
func (s *AdminHierarchyService) canCreateLevel(creatorLevel, targetLevel string) bool {
	hierarchy := map[string]int{
		"owner":        5,
		"super_admin":  4,
		"head_admin":   3,
		"manager":      2,
		"staff":        1,
	}

	creatorRank := hierarchy[creatorLevel]
	targetRank := hierarchy[targetLevel]

	// Can only create admins of lower rank
	return creatorRank > targetRank
}

// areRegionsInScope checks if regions are within creator's scope
func (s *AdminHierarchyService) areRegionsInScope(creatorHierarchy *models.AdminHierarchy, regions []string) bool {
	// Owner and super_admin have all regions
	if creatorHierarchy.Level == "owner" || creatorHierarchy.Level == "super_admin" {
		return true
	}

	// Get creator's regions
	creatorRegions, err := s.repo.GetAdminRegions(context.Background(), creatorHierarchy.AdminID)
	if err != nil {
		return false
	}

	// Create map for quick lookup
	regionMap := make(map[string]bool)
	for _, cr := range creatorRegions {
		regionMap[cr.Region] = true
	}

	// Check all target regions are in creator's scope
	for _, region := range regions {
		if !regionMap[region] {
			return false
		}
	}

	return true
}

// validateRegionScope validates region scope matches admin level
func (s *AdminHierarchyService) validateRegionScope(level string, regions []string) error {
	switch level {
	case "owner", "super_admin":
		// Can have all regions or specific regions
		return nil
	case "head_admin":
		// Should have specific regions
		if len(regions) == 0 {
			return ErrInvalidRegionScope
		}
		return nil
	case "manager", "staff":
		// Must have specific regions
		if len(regions) == 0 {
			return ErrInvalidRegionScope
		}
		return nil
	default:
		return fmt.Errorf("invalid admin level: %s", level)
	}
}

// getCanCreate returns permission based on level
func (s *AdminHierarchyService) getCanCreate(level string) bool {
	switch level {
	case "owner", "super_admin", "head_admin":
		return true
	default:
		return false
	}
}

// getCanSuspend returns permission based on level
func (s *AdminHierarchyService) getCanSuspend(level string) bool {
	switch level {
	case "owner", "super_admin":
		return true
	default:
		return false
	}
}

// SuspendAdmin suspends an admin and all their descendants
func (s *AdminHierarchyService) SuspendAdmin(ctx context.Context, suspenderID, targetID uuid.UUID, reason string) error {
	// Cannot suspend yourself
	if suspenderID == targetID {
		return ErrCannotModifyOwnHierarchy
	}

	// Get suspender's hierarchy
	suspenderHierarchy, err := s.repo.GetByAdminID(ctx, suspenderID)
	if err != nil {
		return fmt.Errorf("failed to get suspender hierarchy: %w", err)
	}

	// Check permission
	if !suspenderHierarchy.CanSuspend {
		return ErrInsufficientPermissions
	}

	// Get target's hierarchy
	targetHierarchy, err := s.repo.GetByAdminID(ctx, targetID)
	if err != nil {
		return fmt.Errorf("failed to get target hierarchy: %w", err)
	}

	// Can only suspend lower level admins
	if !s.canCreateLevel(suspenderHierarchy.Level, targetHierarchy.Level) {
		return ErrInsufficientPermissions
	}

	// Suspend target
	if err := s.repo.SuspendAdmin(ctx, targetID, suspenderID, reason); err != nil {
		return fmt.Errorf("failed to suspend admin: %w", err)
	}

	// Get all descendants
	descendants, err := s.repo.GetDescendants(ctx, targetID)
	if err != nil {
		return fmt.Errorf("failed to get descendants: %w", err)
	}

	// Suspend all descendants
	for _, desc := range descendants {
		if err := s.repo.SuspendAdmin(ctx, desc.AdminID, suspenderID, fmt.Sprintf("Parent suspended: %s", reason)); err != nil {
			return fmt.Errorf("failed to suspend descendant %s: %w", desc.AdminID, err)
		}
	}

	return nil
}

// ReactivateAdmin reactivates a suspended admin
func (s *AdminHierarchyService) ReactivateAdmin(ctx context.Context, reactivatorID, targetID uuid.UUID) error {
	// Cannot reactivate yourself
	if reactivatorID == targetID {
		return ErrCannotModifyOwnHierarchy
	}

	// Get reactivator's hierarchy
	reactivatorHierarchy, err := s.repo.GetByAdminID(ctx, reactivatorID)
	if err != nil {
		return fmt.Errorf("failed to get reactivator hierarchy: %w", err)
	}

	// Check permission
	if !reactivatorHierarchy.CanSuspend {
		return ErrInsufficientPermissions
	}

	// Get target's hierarchy
	targetHierarchy, err := s.repo.GetByAdminID(ctx, targetID)
	if err != nil {
		return fmt.Errorf("failed to get target hierarchy: %w", err)
	}

	// Can only reactivate lower level admins
	if !s.canCreateLevel(reactivatorHierarchy.Level, targetHierarchy.Level) {
		return ErrInsufficientPermissions
	}

	// Reactivate target
	return s.repo.ReactivateAdmin(ctx, targetID)
}

// GetAdminSubordinates returns all direct subordinates
func (s *AdminHierarchyService) GetAdminSubordinates(ctx context.Context, adminID uuid.UUID) ([]*models.AdminHierarchy, error) {
	return s.repo.GetSubordinates(ctx, adminID)
}

// GetAdminTree returns the full hierarchy tree under an admin
func (s *AdminHierarchyService) GetAdminTree(ctx context.Context, adminID uuid.UUID) ([]*models.AdminHierarchy, error) {
	return s.repo.GetDescendants(ctx, adminID)
}

// GetAdminRegions returns regions assigned to an admin
func (s *AdminHierarchyService) GetAdminRegions(ctx context.Context, adminID uuid.UUID) ([]*models.AdminRegion, error) {
	return s.repo.GetAdminRegions(ctx, adminID)
}

// GetRegionAdmins returns all admins for a specific region
func (s *AdminHierarchyService) GetRegionAdmins(ctx context.Context, region string) ([]*models.AdminHierarchy, error) {
	return s.repo.GetRegionAdmins(ctx, region)
}

// HasPermissionInRegion checks if admin has permission in a region
func (s *AdminHierarchyService) HasPermissionInRegion(ctx context.Context, adminID uuid.UUID, region string) (bool, error) {
	hierarchy, err := s.repo.GetByAdminID(ctx, adminID)
	if err != nil {
		return false, err
	}

	// Owner and super_admin have all regions
	if hierarchy.Level == "owner" || hierarchy.Level == "super_admin" {
		return true, nil
	}

	// Check if region is assigned
	regions, err := s.repo.GetAdminRegions(ctx, adminID)
	if err != nil {
		return false, err
	}

	for _, r := range regions {
		if r.Region == region {
			return true, nil
		}
	}

	return false, nil
}

// GetCreationHistory returns creation history for an admin
func (s *AdminHierarchyService) GetCreationHistory(ctx context.Context, adminID uuid.UUID) ([]*models.AdminCreationLog, error) {
	return s.repo.GetCreationHistory(ctx, adminID)
}

// UpdateAdminRegions updates regions for an admin
func (s *AdminHierarchyService) UpdateAdminRegions(ctx context.Context, updaterID, targetID uuid.UUID, newRegions []string) error {
	// Cannot update yourself
	if updaterID == targetID {
		return ErrCannotModifyOwnHierarchy
	}

	// Get updater's hierarchy
	updaterHierarchy, err := s.repo.GetByAdminID(ctx, updaterID)
	if err != nil {
		return fmt.Errorf("failed to get updater hierarchy: %w", err)
	}

	// Get target's hierarchy
	targetHierarchy, err := s.repo.GetByAdminID(ctx, targetID)
	if err != nil {
		return fmt.Errorf("failed to get target hierarchy: %w", err)
	}

	// Can only update lower level admins
	if !s.canCreateLevel(updaterHierarchy.Level, targetHierarchy.Level) {
		return ErrInsufficientPermissions
	}

	// Validate regions are within updater's scope
	if !s.areRegionsInScope(updaterHierarchy, newRegions) {
		return ErrRegionNotInScope
	}

	// Remove old regions
	if err := s.repo.RemoveAdminRegions(ctx, targetID); err != nil {
		return fmt.Errorf("failed to remove old regions: %w", err)
	}

	// Assign new regions
	for _, region := range newRegions {
		adminRegion := &models.AdminRegion{
			AdminID:   targetID,
			Region:    region,
			CreatedAt: time.Now(),
		}
		if err := s.repo.AssignRegion(ctx, adminRegion); err != nil {
			return fmt.Errorf("failed to assign region %s: %w", region, err)
		}
	}

	return nil
}

// GetAdminLevel returns the level of an admin
func (s *AdminHierarchyService) GetAdminLevel(ctx context.Context, adminID uuid.UUID) (string, error) {
	hierarchy, err := s.repo.GetByAdminID(ctx, adminID)
	if err != nil {
		return "", err
	}
	return hierarchy.Level, nil
}

// IsAdminActive checks if admin is active
func (s *AdminHierarchyService) IsAdminActive(ctx context.Context, adminID uuid.UUID) (bool, error) {
	hierarchy, err := s.repo.GetByAdminID(ctx, adminID)
	if err != nil {
		return false, err
	}
	return hierarchy.IsActive, nil
}
