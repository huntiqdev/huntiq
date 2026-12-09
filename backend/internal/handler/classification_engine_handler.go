package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

// ClassifyListing performs product-name-first intelligent classification across multilingual inputs.
// Supports GET /api/classification/classify?q=...&activity=sale&lang=en
// and POST /api/classification/classify with JSON body.
func (h *ClassificationHandler) ClassifyListing(c *fiber.Ctx) error {
	var req models.ClassifyProductRequest
	if c.Method() == fiber.MethodPost {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "invalid classification request body",
			})
		}
	} else {
		req.Query = c.Query("q")
		if req.Query == "" {
			req.Query = c.Query("title")
		}
		req.Activity = c.Query("activity", "sale")
		req.Lang = c.Query("lang", "en")
		req.Subtype = c.Query("subtype", "")
		req.ClassificationSystemCode = c.Query("system_code", "")
	}

	req.Query = strings.TrimSpace(req.Query)
	if req.Query == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "q or title is required",
		})
	}

	result, err := h.svc.ClassifyListingInput(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}
