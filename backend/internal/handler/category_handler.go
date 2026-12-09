package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/your-org/used-tools-marketplace/internal/cache"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/service"
)

type CategoryHandler struct {
	svc         *service.CategoryHierarchyService
	classSvc    *service.ClassificationService
	cache       cache.Cache
	adminLogger func(ctx context.Context, adminID int, action, notes string)
}

func NewCategoryHandler(svc *service.CategoryHierarchyService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

func (h *CategoryHandler) WithClassificationService(c *service.ClassificationService) *CategoryHandler {
	h.classSvc = c
	return h
}

func (h *CategoryHandler) WithCache(c cache.Cache) *CategoryHandler {
	h.cache = c
	return h
}

func (h *CategoryHandler) WithAdminLogger(fn func(ctx context.Context, adminID int, action, notes string)) *CategoryHandler {
	h.adminLogger = fn
	return h
}

func (h *CategoryHandler) logAdminAction(c *fiber.Ctx, action, notes string) {
	if h.adminLogger != nil {
		adminID, _ := c.Locals("userID").(int)
		h.adminLogger(c.Context(), adminID, action, notes)
	}
}

func (h *CategoryHandler) invalidateCategoryCaches(ctx context.Context) {
	if h.cache != nil {
		for _, lang := range []string{"en", "am", "om", "or", "ti", ""} {
			for _, d := range []int{1, 2, 3, 4, 0, 6} {
				for _, system := range []string{"", "SYS_PROD", "SYS_SRV", "SYS_PRM", "SYS_EMP", "SYS_GIG", "SYS_MED", "SYS_OPP"} {
					_ = h.cache.Delete(ctx, fmt.Sprintf("category_tree_%s_d%d_s%s", lang, d, system))
					if system == "" {
						_ = h.cache.Delete(ctx, fmt.Sprintf("category_tree_%s_d%d", lang, d))
					}
				}
			}
			_ = h.cache.Delete(ctx, fmt.Sprintf("category_tree_%s", lang))
		}
	}
}

// GetCategoryTree returns the hierarchical category tree with configurable depth
// GET /api/categories/tree?lang=en&depth=4
func (h *CategoryHandler) GetCategoryTree(c *fiber.Ctx) error {
	lang := c.Query("lang", "en")
	depth := c.QueryInt("depth", 4)
	systemCode := strings.TrimSpace(c.Query("system_code"))
	cacheKey := fmt.Sprintf("category_tree_%s_d%d_s%s", lang, depth, systemCode)

	if h.cache != nil {
		if cached, ok := h.cache.Get(c.Context(), cacheKey); ok && len(cached) > 0 {
			c.Set("Content-Type", "application/json")
			return c.Send(cached)
		}
	}

	tree, err := h.svc.GetCategoryTreeWithDepth(c.Context(), lang, depth, systemCode)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "failed to retrieve category tree",
		})
	}

	respBytes, err := json.Marshal(fiber.Map{
		"success": true,
		"data":    tree,
	})
	if err == nil && h.cache != nil {
		_ = h.cache.Set(c.Context(), cacheKey, respBytes, 1*time.Hour)
	}

	c.Set("Content-Type", "application/json")
	return c.Send(respBytes)
}

// SearchCategories performs an ultra-fast hierarchical search across all active branches
// returning full ancestor breadcrumbs (e.g. "Food & Beverage › Alcoholic Beverages › Beer Products")
// GET /api/categories/search?q=beer&lang=en&limit=20
func (h *CategoryHandler) SearchCategories(c *fiber.Ctx) error {
	q := c.Query("q")
	if q == "" {
		return c.JSON(fiber.Map{
			"success": true,
			"data":    []models.CategorySearchResult{},
		})
	}

	lang := c.Query("lang", "en")
	limit := c.QueryInt("limit", 20)

	results, err := h.svc.SearchCategories(c.Context(), q, lang, limit, c.Query("system_code"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "failed to search categories",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    results,
	})
}

// ResolveCategory resolves a category by term/alias using database resolution
// GET /api/categories/resolve?q=phone&lang=en
func (h *CategoryHandler) ResolveCategory(c *fiber.Ctx) error {
	q := c.Query("q")
	if q == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "query parameter 'q' is required",
		})
	}
	lang := c.Query("lang", "en")
	intent, err := h.svc.ResolveCategoryIntent(c.Context(), q, lang, c.Query("system_code"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "failed to resolve category",
		})
	}
	if (!intent.HasIntent || intent.Category == nil) && len(intent.Alternatives) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "no matching category found",
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data":    intent.Category,
		"intent":  intent,
	})
}

