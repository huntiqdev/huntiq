package handlers

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/internal/service"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
	"github.com/your-org/used-tools-marketplace/pkg/response"
)

type PaymentHandler struct {
	paymentService *service.PaymentService
	adminRepo      *repository.AdminRepo
	memSvc         *service.MembershipService
}

func NewPaymentHandler(paymentService *service.PaymentService, adminRepo *repository.AdminRepo) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
		adminRepo:      adminRepo,
	}
}

func (h *PaymentHandler) WithMembershipService(ms *service.MembershipService) *PaymentHandler {
	h.memSvc = ms
	return h
}

// GetPricing returns authoritative platform pricing and operating mode.
// GET /api/payments/pricing
func (h *PaymentHandler) GetPricing(c *fiber.Ctx) error {
	ctx := c.Context()
	prices, err := h.paymentService.GetPaymentRepo().GetTierPricing(ctx)
	if err != nil {
		return response.InternalError(c, err)
	}

	mode, _ := h.paymentService.GetPaymentRepo().GetGlobalOperatingMode(ctx)

	return response.OK(c, fiber.Map{
		"pricing":        prices,
		"operating_mode": mode,
	})
}

// GetUpgradeRequirements returns National ID, carry-over pass, and integrated phone KYC requirements for upgrading.
// GET /api/payments/upgrade-requirements?target_tier=gold|premium&track=seller|buyer
func (h *PaymentHandler) GetUpgradeRequirements(c *fiber.Ctx) error {
	callerID, ok := c.Locals("userID").(int)
	if !ok || callerID <= 0 {
		return response.Unauthorized(c, "authentication required")
	}
	userRole, _ := c.Locals("role").(string)
	track := strings.ToLower(strings.TrimSpace(c.Query("track", "")))
	if userRole == "buyer" || (track != "buyer" && track != "seller") {
		if userRole == "buyer" {
			track = "buyer"
		} else {
			track = "seller"
		}
	}
	targetTier := strings.ToLower(strings.TrimSpace(c.Query("target_tier", "gold")))
	if targetTier != "gold" && targetTier != "premium" && targetTier != "ultra" {
		targetTier = "gold"
	}

	req, err := h.paymentService.GetUpgradeRequirements(c.Context(), callerID, track, targetTier)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.OK(c, req)
}

// Checkout initiates a unified payment order.
// POST /api/payments/checkout
func (h *PaymentHandler) Checkout(c *fiber.Ctx) error {
	callerID, ok := c.Locals("userID").(int)
	if !ok || callerID <= 0 {
		return response.Unauthorized(c, "authentication required")
	}

	userRole, _ := c.Locals("role").(string)

	var req struct {
		OrderType    string `json:"order_type"` // tier_upgrade, listing_fee, reupload_fee
		Track        string `json:"track,omitempty"`
		TargetTier   string `json:"target_tier,omitempty"`
		DurationDays int    `json:"duration_days,omitempty"`
		ProductID    *int   `json:"product_id,omitempty"`
		Provider     string `json:"provider"` // demo_mock, telebirr, ethio_telecom
		PayerPhone   string `json:"payer_phone,omitempty"`
		OTPVerified  bool   `json:"otp_verified,omitempty"`
	}

	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid checkout payload")
	}

	req.OrderType = strings.TrimSpace(req.OrderType)
	if req.OrderType == "" {
		req.OrderType = models.OrderTypeTierUpgrade
	}

	effectiveRole := userRole
	if userRole == "buyer" {
		effectiveRole = "buyer"
	} else if strings.EqualFold(strings.TrimSpace(req.Track), "buyer") {
		effectiveRole = "buyer"
	} else if effectiveRole == "" {
		effectiveRole = "seller"
	}

	switch req.OrderType {
	case models.OrderTypeTierUpgrade, "membership":
		if req.TargetTier == "" {
			return response.BadRequest(c, "target_tier (gold or premium) is required for upgrade")
		}
		if req.DurationDays <= 0 {
			req.DurationDays = 30
		}

		order, err := h.paymentService.InitiateUpgradePayment(
			c.Context(),
			callerID,
			effectiveRole,
			req.TargetTier,
			req.DurationDays,
			req.Provider,
			req.PayerPhone,
			req.OTPVerified,
		)
		if err != nil {
			var appErr *apperrors.AppError
			if errors.As(err, &appErr) {
				return response.AppError(c, appErr)
			}
			return response.BadRequest(c, err.Error())
		}
		return response.OK(c, order)

	case models.OrderTypeListingFee:
		if req.ProductID == nil || *req.ProductID <= 0 {
			return response.BadRequest(c, "product_id is required for listing fee payment")
		}

		order, err := h.paymentService.InitiateListingFeePayment(
			c.Context(),
			callerID,
			*req.ProductID,
			req.Provider,
			req.PayerPhone,
		)
		if err != nil {
			return response.BadRequest(c, err.Error())
		}
		return response.OK(c, order)

	case models.OrderTypeReuploadFee:
		order, err := h.paymentService.InitiateReuploadFeePayment(
			c.Context(),
			callerID,
			req.Provider,
			req.PayerPhone,
		)
		if err != nil {
			return response.BadRequest(c, err.Error())
		}
		return response.OK(c, order)

	default:
		return response.BadRequest(c, fmt.Sprintf("unsupported order_type: %s", req.OrderType))
	}
}

