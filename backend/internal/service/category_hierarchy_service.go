package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
)

type CategoryHierarchyService struct {
	repo *repository.CategoryHierarchyRepo
}

func NewCategoryHierarchyService(repo *repository.CategoryHierarchyRepo) *CategoryHierarchyService {
	return &CategoryHierarchyService{repo: repo}
}

// GetByID retrieves a category with breadcrumbs
func (s *CategoryHierarchyService) GetByID(ctx context.Context, id int, lang string) (*models.CategoryHierarchy, error) {
	if lang == "" {
		lang = "en"
	}
	return s.repo.GetByID(ctx, id, lang)
}

// GetBySlug retrieves a category by slug
func (s *CategoryHierarchyService) GetBySlug(ctx context.Context, slug string, lang string) (*models.CategoryHierarchy, error) {
	if lang == "" {
		lang = "en"
	}
	return s.repo.GetBySlug(ctx, slug, lang)
}

// GetRoots returns all active root categories
func (s *CategoryHierarchyService) GetRoots(ctx context.Context, lang string, systemCodes ...string) ([]models.CategoryHierarchy, error) {
	if lang == "" {
		lang = "en"
	}
	return s.repo.GetRoots(ctx, lang, systemCodes...)
}

// ListCategories retrieves categories with filtering
func (s *CategoryHierarchyService) ListCategories(ctx context.Context, f models.CategoryFilter) ([]models.CategoryHierarchy, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 || f.Limit > 500 {
		f.Limit = 100
	}
	return s.repo.ListCategories(ctx, f)
}

// GetCategoryTree builds the hierarchical tree
func (s *CategoryHierarchyService) GetCategoryTree(ctx context.Context, lang string, systemCodes ...string) ([]models.CategoryTree, error) {
	if lang == "" {
		lang = "en"
	}
	return s.repo.GetCategoryTree(ctx, lang, systemCodes...)
}

// GetCategoryTreeWithDepth builds the hierarchical tree up to a specified depth
func (s *CategoryHierarchyService) GetCategoryTreeWithDepth(ctx context.Context, lang string, depth int, systemCodes ...string) ([]models.CategoryTree, error) {
	if lang == "" {
		lang = "en"
	}
	return s.repo.GetCategoryTreeWithDepth(ctx, lang, depth, systemCodes...)
}

// SearchCategories performs an ultra-fast hierarchical search returning full breadcrumbs
func (s *CategoryHierarchyService) SearchCategories(ctx context.Context, term string, lang string, limit int, systemCodes ...string) ([]models.CategorySearchResult, error) {
	if lang == "" {
		lang = "en"
	}
	return s.repo.SearchCategories(ctx, term, lang, limit, systemCodes...)
}

// GetBreadcrumbs returns the category path
func (s *CategoryHierarchyService) GetBreadcrumbs(ctx context.Context, categoryID int, lang string) ([]models.CategoryBreadcrumb, error) {
	if lang == "" {
		lang = "en"
	}
	return s.repo.GetBreadcrumbs(ctx, categoryID, lang)
}

// GetDescendants returns all child category IDs
func (s *CategoryHierarchyService) GetDescendants(ctx context.Context, categoryID int) ([]int, error) {
	return s.repo.GetDescendants(ctx, categoryID)
}

// CheckSlugAvailability checks whether a slug can be used
func (s *CategoryHierarchyService) CheckSlugAvailability(ctx context.Context, slug string, excludeID int) (bool, error) {
	norm := generateSlug(slug)
	if !isValidSlug(norm) {
		return false, fmt.Errorf("invalid slug format: must be lowercase alphanumeric with hyphens")
	}
	exists, err := s.repo.CheckSlugExists(ctx, norm, excludeID)
	if err != nil {
		return false, err
	}
	return !exists, nil
}

// ReorderCategory updates category sort display order
func (s *CategoryHierarchyService) ReorderCategory(ctx context.Context, id int, displayOrder int) error {
	if id <= 0 {
		return fmt.Errorf("valid category ID is required")
	}
	return s.repo.ReorderCategory(ctx, id, displayOrder)
}

// SetCategoryStatus toggles active state of a category
func (s *CategoryHierarchyService) SetCategoryStatus(ctx context.Context, id int, isActive bool) error {
	if id <= 0 {
		return fmt.Errorf("valid category ID is required")
	}
	return s.repo.SetCategoryStatus(ctx, id, isActive)
}