// ResolveCategoryIntent resolves full hierarchical category intent with 1-tap subcategories & shared classification intelligence
// GET /api/categories/intent?q=phone&lang=en&activity=sale
func (h *CategoryHandler) ResolveCategoryIntent(c *fiber.Ctx) error {
	q := c.Query("q")
	lang := c.Query("lang", "en")
	activity := c.Query("activity", "sale")
	systemCode := strings.TrimSpace(c.Query("system_code"))
	intent, err := h.svc.ResolveCategoryIntent(c.Context(), q, lang, systemCode)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "failed to resolve category intent",
		})
	}
	if h.classSvc != nil && q != "" {
		if cls, clsErr := h.classSvc.ClassifyListingInput(c.Context(), models.ClassifyProductRequest{
			Query:                    q,
			Activity:                 activity,
			Lang:                     lang,
			ClassificationSystemCode: systemCode,
		}); clsErr == nil && cls != nil {
			intent.InputRole = cls.InputRole
			intent.IsBrandOnly = cls.IsBrandOnly
			intent.DetectedBrand = cls.DetectedBrand
			intent.DetectedModel = cls.DetectedModel
			intent.DetectedCondition = cls.DetectedCondition
			intent.PrefilledAttributes = cls.PrefilledAttributes
			intent.ClassificationHint = cls.ClassificationHint
			intent.ClarificationPrompt = cls.ClarificationPrompt
			if cls.SuggestedCorrection != "" {
				intent.SuggestedCorrection = cls.SuggestedCorrection
			}
			if intent.SuggestedCorrection != "" && strings.EqualFold(strings.TrimSpace(intent.SuggestedCorrection), strings.TrimSpace(q)) {
				intent.SuggestedCorrection = ""
			}
			if cls.ConfidenceTier != "" {
				intent.ConfidenceTier = cls.ConfidenceTier
			}

			// Condition or technical attribute inputs (e.g. "Used", "256 GB") must NEVER be promoted into categories
			if cls.InputRole == "condition" || cls.InputRole == "attribute" {
				intent.HasIntent = true
				intent.IsAmbiguous = false
				intent.Category = nil
				intent.Breadcrumbs = nil
				intent.Children = nil
				intent.Alternatives = nil
				intent.CanonicalEntity = nil
			} else if cls.HasMatch {
				intent.HasIntent = true
				if cls.PrimaryCategory != nil {
					intent.Category = cls.PrimaryCategory
					intent.Breadcrumbs = cls.PrimaryCategory.Breadcrumbs
				}
				intent.Children = cls.Subtypes
				if len(cls.Candidates) > 0 {
					intent.Alternatives = cls.Candidates
				}
				if cls.IsAmbiguous {
					intent.IsAmbiguous = true
				}
				if cls.CanonicalEntity != nil {
					intent.CanonicalEntity = cls.CanonicalEntity
				}
				if len(cls.DiscoveryPaths) > 0 {
					intent.DiscoveryPaths = cls.DiscoveryPaths
				}
			} else if len(cls.Candidates) > 0 {
				intent.HasIntent = true
				intent.Alternatives = cls.Candidates
				intent.IsAmbiguous = cls.IsAmbiguous
			}
		}
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data":    intent,
	})
}

// GetCategory returns a single category with breadcrumbs
// GET /api/categories/:id?lang=en
func (h *CategoryHandler) GetCategory(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid category ID",
		})
	}

	lang := c.Query("lang", "en")

	cat, err := h.svc.GetByID(c.Context(), id, lang)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "category not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    cat,
	})
}

// GetCategoryBySlug returns a category by slug
// GET /api/categories/slug/:slug?lang=en
func (h *CategoryHandler) GetCategoryBySlug(c *fiber.Ctx) error {
	slug := c.Params("slug")
	lang := c.Query("lang", "en")

	cat, err := h.svc.GetBySlug(c.Context(), slug, lang)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "category not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    cat,
	})
}

