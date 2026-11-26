package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/your-org/used-tools-marketplace/internal/service"
)

type AdminHierarchyHandler struct {
	service *service.AdminHierarchyService
}

func NewAdminHierarchyHandler(service *service.AdminHierarchyService) *AdminHierarchyHandler {
	return &AdminHierarchyHandler{service: service}
}

// CreateSubAdminRequest represents the request to create a sub-admin
type CreateSubAdminRequest struct {
	NewAdminID uuid.UUID `json:"new_admin_id" validate:"required"`
	Level      string    `json:"level" validate:"required,oneof=super_admin head_admin manager staff"`
	Regions    []string  `json:"regions" validate:"required,min=1"`
}

// SuspendAdminRequest represents the request to suspend an admin
type SuspendAdminRequest struct {
	TargetID uuid.UUID `json:"target_id" validate:"required"`
	Reason   string    `json:"reason" validate:"required,min=10"`
}

// UpdateRegionsRequest represents the request to update admin regions
type UpdateRegionsRequest struct {
	TargetID   uuid.UUID `json:"target_id" validate:"required"`
	NewRegions []string  `json:"new_regions" validate:"required,min=1"`
}

// CreateSubAdmin handles POST /api/admin/hierarchy/create
func (h *AdminHierarchyHandler) CreateSubAdmin(c *fiber.Ctx) error {
	// Get creator ID from context (set by auth middleware)
	creatorID, ok := c.Locals("adminID").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	var req CreateSubAdminRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Validate regions
	validRegions := map[string]bool{
		"addis_ababa":        true,
		"dire_dawa":          true,
		"oromia":             true,
		"amhara":             true,
		"tigray":             true,
		"snnpr":              true,
		"somali":             true,
		"afar":               true,
		"benishangul_gumuz":  true,
		"gambela":            true,
		"harari":             true,
		"sidama":             true,
	}

	for _, region := range req.Regions {
		if !validRegions[region] {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid region: " + region,
			})
		}
	}

	// Create sub-admin
	if err := h.service.CreateSubAdmin(c.Context(), creatorID, req.NewAdminID, req.Level, req.Regions); err != nil {
		if err == service.ErrCannotCreateHigherLevel {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Cannot create admin with equal or higher level",
			})
		}
		if err == service.ErrRegionNotInScope {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Region not in your scope",
			})
		}
		if err == service.ErrInvalidRegionScope {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid region scope for admin level",
			})
		}
		if err == service.ErrMaxDepthExceeded {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Maximum hierarchy depth exceeded",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to create sub-admin",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Sub-admin created successfully",
	})
}

// SuspendAdmin handles POST /api/admin/hierarchy/suspend
func (h *AdminHierarchyHandler) SuspendAdmin(c *fiber.Ctx) error {
	suspenderID, ok := c.Locals("adminID").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	var req SuspendAdminRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	if err := h.service.SuspendAdmin(c.Context(), suspenderID, req.TargetID, req.Reason); err != nil {
		if err == service.ErrCannotModifyOwnHierarchy {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Cannot suspend yourself",
			})
		}
		if err == service.ErrInsufficientPermissions {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Insufficient permissions",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to suspend admin",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Admin suspended successfully",
	})
}

// ReactivateAdmin handles POST /api/admin/hierarchy/reactivate/:targetId
func (h *AdminHierarchyHandler) ReactivateAdmin(c *fiber.Ctx) error {
	reactivatorID, ok := c.Locals("adminID").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	targetIDStr := c.Params("targetId")
	targetID, err := uuid.Parse(targetIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid target ID",
		})
	}

	if err := h.service.ReactivateAdmin(c.Context(), reactivatorID, targetID); err != nil {
		if err == service.ErrCannotModifyOwnHierarchy {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Cannot reactivate yourself",
			})
		}
		if err == service.ErrInsufficientPermissions {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Insufficient permissions",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to reactivate admin",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Admin reactivated successfully",
	})
}