// ValidateCategoryForListing verifies that a listing's category selection is valid and active
func (s *CategoryHierarchyService) ValidateCategoryForListing(ctx context.Context, categoryID *int, categoryHierarchyID *int) error {
	if categoryID == nil && categoryHierarchyID == nil {
		return fmt.Errorf("category is required")
	}

	targetID := 0
	if categoryHierarchyID != nil && *categoryHierarchyID > 0 {
		targetID = *categoryHierarchyID
	} else if categoryID != nil && *categoryID > 0 {
		targetID = *categoryID
	}
	if targetID <= 0 {
		return fmt.Errorf("a valid marketplace category is required")
	}

	if s.repo == nil {
		return nil
	}
	exists, isActive, err := s.repo.ValidateCategory(ctx, targetID)
	if err != nil {
		return fmt.Errorf("failed to validate category: %w", err)
	}
	if !exists {
		return fmt.Errorf("category ID %d does not exist", targetID)
	}
	if !isActive {
		return fmt.Errorf("category ID %d is inactive and cannot accept listings", targetID)
	}

	// If both root and subcategory IDs are supplied, verify hierarchy
	if categoryID != nil && categoryHierarchyID != nil && *categoryID > 0 && *categoryHierarchyID > 0 && *categoryID != *categoryHierarchyID {
		isDesc, err := s.repo.IsDescendantOf(ctx, *categoryHierarchyID, *categoryID)
		if err != nil {
			return fmt.Errorf("failed to verify category hierarchy: %w", err)
		}
		if !isDesc {
			return fmt.Errorf("category hierarchy mismatch: category %d is not a descendant of parent category %d", *categoryHierarchyID, *categoryID)
		}
	}

	return nil
}

// CreateCategory validates and creates a new category
func (s *CategoryHierarchyService) CreateCategory(ctx context.Context, cat *models.CategoryHierarchy) (int, error) {
	if cat.NameEn == "" {
		return 0, fmt.Errorf("name_en is required")
	}
	cat.ClassificationSystemCode = strings.ToUpper(strings.TrimSpace(cat.ClassificationSystemCode))
	if !isSupportedCategorySystem(cat.ClassificationSystemCode) {
		return 0, fmt.Errorf("a supported classification_system_code is required")
	}
	if len(cat.ReviewReasons) > 0 {
		cat.NeedsReview = true
	} else if !cat.NeedsReview {
		cat.ReviewReasons = []string{}
	}
	if cat.Slug == "" {
		cat.Slug = generateSlug(cat.NameEn)
	} else {
		cat.Slug = generateSlug(cat.Slug)
	}

	if !isValidSlug(cat.Slug) {
		return 0, fmt.Errorf("invalid slug format: must be lowercase alphanumeric with hyphens")
	}

	// Check slug uniqueness
	exists, err := s.repo.CheckSlugExists(ctx, cat.Slug, 0)
	if err != nil {
		return 0, fmt.Errorf("slug check failed: %w", err)
	}
	if exists {
		return 0, fmt.Errorf("slug '%s' is already in use by another category", cat.Slug)
	}

	// Prevent circular references
	if cat.ParentID != nil {
		if *cat.ParentID == cat.ID {
			return 0, fmt.Errorf("category cannot be its own parent")
		}

		parent, err := s.repo.GetByID(ctx, *cat.ParentID, "en")
		if err != nil {
			return 0, fmt.Errorf("parent category not found")
		}

		if parent.IsLeaf {
			return 0, fmt.Errorf("cannot add child to leaf category")
		}
		if parent.NeedsReview {
			return 0, fmt.Errorf("cannot add a child under a category pending editorial review")
		}
		if parent.ClassificationSystemCode != cat.ClassificationSystemCode {
			return 0, fmt.Errorf("parent and child must belong to the same classification system")
		}
	}

	return s.repo.CreateCategory(ctx, cat)
}

// UpdateCategory validates and updates a category
func (s *CategoryHierarchyService) UpdateCategory(ctx context.Context, cat *models.CategoryHierarchy) error {
	if cat.ID == 0 {
		return fmt.Errorf("category ID is required")
	}
	if cat.NameEn == "" {
		return fmt.Errorf("name_en is required")
	}
	existing, err := s.repo.GetByID(ctx, cat.ID, "en")
	if err != nil || existing == nil {
		return fmt.Errorf("category not found")
	}
	cat.ClassificationSystemCode = strings.ToUpper(strings.TrimSpace(cat.ClassificationSystemCode))
	if cat.ClassificationSystemCode == "" {
		cat.ClassificationSystemCode = existing.ClassificationSystemCode
	}
	if !isSupportedCategorySystem(cat.ClassificationSystemCode) {
		return fmt.Errorf("a supported classification_system_code is required")
	}
	if cat.ClassificationSystemCode != existing.ClassificationSystemCode {
		return fmt.Errorf("classification system changes require a versioned taxonomy migration")
	}
	if len(cat.ReviewReasons) > 0 {
		cat.NeedsReview = true
	} else if !cat.NeedsReview {
		cat.ReviewReasons = []string{}
	}
	if cat.Slug == "" {
		cat.Slug = generateSlug(cat.NameEn)
	} else {
		cat.Slug = generateSlug(cat.Slug)
	}
	if !isValidSlug(cat.Slug) {
		return fmt.Errorf("invalid slug format")
	}

	// Prevent self-parent reference immediately
	if cat.ParentID != nil && *cat.ParentID == cat.ID {
		return fmt.Errorf("category cannot be its own parent")
	}

	// Check slug uniqueness excluding self
	exists, err := s.repo.CheckSlugExists(ctx, cat.Slug, cat.ID)
	if err != nil {
		return fmt.Errorf("slug check failed: %w", err)
	}
	if exists {
		return fmt.Errorf("slug '%s' is already in use by another category", cat.Slug)
	}

	// Prevent circular references with descendants
	if cat.ParentID != nil {
		parent, parentErr := s.repo.GetByID(ctx, *cat.ParentID, "en")
		if parentErr != nil || parent == nil {
			return fmt.Errorf("parent category not found")
		}
		if parent.IsLeaf {
			return fmt.Errorf("cannot add a child to a leaf category")
		}
		if parent.NeedsReview {
			return fmt.Errorf("cannot move a category under a category pending editorial review")
		}
		if parent.ClassificationSystemCode != cat.ClassificationSystemCode {
			return fmt.Errorf("parent and child must belong to the same classification system")
		}
		descendants, err := s.repo.GetDescendants(ctx, cat.ID)
		if err == nil {
			for _, descID := range descendants {
				if descID == *cat.ParentID {
					return fmt.Errorf("circular reference: cannot move category under its own descendant")
				}
			}
		}
	}

	return s.repo.UpdateCategory(ctx, cat)
}

