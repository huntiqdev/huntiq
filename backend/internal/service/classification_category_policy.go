package service

import (
	"context"
	"strings"

	"github.com/your-org/used-tools-marketplace/internal/repository"
)

// selectableListingCategory centralizes the server-side rule used by automatic
// classifiers: the category must be active, belong to the requested system, be
// a leaf, and have no unresolved review flag anywhere in its ancestor path.
func selectableListingCategory(ctx context.Context, repo *repository.CategoryHierarchyRepo, categoryID int, systemCode string) bool {
	if repo == nil || categoryID <= 0 {
		return false
	}
	eligibility, err := repo.ValidateListingCategory(ctx, categoryID)
	if err != nil || eligibility == nil || !eligibility.IsActive || eligibility.IsArchived ||
		!eligibility.IsLeaf || eligibility.NeedsReview {
		return false
	}
	return strings.TrimSpace(systemCode) == "" || strings.EqualFold(strings.TrimSpace(systemCode), eligibility.ClassificationSystemCode)
}