// GetOrder fetches a payment order by its order_id.
// GET /api/payments/orders/:orderId
func (h *PaymentHandler) GetOrder(c *fiber.Ctx) error {
	callerID, ok := c.Locals("userID").(int)
	if !ok || callerID <= 0 {
		return response.Unauthorized(c, "authentication required")
	}

	role, _ := c.Locals("role").(string)
	orderID := c.Params("orderId")
	if orderID == "" {
		return response.BadRequest(c, "orderId parameter is required")
	}

	order, err := h.paymentService.GetPaymentRepo().GetOrderByOrderID(c.Context(), orderID)
	if err != nil || order == nil {
		return response.NotFound(c, "payment order not found")
	}

	// Security: users may only read their own orders; admins can view all
	if role != "admin" && order.UserID != callerID {
		return response.Forbidden(c, "access denied")
	}

	return response.OK(c, order)
}

// SubmitPaymentReference records an unverified user claim for later finance review.
func (h *PaymentHandler) SubmitPaymentReference(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok || userID <= 0 {
		return response.Unauthorized(c, "authentication required")
	}
	var req struct {
		Reference string `json:"reference"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid payment reference payload")
	}
	correlationID, _ := c.Locals("requestID").(string)
	item, err := h.paymentService.SubmitPaymentReference(c.Context(), userID, c.Params("orderId"), req.Reference, correlationID)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.OK(c, fiber.Map{
		"case":   item,
		"notice": "Reference received for investigation. A submitted reference is a claim only and does not confirm payment or activate membership.",
	})
}

func (h *PaymentHandler) GetMyPaymentVerificationCase(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int)
	if !ok || userID <= 0 {
		return response.Unauthorized(c, "authentication required")
	}
	item, err := h.paymentService.GetPaymentVerificationCase(c.Context(), userID, c.Params("orderId"))
	if err != nil || item == nil {
		return response.NotFound(c, "payment verification case not found")
	}
	return response.OK(c, fiber.Map{"case": item, "notice": "A submitted reference is not proof of payment."})
}

func (h *PaymentHandler) AdminListPaymentVerificationCases(c *fiber.Ctx) error {
	items, err := h.paymentService.ListPaymentVerificationCases(c.Context(), c.Query("status"), c.QueryInt("limit", 50))
	if err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.OK(c, fiber.Map{"cases": items})
}

func (h *PaymentHandler) AdminRecordPaymentVerificationEvidence(c *fiber.Ctx) error {
	adminID, ok := c.Locals("userID").(int)
	if !ok || adminID <= 0 {
		return response.Unauthorized(c, "administrator authentication required")
	}
	caseID, err := strconv.ParseInt(c.Params("caseID"), 10, 64)
	if err != nil || caseID <= 0 {
		return response.BadRequest(c, "invalid payment verification case ID")
	}
	var req struct {
		Source                string  `json:"source"`
		EvidenceReference     string  `json:"evidence_reference"`
		VerifiedAmount        float64 `json:"verified_amount"`
		VerifiedCurrency      string  `json:"verified_currency"`
		ProviderTransactionID string  `json:"provider_transaction_id"`
		Notes                 string  `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid finance evidence payload")
	}
	correlationID, _ := c.Locals("requestID").(string)
	if err := h.paymentService.RecordPaymentVerificationEvidence(
		c.Context(), caseID, adminID, req.Source, req.EvidenceReference,
		req.VerifiedAmount, req.VerifiedCurrency, req.ProviderTransactionID, req.Notes, correlationID,
	); err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.OK(c, fiber.Map{"case_id": caseID, "status": "evidence_recorded", "notice": "A different authorized finance administrator must review this evidence before payment can be verified."})
}