func isSupportedCategorySystem(code string) bool {
	switch code {
	case "SYS_PROD", "SYS_SRV", "SYS_PRM", "SYS_EMP", "SYS_GIG", "SYS_MED", "SYS_OPP":
		return true
	default:
		return false
	}
}

// DeleteCategory validates and deletes a category
func (s *CategoryHierarchyService) DeleteCategory(ctx context.Context, id int) error {
	if id == 0 {
		return fmt.Errorf("category ID is required")
	}
	return s.repo.DeleteCategory(ctx, id)
}

// GetCategoryStats retrieves category statistics
func (s *CategoryHierarchyService) GetCategoryStats(ctx context.Context, categoryID int) (*models.CategoryWithStats, error) {
	return s.repo.GetCategoryStats(ctx, categoryID)
}

// GetRelatedCategories retrieves related categories via classification relationships
func (s *CategoryHierarchyService) GetRelatedCategories(ctx context.Context, categoryID int, lang string) ([]models.CategoryHierarchy, error) {
	if lang == "" {
		lang = "en"
	}
	return s.repo.GetRelatedCategories(ctx, categoryID, lang)
}

// ResolveCategoryByAlias resolves any user search term or product title against PostgreSQL's resolve_category_by_alias stored procedure
func (s *CategoryHierarchyService) ResolveCategoryByAlias(ctx context.Context, term string) (*int, error) {
	if s.repo == nil {
		return nil, nil
	}
	return s.repo.ResolveCategoryByAlias(ctx, term)
}

// ResolveCategoryIntent analyzes any user query and returns complete hierarchical discovery data
func (s *CategoryHierarchyService) ResolveCategoryIntent(ctx context.Context, term string, lang string, systemCodes ...string) (*models.CategoryIntentResponse, error) {
	if s.repo == nil {
		return &models.CategoryIntentResponse{
			HasIntent: false,
			Query:     term,
		}, nil
	}
	return s.repo.ResolveCategoryIntent(ctx, term, lang, systemCodes...)
}

// ResolveLegacyCategoryID maps root category slug and ID to legacy category table ID dynamically from the database
func (s *CategoryHierarchyService) ResolveLegacyCategoryID(ctx context.Context, rootSlug string, rootID int) int {
	if s.repo == nil {
		return rootID
	}
	return s.repo.ResolveLegacyCategoryID(ctx, rootSlug, rootID)
}

func (s *CategoryHierarchyService) BrowseCatalog(ctx context.Context, f models.CatalogFilter) (*models.CatalogPageResponse, error) {
	return s.repo.BrowseCatalog(ctx, f)
}

func (s *CategoryHierarchyService) ListAliases(ctx context.Context, categoryID int) ([]repository.CategoryAliasRecord, error) {
	return s.repo.ListAliases(ctx, categoryID)
}

func (s *CategoryHierarchyService) AddAlias(ctx context.Context, categoryID int, alias, lang string) (*repository.CategoryAliasRecord, error) {
	return s.repo.AddAlias(ctx, categoryID, alias, lang)
}

func (s *CategoryHierarchyService) DeleteAlias(ctx context.Context, categoryID, aliasID int) error {
	return s.repo.DeleteAlias(ctx, categoryID, aliasID)
}

// Helper functions

func generateSlug(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	reg := regexp.MustCompile(`[^a-z0-9\s-]`)
	slug = reg.ReplaceAllString(slug, "")
	slug = strings.ReplaceAll(slug, " ", "-")
	reg = regexp.MustCompile(`-+`)
	slug = reg.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	return slug
}

func isValidSlug(slug string) bool {
	match, _ := regexp.MatchString(`^[a-z0-9]+(-[a-z0-9]+)*$`, slug)
	return match
}