// GetSubordinates handles GET /api/admin/hierarchy/subordinates
func (h *AdminHierarchyHandler) GetSubordinates(c *fiber.Ctx) error {
	adminID, ok := c.Locals("adminID").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	subordinates, err := h.service.GetAdminSubordinates(c.Context(), adminID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to get subordinates",
		})
	}

	return c.JSON(fiber.Map{
		"success":      true,
		"subordinates": subordinates,
	})
}

// GetHierarchyTree handles GET /api/admin/hierarchy/tree
func (h *AdminHierarchyHandler) GetHierarchyTree(c *fiber.Ctx) error {
	adminID, ok := c.Locals("adminID").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	tree, err := h.service.GetAdminTree(c.Context(), adminID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to get hierarchy tree",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"tree":    tree,
	})
}

// GetMyRegions handles GET /api/admin/hierarchy/regions
func (h *AdminHierarchyHandler) GetMyRegions(c *fiber.Ctx) error {
	adminID, ok := c.Locals("adminID").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	regions, err := h.service.GetAdminRegions(c.Context(), adminID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to get regions",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"regions": regions,
	})
}

// GetRegionAdmins handles GET /api/admin/hierarchy/regions/:region/admins
func (h *AdminHierarchyHandler) GetRegionAdmins(c *fiber.Ctx) error {
	region := c.Params("region")

	admins, err := h.service.GetRegionAdmins(c.Context(), region)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to get region admins",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"admins":  admins,
	})
}

// UpdateAdminRegions handles PUT /api/admin/hierarchy/regions
func (h *AdminHierarchyHandler) UpdateAdminRegions(c *fiber.Ctx) error {
	updaterID, ok := c.Locals("adminID").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	var req UpdateRegionsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Validate regions
	validRegions := map[string]bool{
		"addis_ababa":        true,
		"dire_dawa":          true,
		"oromia":             true,
		"amhara":             true,
		"tigray":             true,
		"snnpr":              true,
		"somali":             true,
		"afar":               true,
		"benishangul_gumuz":  true,
		"gambela":            true,
		"harari":             true,
		"sidama":             true,
	}

	for _, region := range req.NewRegions {
		if !validRegions[region] {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid region: " + region,
			})
		}
	}

	if err := h.service.UpdateAdminRegions(c.Context(), updaterID, req.TargetID, req.NewRegions); err != nil {
		if err == service.ErrCannotModifyOwnHierarchy {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Cannot modify your own regions",
			})
		}
		if err == service.ErrInsufficientPermissions {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Insufficient permissions",
			})
		}
		if err == service.ErrRegionNotInScope {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Region not in your scope",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to update regions",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Regions updated successfully",
	})
}

// GetCreationHistory handles GET /api/admin/hierarchy/history
func (h *AdminHierarchyHandler) GetCreationHistory(c *fiber.Ctx) error {
	adminID, ok := c.Locals("adminID").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	history, err := h.service.GetCreationHistory(c.Context(), adminID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to get creation history",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"history": history,
	})
}

// GetMyLevel handles GET /api/admin/hierarchy/level
func (h *AdminHierarchyHandler) GetMyLevel(c *fiber.Ctx) error {
	adminID, ok := c.Locals("adminID").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	level, err := h.service.GetAdminLevel(c.Context(), adminID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to get admin level",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"level":   level,
	})
}

// CheckRegionPermission handles GET /api/admin/hierarchy/regions/:region/check
func (h *AdminHierarchyHandler) CheckRegionPermission(c *fiber.Ctx) error {
	adminID, ok := c.Locals("adminID").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	region := c.Params("region")

	hasPermission, err := h.service.HasPermissionInRegion(c.Context(), adminID, region)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to check permission",
		})
	}

	return c.JSON(fiber.Map{
		"success":        true,
		"has_permission": hasPermission,
	})
}