func (h *PaymentHandler) AdminDecidePaymentVerificationCase(c *fiber.Ctx) error {
	adminID, ok := c.Locals("userID").(int)
	if !ok || adminID <= 0 {
		return response.Unauthorized(c, "administrator authentication required")
	}
	caseID, err := strconv.ParseInt(c.Params("caseID"), 10, 64)
	if err != nil || caseID <= 0 {
		return response.BadRequest(c, "invalid payment verification case ID")
	}
	var req struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid finance decision payload")
	}
	correlationID, _ := c.Locals("requestID").(string)
	if err := h.paymentService.DecidePaymentVerificationCase(c.Context(), caseID, adminID, req.Decision, req.Reason, correlationID); err != nil {
		return response.BadRequest(c, err.Error())
	}
	if h.memSvc != nil && strings.EqualFold(strings.TrimSpace(req.Decision), "verify") {
		h.memSvc.InvalidateEntitlementCache()
	}
	return response.OK(c, fiber.Map{"case_id": caseID, "status": strings.ToLower(strings.TrimSpace(req.Decision))})
}

// VerifyOrder triggers verification of payment with the provider.
// POST /api/payments/verify/:orderId
func (h *PaymentHandler) VerifyOrder(c *fiber.Ctx) error {
	callerID, ok := c.Locals("userID").(int)
	if !ok || callerID <= 0 {
		return response.Unauthorized(c, "authentication required")
	}

	role, _ := c.Locals("role").(string)
	orderID := c.Params("orderId")
	if orderID == "" {
		return response.BadRequest(c, "orderId parameter is required")
	}

	order, err := h.paymentService.GetPaymentRepo().GetOrderByOrderID(c.Context(), orderID)
	if err != nil || order == nil {
		return response.NotFound(c, "payment order not found")
	}

	if role != "admin" && order.UserID != callerID {
		return response.Forbidden(c, "access denied")
	}

	updated, err := h.paymentService.VerifyAndActivatePayment(c.Context(), orderID)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.OK(c, updated)
}

// SimulateDemoOutcome is disabled — returns 410 Gone so fake upgrades can never be simulated.
// POST /api/payments/demo/simulate
func (h *PaymentHandler) SimulateDemoOutcome(c *fiber.Ctx) error {
	return c.Status(fiber.StatusGone).JSON(fiber.Map{
		"success": false,
		"error":   "simulated payment approval is disabled — only verified provider callbacks can confirm payments",
	})
}

// Webhook processes provider callback notifications.
// POST /api/payments/webhook/:provider
func (h *PaymentHandler) Webhook(c *fiber.Ctx) error {
	providerCode := c.Params("provider")
	rawBody := c.Body()
	sig := c.Get("X-Signature")
	if sig == "" {
		sig = c.Get("Signature")
	}

	if h.memSvc != nil {
		upg, err := h.memSvc.ProcessPaymentWebhook(c.Context(), providerCode, rawBody, sig)
		if err == nil {
			orderID := ""
			if upg != nil {
				orderID = upg.PaymentOrderID
			}
			return c.JSON(fiber.Map{
				"success":  true,
				"order_id": orderID,
				"status":   "SUCCESSFUL",
				"upgrade":  upg,
			})
		}
		// Only fall back to generic listing_fee / reupload_fee webhook handling when the order does not belong to a membership upgrade.
		errMsg := err.Error()
		if !strings.Contains(errMsg, "not found") && !strings.Contains(errMsg, "no target_tier") {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   errMsg,
			})
		}
	}

	order, err := h.paymentService.HandleWebhook(c.Context(), providerCode, rawBody, sig)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success":  true,
		"order_id": order.OrderID,
		"status":   order.Status,
	})
}

