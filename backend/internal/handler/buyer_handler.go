package handlers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/service"
	"github.com/your-org/used-tools-marketplace/pkg/dto"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
	"github.com/your-org/used-tools-marketplace/pkg/response"
	"github.com/your-org/used-tools-marketplace/pkg/validations"
)

// BuyerHandler handles all buyer-specific HTTP endpoints.
// Auth endpoints (register, login, forgot/reset password, OTP) remain in AuthHandler
// because they are shared with the seller flow and run before a JWT exists.
type BuyerHandler struct {
	authSvc  *service.AuthService
	adminSvc *service.AdminService
}

func NewBuyerHandler(authSvc *service.AuthService) *BuyerHandler {
	return &BuyerHandler{authSvc: authSvc}
}

func (h *BuyerHandler) WithAdminService(a *service.AdminService) *BuyerHandler {
	h.adminSvc = a
	return h
}

// GET /api/buyer/profile
func (h *BuyerHandler) GetProfile(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	u, err := h.authSvc.GetProfile(c.Context(), userID)
	if err != nil {
		return response.NotFound(c, "profile not found")
	}
	return response.OK(c, u)
}

// PUT /api/buyer/profile
func (h *BuyerHandler) UpdateProfile(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var body struct {
		Name      string  `json:"name"`
		Email     string  `json:"email"`
		AvatarURL *string `json:"avatar_url"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if body.Name == "" {
		return response.BadRequest(c, "name is required")
	}
	if body.AvatarURL != nil && strings.TrimSpace(*body.AvatarURL) != "" {
		if !validations.ValidateMediaOrDocURL(*body.AvatarURL) {
			return response.BadRequest(c, "invalid or untrusted avatar URL")
		}
	}
	if err := h.authSvc.UpdateBuyerProfile(c.Context(), userID, body.Name, body.Email, body.AvatarURL); err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.OK(c, fiber.Map{"message": "profile updated"})
}

// PUT /api/buyer/password
func (h *BuyerHandler) ChangePassword(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if body.CurrentPassword == "" || body.NewPassword == "" {
		return response.BadRequest(c, "current_password and new_password are required")
	}
	if valid, errKey := validations.ValidatePassword(body.NewPassword); !valid {
		return response.BadRequest(c, validations.PasswordErrorMessage(errKey))
	}
	if err := h.authSvc.ChangePassword(c.Context(), userID, body.CurrentPassword, body.NewPassword); err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.OK(c, fiber.Map{"message": "password updated"})
}

// GET /api/buyer/orders
func (h *BuyerHandler) GetOrders(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	orders, err := h.authSvc.GetBuyerOrders(c.Context(), userID)
	if err != nil {
		return response.InternalError(c, err)
	}
	if orders == nil {
		orders = []map[string]interface{}{}
	}
	return response.OK(c, orders)
}

// PUT /api/buyer/orders/:id — buyers can cancel only their own active enquiries.
func (h *BuyerHandler) CancelOrder(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil { return err }
	orderID, err := parseIDParam(c, "id")
	if err != nil { return err }
	if err := h.authSvc.CancelBuyerOrder(c.Context(), orderID, userID); err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.OK(c, fiber.Map{"message": "enquiry cancelled"})
}

// POST /api/buyer/upgrade-tier — submit tier upgrade request after payment
func (h *BuyerHandler) UpgradeTier(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var req dto.BuyerUpgradeRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if h.adminSvc != nil {
		if val := h.adminSvc.GetSetting(c.Context(), "allow_buyer_tier_upgrade"); val == "false" {
			return response.BadRequest(c, "buyer tier upgrades are currently closed — contact admin")
		}
	}
	if err := h.authSvc.UpgradeBuyerTier(c.Context(), userID, req); err != nil {
		var appErr *apperrors.AppError
		if errors.As(err, &appErr) {
			return response.AppError(c, appErr)
		}
		return response.BadRequest(c, err.Error())
	}
	return response.OK(c, fiber.Map{"message": "upgrade request submitted — pending admin approval"})
}

// GET /api/buyer/notifications
func (h *BuyerHandler) ListNotifications(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	notifs, err := h.authSvc.GetBuyerNotifications(c.Context(), userID)
	if err != nil {
		return response.InternalError(c, err)
	}
	if notifs == nil {
		notifs = []map[string]interface{}{}
	}
	return response.OKList(c, notifs)
}

// PUT /api/buyer/notifications/:id/read
func (h *BuyerHandler) MarkNotificationRead(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	id, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.authSvc.MarkBuyerNotificationRead(c.Context(), id, userID); err != nil {
		return response.InternalError(c, err)
	}
	return response.OK(c, fiber.Map{"message": "marked as read"})
}

// GET /api/buyer/upgrade-tier — list buyer's own upgrade requests
func (h *BuyerHandler) GetUpgradeRequests(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	requests, err := h.authSvc.GetBuyerUpgradeRequestsByUser(c.Context(), userID)
	if err != nil {
		return response.InternalError(c, err)
	}
	if requests == nil {
		requests = []map[string]interface{}{}
	}
	return response.OKList(c, requests)
}

// POST /api/buyer/refunds
func (h *BuyerHandler) CreateRefundRequest(c *fiber.Ctx) error {
	buyerID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var body struct {
		TransactionID *int     `json:"transaction_id"`
		ProductID     *int     `json:"product_id"`
		Amount        float64  `json:"amount"`
		Reason        string   `json:"reason"`
		Description   string   `json:"description"`
		EvidenceURLs  []string `json:"evidence_urls"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if body.Amount <= 0 || strings.TrimSpace(body.Reason) == "" {
		return response.BadRequest(c, "amount and reason are required")
	}

	for _, u := range body.EvidenceURLs {
		if !validations.ValidateMediaOrDocURL(u) {
			return response.BadRequest(c, "invalid or untrusted evidence URL: "+u)
		}
	}

	req := &models.RefundRequest{
		TransactionID: body.TransactionID,
		ProductID:     body.ProductID,
		RequesterID:   buyerID,
		RequesterRole: "buyer",
		Amount:        body.Amount,
		Reason:        strings.TrimSpace(body.Reason),
		Description:   strings.TrimSpace(body.Description),
		EvidenceURLs:  body.EvidenceURLs,
	}
	id, err := h.adminSvc.CreateRefundRequest(c.Context(), req)
	if err != nil {
		return response.InternalError(c, err)
	}
	req.ID = id
	req.Status = "pending"
	return response.Created(c, req)
}

// POST /api/reports
func (h *BuyerHandler) CreateAbuseReport(c *fiber.Ctx) error {
	var body struct {
		ReportedUserID    *int     `json:"reported_user_id"`
		ReportedProductID *int     `json:"reported_product_id"`
		Reason            string   `json:"reason"`
		Description       string   `json:"description"`
		EvidenceURLs      []string `json:"evidence_urls"`
		Priority          string   `json:"priority"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if strings.TrimSpace(body.Reason) == "" || strings.TrimSpace(body.Description) == "" {
		return response.BadRequest(c, "reason and description are required")
	}

	for _, u := range body.EvidenceURLs {
		if !validations.ValidateMediaOrDocURL(u) {
			return response.BadRequest(c, "invalid or untrusted evidence URL: "+u)
		}
	}
	var reporterID *int
	role := "anonymous"
	if uid, err := mustUserID(c); err == nil && uid > 0 {
		reporterID = &uid
		role = "user"
	}
	rep := &models.AbuseReport{
		ReporterID:        reporterID,
		ReporterRole:      role,
		ReportedUserID:    body.ReportedUserID,
		ReportedProductID: body.ReportedProductID,
		Reason:            body.Reason,
		Description:       body.Description,
		EvidenceURLs:      body.EvidenceURLs,
		Priority:          body.Priority,
	}
	id, err := h.adminSvc.CreateAbuseReport(c.Context(), rep)
	if err != nil {
		return response.InternalError(c, err)
	}
	rep.ID = id
	rep.Status = "pending"
	return response.Created(c, rep)
}

// POST /api/appeals
func (h *BuyerHandler) CreateAccountAppeal(c *fiber.Ctx) error {
	var body struct {
		UserID            int      `json:"user_id"`
		AppealType        string   `json:"appeal_type"`
		RelatedProductID  *int     `json:"related_product_id"`
		RelatedDocumentID *int     `json:"related_document_id"`
		Reason            string   `json:"reason"`
		EvidenceURLs      []string `json:"evidence_urls"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	uid := body.UserID
	if authUID, err := mustUserID(c); err == nil && authUID > 0 {
		uid = authUID // Prevent account appeal impersonation
	}
	if uid <= 0 || body.AppealType == "" || body.Reason == "" {
		return response.BadRequest(c, "user_id, appeal_type, and reason are required")
	}
	ap := &models.AccountAppeal{
		UserID:            uid,
		AppealType:        body.AppealType,
		RelatedProductID:  body.RelatedProductID,
		RelatedDocumentID: body.RelatedDocumentID,
		Reason:            body.Reason,
		EvidenceURLs:      body.EvidenceURLs,
	}
	id, err := h.adminSvc.CreateAccountAppeal(c.Context(), ap)
	if err != nil {
		if strings.Contains(err.Error(), "user not found") || strings.Contains(err.Error(), "already pending") {
			return response.BadRequest(c, err.Error())
		}
		return response.InternalError(c, err)
	}
	ap.ID = id
	ap.Status = "pending"
	return response.Created(c, ap)
}

// POST /api/contact
func (h *BuyerHandler) SubmitContactMessage(c *fiber.Ctx) error {
	var body struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Message string `json:"message"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	name := strings.TrimSpace(body.Name)
	email := strings.TrimSpace(body.Email)
	msg := strings.TrimSpace(body.Message)
	if name == "" || email == "" || msg == "" {
		return response.BadRequest(c, "name, email, and message are required")
	}

	// 1. Notify platform admins immediately
	title := fmt.Sprintf("Support Inquiry: %s", name)
	content := fmt.Sprintf("From: %s <%s>\nMessage:\n%s", name, email, msg)
	_ = h.adminSvc.CreateNotification(c.Context(), title, content, "info", "")

	// 2. Persist audit trail in reports
	var reporterID *int
	role := "anonymous"
	if uid, err := mustUserID(c); err == nil && uid > 0 {
		reporterID = &uid
		role = "user"
	}
	rep := &models.AbuseReport{
		ReporterID:   reporterID,
		ReporterRole: role,
		Reason:       "Customer Contact / Support: " + name,
		Description:  msg + " (Contact Email: " + email + ")",
		Priority:     "low",
	}
	_, _ = h.adminSvc.CreateAbuseReport(c.Context(), rep)

	return response.OK(c, fiber.Map{
		"success": true,
		"message": "support inquiry received successfully",
	})
}
