package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/internal/service"
	"github.com/your-org/used-tools-marketplace/pkg/response"
)

type IdentityHandler struct {
	svc     *service.IdentityService
	nidpSvc *service.NIDPService
	entRepo *repository.EntitlementRepo
}

func NewIdentityHandler(svc *service.IdentityService) *IdentityHandler {
	return &IdentityHandler{svc: svc}
}

func (h *IdentityHandler) WithNIDP(nidpSvc *service.NIDPService, entRepo *repository.EntitlementRepo) *IdentityHandler {
	h.nidpSvc = nidpSvc
	h.entRepo = entRepo
	return h
}

// POST /api/identity/verify
// Collects National ID (FIN) + consent ONLY. Legal name cannot be manually submitted; it is retrieved from verified provider payloads.
func (h *IdentityHandler) VerifyIdentity(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}

	var body struct {
		FIN            string `json:"fin"`
		CredentialType string `json:"credential_type"`
		TargetTier     string `json:"target_tier"`
		ConsentGiven   bool   `json:"consent_given"`
		FullName       string `json:"full_legal_name"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if strings.TrimSpace(body.FIN) == "" {
		return response.BadRequest(c, "national identity credential (FIN) is required")
	}
	if !body.ConsentGiven {
		return response.BadRequest(c, "explicit consent to national identity verification is required")
	}
	if strings.TrimSpace(body.FullName) != "" {
		return response.BadRequest(c, "manual full_legal_name input is not permitted; legal name is retrieved strictly from the official National ID provider")
	}

	if h.nidpSvc != nil {
		res, err := h.nidpSvc.InitiateIdentityVerification(c.Context(), service.InitiateIdentityRequest{
			UserID:         userID,
			FIN:            body.FIN,
			CredentialType: body.CredentialType,
			TargetTier:     body.TargetTier,
			ConsentGiven:   body.ConsentGiven,
			ActorIP:        c.IP(),
		})
		if err != nil {
			return writeDomainErr(c, err)
		}
		if res.ProviderStatus == "unavailable" {
			return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
				"success":         true,
				"provider_status": res.ProviderStatus,
				"session":         res.Session,
				"message":         res.Message,
			})
		}
		return response.OK(c, fiber.Map{
			"success":         true,
			"provider_status": res.ProviderStatus,
			"session":         res.Session,
			"redirect_url":    res.RedirectURL,
			"message":         res.Message,
		})
	}

	req := &service.FaydaVerificationRequest{
		UserID:       userID,
		FIN:          body.FIN,
		ConsentGiven: body.ConsentGiven,
	}

	verification, err := h.svc.ProcessIndividualIdentityVerification(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
			"success":         true,
			"provider_status": "unavailable",
			"verification":    verification,
			"message":         err.Error(),
		})
	}

	return response.OK(c, fiber.Map{
		"verification": verification,
		"message":      "identity verification initiated",
	})
}

// GET /api/identity/status
func (h *IdentityHandler) GetMyIdentityStatus(c *fiber.Ctx) error {
	userID, err := mustUserID(c)
	if err != nil {
		return err
	}

	record, err := h.svc.GetUserIdentityVerification(c.Context(), userID)
	if err != nil {
		return response.InternalError(c, err)
	}

	track := c.Query("track", "seller")
	targetTier := c.Query("target_tier", "gold")
	kycReq, _ := h.svc.GetUpgradeKYCRequirements(c.Context(), userID, track, targetTier)
	premiumCarryOverReq, _ := h.svc.GetUpgradeKYCRequirements(c.Context(), userID, track, "premium")

	payload := fiber.Map{
		"status":                     "unverified",
		"identity_verified":          false,
		"can_carry_over_for_premium": premiumCarryOverReq != nil && premiumCarryOverReq.CanCarryOverNationalID,
	}
	if h.entRepo != nil {
		if snap, sErr := h.entRepo.GetUserSnapshot(c.Context(), userID); sErr == nil && snap != nil {
			payload["display_name"] = snap.DisplayName
			payload["legal_name"] = snap.LegalName
			payload["legal_name_verified_at"] = snap.LegalNameVerifiedAt
			payload["identity_verification_status"] = snap.IdentityVerificationStatus
			payload["identity_provider_reference"] = snap.IdentityProviderReference
			payload["membership_tier"] = snap.MembershipTier
			payload["show_membership_badge"] = snap.ShowMembershipBadge
			payload["status"] = snap.IdentityVerificationStatus
			payload["identity_verified"] = (snap.IdentityVerificationStatus == "verified")
			if snap.LegalName != nil && *snap.LegalName != "" {
				payload["full_legal_name"] = *snap.LegalName
			}
		}
	}
	if h.nidpSvc != nil {
		if latest, lErr := h.nidpSvc.GetLatestSession(c.Context(), userID); lErr == nil && latest != nil {
			payload["latest_session"] = latest
		}
		if recon, rErr := h.nidpSvc.GetActiveReconciliation(c.Context(), userID); rErr == nil && recon != nil {
			payload["reconciliation_session"] = recon
		}
	}
	if kycReq != nil {
		payload["account_phone"] = kycReq.AccountPhone
		payload["integrated_phone_verified"] = kycReq.HasIntegratedPhoneVerified
		payload["integrated_verified_phone"] = kycReq.IntegratedVerifiedPhone
		payload["current_tier"] = kycReq.CurrentTier
		if kycReq.FullLegalName != "" {
			payload["full_legal_name"] = kycReq.FullLegalName
		}
	}

	if record != nil && record.ProviderCode != "fayda_dev_mock" {
		if verifiedNow, _ := payload["identity_verified"].(bool); !verifiedNow {
			payload["status"] = record.Status
			payload["identity_verified"] = record.Status == "verified"
			payload["full_legal_name"] = record.FullLegalName
		}
		payload["id_masked"] = record.IDMasked
		payload["provider_code"] = record.ProviderCode
		payload["auth_reference"] = record.AuthReference
		payload["phone_matched"] = record.PhoneMatched
		payload["verified_at"] = record.VerifiedAt
	}

	return response.OK(c, payload)
}

// GET /api/admin/identity/pending
func (h *IdentityHandler) AdminListPending(c *fiber.Ctx) error {
	page, limit := parsePagination(c, 50, 100)
	offset := (page - 1) * limit

	list, total, err := h.svc.ListPendingVerifications(c.Context(), limit, offset)
	if err != nil {
		return response.InternalError(c, err)
	}

	return response.OK(c, fiber.Map{
		"verifications": list,
		"total":         total,
	})
}

// PUT /api/admin/identity/:id/resolve
func (h *IdentityHandler) AdminResolveException(c *fiber.Ctx) error {
	adminID, err := mustUserID(c)
	if err != nil {
		return err
	}

	id, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}

	var body struct {
		Status string `json:"status"` // verified or rejected
		Reason string `json:"reason"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if err := h.svc.ResolveException(c.Context(), int64(id), body.Status, adminID, body.Reason); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.OK(c, fiber.Map{
		"message": "identity verification exception resolved successfully",
	})
}