// SendMembershipOTP dispatches Fida OTP for membership upgrade confirmation.
// POST /api/membership/otp/send
func (h *PaymentHandler) SendMembershipOTP(c *fiber.Ctx) error {
	callerID, ok := c.Locals("userID").(int)
	if !ok || callerID <= 0 {
		return response.Unauthorized(c, "authentication required")
	}

	role, _ := c.Locals("role").(string)

	var req struct {
		Phone      string `json:"phone"`
		TargetTier string `json:"target_tier"`
	}
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Phone) == "" {
		return response.BadRequest(c, "valid phone number is required")
	}
	if req.TargetTier == "" {
		req.TargetTier = "gold"
	}

	_, err := h.paymentService.SendUpgradeOTP(c.Context(), callerID, req.Phone, req.TargetTier, role)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.OK(c, fiber.Map{
		"message": "Verification code dispatched via SMS",
	})
}

// VerifyMembershipOTP checks the OTP code for upgrade confirmation.
// POST /api/membership/otp/verify
func (h *PaymentHandler) VerifyMembershipOTP(c *fiber.Ctx) error {
	callerID, ok := c.Locals("userID").(int)
	if !ok || callerID <= 0 {
		return response.Unauthorized(c, "authentication required")
	}

	role, _ := c.Locals("role").(string)

	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Phone) == "" || strings.TrimSpace(req.Code) == "" {
		return response.BadRequest(c, "phone and code are required")
	}

	err := h.paymentService.VerifyUpgradeOTP(c.Context(), callerID, req.Phone, req.Code, role)
	if err != nil {
		return response.BadRequest(c, "invalid or expired verification code")
	}

	return response.OK(c, fiber.Map{
		"verified": true,
		"message":  "Phone verified for upgrade",
	})
}

// ── Admin Endpoints ──────────────────────────────────────────────────────────

