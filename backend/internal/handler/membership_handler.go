package handlers

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/internal/service"
	"github.com/your-org/used-tools-marketplace/pkg/constants"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
	"github.com/your-org/used-tools-marketplace/pkg/response"
)

type MembershipHandler struct {
	entSvc  *service.EntitlementService
	entRepo *repository.EntitlementRepo
	memSvc  *service.MembershipService
	memRepo *repository.MembershipRepo
	nidpSvc *service.NIDPService
	nidpRepo *repository.NIDPRepo
	userRepo *repository.UserRepo
	sellerRepo *repository.SellerRepoExport
}

func NewMembershipHandler(
	entSvc *service.EntitlementService,
	entRepo *repository.EntitlementRepo,
	memSvc *service.MembershipService,
	memRepo *repository.MembershipRepo,
	nidpSvc *service.NIDPService,
	nidpRepo *repository.NIDPRepo,
	userRepo *repository.UserRepo,
	sellerRepo *repository.SellerRepoExport,
) *MembershipHandler {
	return &MembershipHandler{
		entSvc:     entSvc,
		entRepo:    entRepo,
		memSvc:     memSvc,
		memRepo:    memRepo,
		nidpSvc:    nidpSvc,
		nidpRepo:   nidpRepo,
		userRepo:   userRepo,
		sellerRepo: sellerRepo,
	}
}

func writeDomainErr(c *fiber.Ctx, err error) error {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		return c.Status(appErr.HTTPStatus).JSON(fiber.Map{
			"success": false,
			"error":   appErr.Message,
			"code":    appErr.Code,
			"context": appErr.Context,
		})
	}
	return response.BadRequest(c, err.Error())
}

// GET /api/membership/plans
func (h *MembershipHandler) ListPlans(c *fiber.Ctx) error {
	plans, err := h.entSvc.GetPlansCatalog(c.Context())
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OK(c, fiber.Map{
		"plans":             plans,
		"progressive_order": constants.ProgressiveOrder,
	})
}

// GET /api/entitlements/me
func (h *MembershipHandler) GetMyEntitlements(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	ent, err := h.entSvc.GetUserEntitlements(c.Context(), userID)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OK(c, ent)
}

// PUT /api/profile/display-name
// Allows users (including NORMAL accounts) to change their public display_name.
// Strictly rejects or ignores any attempt to modify verified legal_name.
func (h *MembershipHandler) UpdateDisplayName(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var body struct {
		DisplayName string  `json:"display_name"`
		LegalName   *string `json:"legal_name,omitempty"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid JSON payload")
	}
	if body.LegalName != nil && strings.TrimSpace(*body.LegalName) != "" {
		return response.Forbidden(c, "legal_name is immutable and can only be populated from a verified official National ID response")
	}
	dn := strings.TrimSpace(body.DisplayName)
	if len(dn) < 2 || len(dn) > 100 {
		return response.BadRequest(c, "display_name must be between 2 and 100 characters")
	}
	if err := h.userRepo.UpdateDisplayName(c.Context(), userID, dn); err != nil {
		return response.InternalError(c, err)
	}
	ent, _ := h.entSvc.GetUserEntitlements(c.Context(), userID)
	return response.OK(c, fiber.Map{
		"message":      "display name updated",
		"display_name": dn,
		"entitlements": ent,
	})
}

// PUT /api/membership/badge-visibility
func (h *MembershipHandler) SetBadgeVisibility(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var body struct {
		ShowMembershipBadge *bool `json:"show_membership_badge"`
		Visible             *bool `json:"visible"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid JSON payload")
	}
	val := body.ShowMembershipBadge
	if val == nil {
		val = body.Visible
	}
	if val == nil {
		return response.BadRequest(c, "show_membership_badge boolean is required")
	}
	ent, err := h.entSvc.GetUserEntitlements(c.Context(), userID)
	if err != nil {
		return response.InternalError(c, err)
	}
	if ent.MembershipTier == constants.TierNormal && !*val {
		return response.Forbidden(c, "badge visibility control is available for Gold, Premium, and ULTRA members")
	}
	if err := h.entRepo.SetBadgeVisibility(c.Context(), userID, *val); err != nil {
		return response.InternalError(c, err)
	}
	updated, _ := h.entSvc.GetUserEntitlements(c.Context(), userID)
	return response.OK(c, fiber.Map{
		"message":               "membership badge visibility updated without affecting your tier privileges",
		"show_membership_badge": *val,
		"entitlements":          updated,
	})
}

// POST /api/membership/upgrades
func (h *MembershipHandler) InitiateUpgrade(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var body struct {
		TargetTier     string `json:"target_tier"`
		ProviderCode   string `json:"provider_code"`
		DurationDays   int    `json:"duration_days"`
		PayerPhone     string `json:"payer_phone"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if body.IdempotencyKey == "" {
		body.IdempotencyKey = c.Get("Idempotency-Key")
	}
	res, err := h.memSvc.InitiateUpgrade(c.Context(), service.InitiateUpgradeRequest{
		UserID:         userID,
		TargetTier:     body.TargetTier,
		ProviderCode:   body.ProviderCode,
		DurationDays:   body.DurationDays,
		PayerPhone:     body.PayerPhone,
		IdempotencyKey: body.IdempotencyKey,
		ClientIP:       c.IP(),
	})
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.Created(c, res)
}

// GET /api/membership/upgrades
func (h *MembershipHandler) ListMyUpgrades(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	list, err := h.memRepo.ListUserUpgrades(c.Context(), userID)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OK(c, fiber.Map{"upgrades": list})
}

// POST /api/membership/upgrades/:uid/cancel
func (h *MembershipHandler) CancelUpgrade(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	uid := c.Params("uid")
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.BodyParser(&body)
	upg, err := h.memSvc.CancelUpgrade(c.Context(), userID, uid, body.Reason)
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"upgrade": upg})
}

// POST /api/identity/callback (cryptographically signed official NIDP webhook)
func (h *MembershipHandler) NIDPCallback(c *fiber.Ctx) error {
	sig := c.Get("X-NIDP-Signature")
	if sig == "" {
		sig = c.Get("X-Signature")
	}
	res, err := h.nidpSvc.ProcessVerifiedCallback(c.Context(), c.Body(), sig, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, res)
}

// POST /api/identity/otp/verify
func (h *MembershipHandler) VerifyNationalIDOTP(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var body struct {
		IdentitySessionUID string `json:"identity_session_uid"`
		OTPSessionUID      string `json:"otp_session_uid"`
		Code               string `json:"code"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	sess, err := h.nidpSvc.VerifyNationalIDOTP(c.Context(), userID, body.IdentitySessionUID, body.OTPSessionUID, body.Code, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"session": sess, "message": "National ID verified via official provider OTP"})
}