// ListCategories returns a filtered list of categories
// GET /api/categories?parent_id=1&level=2&is_active=true&page=1&limit=50
func (h *CategoryHandler) ListCategories(c *fiber.Ctx) error {
	filter := models.CategoryFilter{
		Page:  1,
		Limit: 50,
	}

	if parentID := c.QueryInt("parent_id", -1); parentID >= 0 {
		filter.ParentID = &parentID
	}
	if level := c.QueryInt("level", -1); level >= 0 {
		filter.Level = &level
	}
	if isActive := c.Query("is_active"); isActive != "" {
		active := isActive == "true"
		filter.IsActive = &active
	}
	if isLeaf := c.Query("is_leaf"); isLeaf != "" {
		leaf := isLeaf == "true"
		filter.IsLeaf = &leaf
	}
	if search := c.Query("search"); search != "" {
		filter.SearchTerm = search
	}
	if lang := c.Query("lang"); lang != "" {
		filter.Lang = lang
	}
	filter.SystemCode = strings.TrimSpace(c.Query("system_code"))
	if needsReview := c.Query("needs_review"); needsReview != "" {
		includeReview := needsReview == "true"
		filter.NeedsReview = &includeReview
	}
	if page := c.QueryInt("page", 1); page > 0 {
		filter.Page = page
	}
	if limit := c.QueryInt("limit", 50); limit > 0 && limit <= 500 {
		filter.Limit = limit
	}

	categories, err := h.svc.ListCategories(c.Context(), filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "failed to retrieve categories",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    categories,
	})
}

// GetCategoryChildren returns direct children of a category
// GET /api/categories/:id/children?lang=en
func (h *CategoryHandler) GetCategoryChildren(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid category ID",
		})
	}

	lang := c.Query("lang", "en")
	filter := models.CategoryFilter{
		ParentID:   &id,
		Lang:       lang,
		Page:       1,
		Limit:      500,
		SystemCode: strings.TrimSpace(c.Query("system_code")),
	}

	active := true
	filter.IsActive = &active
	needsReview := false
	filter.NeedsReview = &needsReview

	children, err := h.svc.ListCategories(c.Context(), filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "failed to retrieve child categories",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    children,
	})
}

// GetCategoryRelated returns related cross-discovery categories for a category
// GET /api/categories/:id/related?lang=en
func (h *CategoryHandler) GetCategoryRelated(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid category ID",
		})
	}

	lang := c.Query("lang", "en")
	related, err := h.svc.GetRelatedCategories(c.Context(), id, lang)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "failed to retrieve related categories",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    related,
	})
}

// GetCategoryBreadcrumbs returns the breadcrumb path for a category
// GET /api/categories/:id/ancestors?lang=en
func (h *CategoryHandler) GetCategoryBreadcrumbs(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid category ID",
		})
	}

	lang := c.Query("lang", "en")

	breadcrumbs, err := h.svc.GetBreadcrumbs(c.Context(), id, lang)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "failed to retrieve breadcrumbs",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    breadcrumbs,
	})
}

// CreateCategory creates a new category (admin only)
// POST /api/admin/categories
func (h *CategoryHandler) CreateCategory(c *fiber.Ctx) error {
	var req models.CategoryHierarchy
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid request body",
		})
	}

	id, err := h.svc.CreateCategory(c.Context(), &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	h.logAdminAction(c, "CREATE_CATEGORY", fmt.Sprintf("Created category ID=%d slug=%s name=%s", id, req.Slug, req.NameEn))
	h.invalidateCategoryCaches(c.Context())

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"id": id,
		},
	})
}

// UpdateCategory updates an existing category (admin only)
// PUT /api/admin/categories/:id
func (h *CategoryHandler) UpdateCategory(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid category ID",
		})
	}

	var req models.CategoryHierarchy
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid request body",
		})
	}

	req.ID = id

	if err := h.svc.UpdateCategory(c.Context(), &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	h.logAdminAction(c, "UPDATE_CATEGORY", fmt.Sprintf("Updated category ID=%d slug=%s name=%s", id, req.Slug, req.NameEn))
	h.invalidateCategoryCaches(c.Context())

	return c.JSON(fiber.Map{
		"success": true,
		"message": "category updated successfully",
	})
}

// DeleteCategory deletes a category (admin only)
// DELETE /api/admin/categories/:id
func (h *CategoryHandler) DeleteCategory(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid category ID",
		})
	}

	if err := h.svc.DeleteCategory(c.Context(), id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	h.logAdminAction(c, "DELETE_CATEGORY", fmt.Sprintf("Deleted category ID=%d", id))
	h.invalidateCategoryCaches(c.Context())

	return c.JSON(fiber.Map{
		"success": true,
		"message": "category deleted successfully",
	})
}

// GetCategoryStats returns category statistics (admin only)
// GET /api/admin/categories/:id/stats
func (h *CategoryHandler) GetCategoryStats(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid category ID",
		})
	}

	stats, err := h.svc.GetCategoryStats(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "category not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}

// GetRoots returns all active root/pillar categories (level = 1)
// GET /api/categories/roots?lang=en
func (h *CategoryHandler) GetRoots(c *fiber.Ctx) error {
	lang := c.Query("lang", "en")
	roots, err := h.svc.GetRoots(c.Context(), lang, strings.TrimSpace(c.Query("system_code")))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "failed to retrieve root categories",
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data":    roots,
	})
}