// AdminListOrders lists payment orders with search and filtering.
// GET /api/admin/payments/orders
func (h *PaymentHandler) AdminListOrders(c *fiber.Ctx) error {
	filter := repository.PaymentOrderFilter{
		Provider:    c.Query("provider"),
		Status:      c.Query("status"),
		Environment: c.Query("environment"),
		Search:      c.Query("search"),
		Limit:       c.QueryInt("limit", 20),
		Offset:      c.QueryInt("offset", 0),
	}

	if uidStr := c.Query("user_id"); uidStr != "" {
		if uid, err := strconv.Atoi(uidStr); err == nil && uid > 0 {
			filter.UserID = &uid
		}
	}

	orders, total, err := h.paymentService.GetPaymentRepo().ListOrders(c.Context(), filter)
	if err != nil {
		return response.InternalError(c, err)
	}

	return response.OK(c, fiber.Map{
		"orders": orders,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}

// AdminGetOrderDetail fetches order detail including callback payload.
// GET /api/admin/payments/orders/:id
func (h *PaymentHandler) AdminGetOrderDetail(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		// try by orderID string
		order, err2 := h.paymentService.GetPaymentRepo().GetOrderByOrderID(c.Context(), idParam)
		if err2 != nil || order == nil {
			return response.NotFound(c, "order not found")
		}
		return response.OK(c, order)
	}

	order, err := h.paymentService.GetPaymentRepo().GetOrderByID(c.Context(), id)
	if err != nil || order == nil {
		return response.NotFound(c, "order not found")
	}

	return response.OK(c, order)
}

// AdminListDevelopmentPayments returns simulator history for configured test accounts only.
func (h *PaymentHandler) AdminListDevelopmentPayments(c *fiber.Ctx) error {
	orders, total, err := h.paymentService.ListDevelopmentPaymentOrders(
		c.Context(), c.Query("search"), c.Query("status"), c.QueryInt("limit", 50),
	)
	if err != nil {
		return response.Forbidden(c, err.Error())
	}
	return response.OK(c, fiber.Map{"mode": "TEST ONLY", "payments": orders, "total": total})
}

// AdminDecideDevelopmentPayment is permission-protected and records the test
// decision and membership activation atomically in the repository.
func (h *PaymentHandler) AdminDecideDevelopmentPayment(c *fiber.Ctx) error {
	adminID, ok := c.Locals("userID").(int)
	if !ok || adminID <= 0 {
		return response.Unauthorized(c, "administrator authentication required")
	}
	var req struct {
		Action           string `json:"action"`
		Reason           string `json:"reason"`
		DisplayReference string `json:"display_reference,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid simulator decision payload")
	}
	correlationID, _ := c.Locals("requestID").(string)
	if correlationID == "" {
		return response.InternalError(c, errors.New("request correlation ID is missing"))
	}
	if err := h.paymentService.DecideDevelopmentPayment(
		c.Context(), c.Params("orderID"), adminID, req.Action, req.Reason, req.DisplayReference, correlationID,
	); err != nil {
		return response.BadRequest(c, err.Error())
	}
	if h.memSvc != nil && strings.EqualFold(strings.TrimSpace(req.Action), "approve") {
		h.memSvc.InvalidateEntitlementCache()
	}
	return response.OK(c, fiber.Map{"mode": "TEST ONLY", "order_id": c.Params("orderID"), "decision": strings.ToLower(strings.TrimSpace(req.Action))})
}

// AdminGetProviders returns provider setups and active operating mode.
// GET /api/admin/payments/providers
func (h *PaymentHandler) AdminGetProviders(c *fiber.Ctx) error {
	configs, err := h.paymentService.GetPaymentRepo().GetProviderConfigs(c.Context())
	if err != nil {
		return response.InternalError(c, err)
	}

	mode, _ := h.paymentService.GetPaymentRepo().GetGlobalOperatingMode(c.Context())

	return response.OK(c, fiber.Map{
		"providers":      configs,
		"operating_mode": mode,
	})
}

// AdminUpdateProvider updates a provider's settings.
// PUT /api/admin/payments/providers/:code
func (h *PaymentHandler) AdminUpdateProvider(c *fiber.Ctx) error {
	adminID, _ := c.Locals("userID").(int)
	code := c.Params("code")

	var req struct {
		EnvironmentMode string `json:"environment_mode"`
		IsEnabled       bool   `json:"is_enabled"`
		APIEndpoint     string `json:"api_endpoint"`
		AppID           string `json:"app_id"`
		AppKey          string `json:"app_key"`
		ShortCode       string `json:"short_code"`
		NotifyURL       string `json:"notify_url"`
		ReturnURL       string `json:"return_url"`
	}

	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid body")
	}

	if req.EnvironmentMode == "" {
		req.EnvironmentMode = "demo"
	}

	err := h.paymentService.GetPaymentRepo().UpdateProviderConfig(
		c.Context(),
		code,
		req.EnvironmentMode,
		req.IsEnabled,
		req.APIEndpoint,
		req.AppID,
		req.AppKey,
		req.ShortCode,
		req.NotifyURL,
		req.ReturnURL,
		adminID,
	)
	if err != nil {
		return response.InternalError(c, err)
	}

	return response.OK(c, fiber.Map{
		"message": fmt.Sprintf("Provider %s configuration updated successfully", code),
	})
}

// AdminSwitchOperatingMode switches between demo and production mode with fail-closed validation.
// POST /api/admin/payments/switch-mode (Platform Owner only)
func (h *PaymentHandler) AdminSwitchOperatingMode(c *fiber.Ctx) error {
	adminID, _ := c.Locals("userID").(int)

	var req struct {
		Mode string `json:"mode"` // demo or production
	}

	if err := c.BodyParser(&req); err != nil || (req.Mode != "demo" && req.Mode != "production") {
		return response.BadRequest(c, "mode must be either 'demo' or 'production'")
	}

	if err := h.paymentService.SetOperatingMode(c.Context(), adminID, req.Mode); err != nil {
		return response.BadRequest(c, fmt.Sprintf("Mode switch failed (FAIL-CLOSED): %v", err))
	}

	// Audit log entry
	if h.adminRepo != nil {
		_ = h.adminRepo.InsertAdminLog(c.Context(), models.AdminLog{
			AdminID: adminID,
			Action:  "SWITCH_PAYMENT_OPERATING_MODE",
			Notes:   fmt.Sprintf("Payment operating mode changed to: %s", req.Mode),
		})
	}

	return response.OK(c, fiber.Map{
		"message":        fmt.Sprintf("Payment operating mode successfully set to %s", req.Mode),
		"operating_mode": req.Mode,
	})
}