// POST /api/identity/reconciliation/verify
func (h *MembershipHandler) VerifyPhoneReconciliation(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var body struct {
		ReconciliationUID string `json:"reconciliation_uid"`
		OldPhoneOTP       string `json:"old_phone_otp"`
		ProviderOTP       string `json:"provider_otp"`
		OTPSessionUID     string `json:"otp_session_uid"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	rec, err := h.nidpSvc.VerifyReconciliationStep(c.Context(), userID, body.ReconciliationUID, body.OldPhoneOTP, body.ProviderOTP, body.OTPSessionUID, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"reconciliation": rec})
}

// Admin Membership & Identity Governance endpoints
func (h *MembershipHandler) AdminListPlans(c *fiber.Ctx) error {
	plans, err := h.entRepo.ListPlans(c.Context(), false)
	if err != nil {
		return response.InternalError(c, err)
	}
	ents, err := h.entRepo.ListEntitlements(c.Context(), "")
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OK(c, fiber.Map{"plans": plans, "entitlements": ents})
}

func (h *MembershipHandler) AdminUpdatePlan(c *fiber.Ctx) error {
	adminID, _ := mustUserID(c)
	tier := strings.ToLower(strings.TrimSpace(c.Params("tier")))
	if !constants.IsTierValid(tier) {
		return response.BadRequest(c, "invalid tier code")
	}
	var body struct {
		DisplayName           *string  `json:"display_name"`
		Description           *string  `json:"description"`
		MonthlyPriceETB       *float64 `json:"monthly_price_etb"`
		YearlyPriceETB        *float64 `json:"yearly_price_etb"`
		RequiresNationalID    *bool    `json:"requires_national_id"`
		RequiresNationalIDOTP *bool    `json:"requires_national_id_otp"`
		IsActive              *bool    `json:"is_active"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := h.entRepo.UpdatePlan(c.Context(), tier, body.DisplayName, body.Description, body.MonthlyPriceETB, body.YearlyPriceETB, body.RequiresNationalID, body.RequiresNationalIDOTP, body.IsActive); err != nil {
		return response.InternalError(c, err)
	}
	if body.MonthlyPriceETB != nil {
		h.entRepo.SyncPlanPriceSetting(c.Context(), tier, *body.MonthlyPriceETB, adminID)
	}
	h.entSvc.InvalidateCache()
	return response.OK(c, fiber.Map{"message": "membership plan updated"})
}

func (h *MembershipHandler) AdminUpsertEntitlement(c *fiber.Ctx) error {
	adminID, _ := mustUserID(c)
	var body struct {
		TierCode     string   `json:"tier_code"`
		FeatureKey   string   `json:"feature_key"`
		BoolValue    *bool    `json:"bool_value"`
		IntValue     *int     `json:"int_value"`
		NumericValue *float64 `json:"numeric_value"`
		TextValue    *string  `json:"text_value"`
		Description  string   `json:"description"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if !constants.IsTierValid(strings.ToLower(strings.TrimSpace(body.TierCode))) || strings.TrimSpace(body.FeatureKey) == "" {
		return response.BadRequest(c, "valid tier_code and feature_key are required")
	}
	if err := h.entRepo.UpsertEntitlement(c.Context(), body.TierCode, body.FeatureKey, body.BoolValue, body.IntValue, body.NumericValue, body.TextValue, body.Description, adminID); err != nil {
		return response.InternalError(c, err)
	}
	h.entSvc.InvalidateCache()
	return response.OK(c, fiber.Map{"message": "entitlement updated"})
}

func (h *MembershipHandler) AdminListUpgrades(c *fiber.Ctx) error {
	status := c.Query("status", "all")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "30"))
	items, total, err := h.memRepo.ListAdminUpgrades(c.Context(), status, page, limit)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OK(c, fiber.Map{"upgrades": items, "total": total, "page": page, "limit": limit})
}

func (h *MembershipHandler) AdminListIdentitySessions(c *fiber.Ctx) error {
	status := c.Query("status", "all")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "30"))
	items, total, err := h.nidpRepo.ListIdentitySessionsAdmin(c.Context(), status, page, limit)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OK(c, fiber.Map{"sessions": items, "total": total, "page": page, "limit": limit})
}

func (h *MembershipHandler) AdminSetAccountStatus(c *fiber.Ctx) error {
	targetID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	var body struct {
		IsActive bool   `json:"is_active"`
		Reason   string `json:"reason"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := h.entRepo.SetUserAccountStatus(c.Context(), targetID, body.IsActive, body.Reason); err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.OK(c, fiber.Map{"message": "account status updated", "user_id": targetID, "is_active": body.IsActive})
}