// CheckSlug checks if a category slug is available
// GET /api/categories/check-slug?slug=xyz&exclude_id=12
func (h *CategoryHandler) CheckSlug(c *fiber.Ctx) error {
	slug := c.Query("slug")
	if slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "slug query parameter is required",
		})
	}
	excludeID := c.QueryInt("exclude_id", 0)
	available, err := h.svc.CheckSlugAvailability(c.Context(), slug, excludeID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "failed to check slug availability",
		})
	}
	return c.JSON(fiber.Map{
		"success":   true,
		"available": available,
		"slug":      slug,
	})
}

// ReorderCategory updates a category's display order (admin only)
// PUT /api/admin/categories/:id/reorder
func (h *CategoryHandler) ReorderCategory(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid category ID",
		})
	}
	var body struct {
		DisplayOrder int `json:"display_order"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid request body",
		})
	}
	if err := h.svc.ReorderCategory(c.Context(), id, body.DisplayOrder); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	h.logAdminAction(c, "REORDER_CATEGORY", fmt.Sprintf("Reordered category ID=%d to order=%d", id, body.DisplayOrder))
	h.invalidateCategoryCaches(c.Context())

	return c.JSON(fiber.Map{
		"success": true,
		"message": "category order updated successfully",
	})
}

// SetCategoryStatus toggles active/inactive state of a category (admin only)
// PUT /api/admin/categories/:id/status
func (h *CategoryHandler) SetCategoryStatus(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid category ID",
		})
	}
	var body struct {
		IsActive bool `json:"is_active"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid request body",
		})
	}
	if err := h.svc.SetCategoryStatus(c.Context(), id, body.IsActive); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	h.logAdminAction(c, "SET_CATEGORY_STATUS", fmt.Sprintf("Set category ID=%d is_active=%v", id, body.IsActive))
	h.invalidateCategoryCaches(c.Context())

	return c.JSON(fiber.Map{
		"success": true,
		"message": "category status updated successfully",
	})
}

// BrowseCatalog returns server-paginated alphabetical & localized categories across the full 20,500+ database catalog
// GET /api/categories/catalog?q=&letter=&lang=en&root_id=0&page=1&limit=30
func (h *CategoryHandler) BrowseCatalog(c *fiber.Ctx) error {
	f := models.CatalogFilter{
		Query:      c.Query("q"),
		Letter:     c.Query("letter"),
		Activity:   c.Query("activity"),
		Lang:       c.Query("lang", "en"),
		SystemCode: strings.TrimSpace(c.Query("system_code")),
		LeafOnly:   c.Query("leaf_only") == "true",
		RootID:     c.QueryInt("root_id", 0),
		Page:       c.QueryInt("page", 1),
		Limit:      c.QueryInt("limit", 30),
	}
	res, err := h.svc.BrowseCatalog(c.Context(), f)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "failed to browse category catalog",
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data":    res,
	})
}

// ListCategoryAliases returns registered synonyms & aliases for a category
// GET /api/categories/:id/aliases
func (h *CategoryHandler) ListCategoryAliases(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "invalid category ID"})
	}
	aliases, err := h.svc.ListAliases(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": aliases})
}

// AddCategoryAlias adds a new synonym/translation alias (admin only)
// POST /api/admin/categories/:id/aliases
func (h *CategoryHandler) AddCategoryAlias(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "invalid category ID"})
	}
	var body struct {
		Alias    string `json:"alias"`
		Language string `json:"language"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "invalid request body"})
	}
	rec, err := h.svc.AddAlias(c.Context(), id, body.Alias, body.Language)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	h.logAdminAction(c, "ADD_CATEGORY_ALIAS", fmt.Sprintf("Added alias '%s' (%s) to category ID=%d", rec.Alias, rec.Language, id))
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "data": rec})
}

// DeleteCategoryAlias removes an alias (admin only)
// DELETE /api/admin/categories/:id/aliases/:alias_id
func (h *CategoryHandler) DeleteCategoryAlias(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	aliasID, err2 := strconv.Atoi(c.Params("alias_id"))
	if err != nil || err2 != nil || id <= 0 || aliasID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "invalid ID"})
	}
	if err := h.svc.DeleteAlias(c.Context(), id, aliasID); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	h.logAdminAction(c, "DELETE_CATEGORY_ALIAS", fmt.Sprintf("Deleted alias ID=%d from category ID=%d", aliasID, id))
	return c.JSON(fiber.Map{"success": true, "message": "alias deleted"})
}
