package handlers

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/service"
	"github.com/your-org/used-tools-marketplace/pkg/response"
)

type ContactPrivacyHandler struct {
	svc *service.ContactPrivacyService
}

func NewContactPrivacyHandler(svc *service.ContactPrivacyService) *ContactPrivacyHandler {
	return &ContactPrivacyHandler{svc: svc}
}

func (h *ContactPrivacyHandler) GetPreferences(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	prefs, err := h.svc.GetPreferences(c.Context(), userID)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OK(c, prefs)
}

func (h *ContactPrivacyHandler) SetPreferences(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var prefs models.ContactPreferences
	if err := c.BodyParser(&prefs); err != nil {
		return response.BadRequest(c, "invalid contact preference request")
	}
	if prefs.PhoneVisibility != "private" && prefs.PhoneVisibility != "approval" && prefs.PhoneVisibility != "public" {
		return response.BadRequest(c, "phone_visibility must be private, approval, or public")
	}
	if err := h.svc.SetPreferences(c.Context(), userID, prefs, c.IP()); err != nil {
		return response.InternalError(c, err)
	}
	updated, err := h.svc.GetPreferences(c.Context(), userID)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OK(c, updated)
}

func (h *ContactPrivacyHandler) RequestPhone(c *fiber.Ctx) error {
	requesterID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var body struct {
		OwnerID   int  `json:"owner_id"`
		ProductID *int `json:"product_id"`
	}
	if err := c.BodyParser(&body); err != nil || body.OwnerID <= 0 {
		return response.BadRequest(c, "owner_id is required")
	}
	request, err := h.svc.RequestPhone(c.Context(), body.OwnerID, requesterID, body.ProductID, c.IP())
	if err != nil {
		if err.Error() == "contact request rate limit reached" {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"success": false, "error": err.Error()})
		}
		switch err.Error() {
		case "cannot request access to your own phone number", "contact owner not found", "contact owner is unavailable",
			"owner is not accepting phone access requests", "listing is unavailable", "requesting account is unavailable",
			"owner accepts requests from phone-verified accounts only":
			return response.BadRequest(c, err.Error())
		default:
			return response.InternalError(c, err)
		}
	}
	return response.Created(c, request)
}

func contactRequestLimit(c *fiber.Ctx) int {
	limit, err := strconv.Atoi(c.Query("limit", "50"))
	if err != nil || limit < 1 {
		return 50
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func (h *ContactPrivacyHandler) Incoming(c *fiber.Ctx) error {
	ownerID, err := mustUserID(c)
	if err != nil {
		return err
	}
	requests, err := h.svc.Incoming(c.Context(), ownerID, contactRequestLimit(c))
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OKList(c, requests)
}

func (h *ContactPrivacyHandler) Mine(c *fiber.Ctx) error {
	requesterID, err := mustUserID(c)
	if err != nil {
		return err
	}
	requests, err := h.svc.Mine(c.Context(), requesterID, contactRequestLimit(c))
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OKList(c, requests)
}

func (h *ContactPrivacyHandler) Resolve(c *fiber.Ctx) error {
	ownerID, err := mustUserID(c)
	if err != nil {
		return err
	}
	requestID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || requestID <= 0 {
		return response.BadRequest(c, "invalid contact request id")
	}
	var body struct {
		Decision string `json:"decision"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid contact request decision")
	}
	if err := h.svc.Resolve(c.Context(), ownerID, requestID, body.Decision, c.IP()); err != nil {
		switch err.Error() {
		case "decision must be approved or rejected", "contact request not found, already resolved, or expired":
			return response.BadRequest(c, err.Error())
		default:
			return response.InternalError(c, err)
		}
	}
	return response.OK(c, fiber.Map{"id": requestID, "status": body.Decision})
}

func (h *ContactPrivacyHandler) Phone(c *fiber.Ctx) error {
	requesterID, err := mustUserID(c)
	if err != nil {
		return err
	}
	requestID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || requestID <= 0 {
		return response.BadRequest(c, "invalid contact request id")
	}
	phone, err := h.svc.PhoneForRequest(c.Context(), requesterID, requestID, c.IP())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || err.Error() == "phone access is not approved or is no longer available" {
			return response.Forbidden(c, err.Error())
		}
		return response.InternalError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store, private")
	return response.OK(c, fiber.Map{"phone": phone})
}
