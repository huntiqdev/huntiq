package handlers

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/your-org/used-tools-marketplace/internal/middleware"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/pkg/response"
)

// GetMyAdminScope returns the geographic grant resolved from the authenticated
// users.id identity by RequireAdminScope.
func (h *AdminHandler) GetMyAdminScope(c *fiber.Ctx) error {
	return response.OK(c, middleware.AdminScopeFromContext(c))
}

func (h *AdminHandler) CheckMyRegionScope(c *fiber.Ctx) error {
	scope := middleware.AdminScopeFromContext(c)
	region := models.NormalizeRegionName(c.Params("region"))
	return response.OK(c, fiber.Map{
		"region":         region,
		"has_permission": scope.AllowsRegion(region, time.Now()),
	})
}

// UpdateAdminScope replaces the target administrator's active geographic
// assignments. The actor and target are integer users.id values; no request
// UUID is accepted as an administrator identity.
func (h *AdminHandler) UpdateAdminScope(c *fiber.Ctx) error {
	actorID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var body struct {
		AdminID     int        `json:"admin_id"`
		ScopeType   string     `json:"scope_type"`
		ScopeRegion string     `json:"scope_region"`
		LocationIDs []int      `json:"location_ids"`
		ValidUntil  *time.Time `json:"valid_until"`
		Revoke      bool       `json:"revoke"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	adminID := body.AdminID
	if id := c.Params("id"); id != "" {
		adminID, err = parseIDParam(c, "id")
		if err != nil {
			return err
		}
	}
	if adminID <= 0 {
		return response.BadRequest(c, "admin_id is required")
	}
	if body.ValidUntil != nil && !body.ValidUntil.After(time.Now()) && !body.Revoke {
		return response.BadRequest(c, "valid_until must be in the future")
	}
	if body.ScopeType == "" && !body.Revoke {
		return response.BadRequest(c, "scope_type is required")
	}
	if body.ScopeType == "regional" && len(body.LocationIDs) == 0 {
		body.ScopeRegion = models.NormalizeRegionName(strings.TrimSpace(body.ScopeRegion))
	}
	if err := h.svc.UpdateAdminLocationScope(c.Context(), adminID, actorID, body.ScopeType, body.ScopeRegion, body.LocationIDs, body.ValidUntil, body.Revoke); err != nil {
		return response.BadRequest(c, err.Error())
	}
	h.svc.InsertAdminLog(c.Context(), models.AdminLog{
		AdminID:      actorID,
		TargetUserID: &adminID,
		Action:       "ADMIN_SCOPE_UPDATED",
		Notes:        "Administrator geographic assignment updated",
		IPAddress:    c.IP(),
	})
	return response.OK(c, fiber.Map{"message": "administrator scope updated"})
}
