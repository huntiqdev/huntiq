package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/service"
	"github.com/your-org/used-tools-marketplace/pkg/response"
)

type UltraHandler struct {
	svc *service.UltraService
}

func NewUltraHandler(svc *service.UltraService) *UltraHandler {
	return &UltraHandler{svc: svc}
}

func (h *UltraHandler) ListWorkspaces(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	ws, err := h.svc.ListMyWorkspaces(c.Context(), uid)
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"workspaces": ws})
}

func (h *UltraHandler) CreateWorkspace(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	var body struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid body")
	}
	w, err := h.svc.CreateWorkspace(c.Context(), uid, body.Name, body.Slug, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.Created(c, w)
}

func (h *UltraHandler) AddDomain(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	var body struct {
		Domain string `json:"domain"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid body")
	}
	d, err := h.svc.AddCustomDomain(c.Context(), uid, wsID, body.Domain, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.Created(c, d)
}

func (h *UltraHandler) ListDomains(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	list, err := h.svc.ListCustomDomains(c.Context(), uid, wsID)
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"domains": list})
}

func (h *UltraHandler) VerifyDomain(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	domID, err := parseIDParam(c, "domainId")
	if err != nil {
		return err
	}
	d, err := h.svc.VerifyCustomDomain(c.Context(), uid, wsID, domID, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, d)
}

func (h *UltraHandler) AddStaff(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	var body struct {
		Phone       string   `json:"phone"`
		RoleName    string   `json:"role_name"`
		Permissions []string `json:"permissions"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid body")
	}
	m, err := h.svc.AddStaffMember(c.Context(), uid, wsID, body.Phone, body.RoleName, body.Permissions, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.Created(c, m)
}

func (h *UltraHandler) ListStaff(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	list, err := h.svc.ListStaff(c.Context(), uid, wsID)
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"staff": list})
}

func (h *UltraHandler) RevokeStaff(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	targetUID, err := parseIDParam(c, "userId")
	if err != nil {
		return err
	}
	if err := h.svc.RevokeStaff(c.Context(), uid, wsID, targetUID, c.IP()); err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"message": "staff member revoked"})
}

func (h *UltraHandler) CreateAPIKey(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	var body struct {
		Name   string   `json:"name"`
		Scopes []string `json:"scopes"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid body")
	}
	k, err := h.svc.CreateAPIKey(c.Context(), uid, wsID, body.Name, body.Scopes, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.Created(c, k)
}

func (h *UltraHandler) ListAPIKeys(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	keys, err := h.svc.ListAPIKeys(c.Context(), uid, wsID)
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"api_keys": keys})
}

func (h *UltraHandler) RevokeAPIKey(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	keyID, err := parseIDParam(c, "keyId")
	if err != nil {
		return err
	}
	if err := h.svc.RevokeAPIKey(c.Context(), uid, wsID, keyID, c.IP()); err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"message": "API key revoked"})
}

func (h *UltraHandler) CreateWebhook(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	var body struct {
		TargetURL string   `json:"target_url"`
		Secret    string   `json:"secret"`
		Events    []string `json:"events"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid body")
	}
	w, err := h.svc.CreateWebhook(c.Context(), uid, wsID, body.TargetURL, body.Secret, body.Events, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.Created(c, w)
}

func (h *UltraHandler) ListWebhooks(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	list, err := h.svc.ListWebhooks(c.Context(), uid, wsID)
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"webhooks": list})
}

func (h *UltraHandler) CreatePaymentRequest(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	var body struct {
		CustomerName  string  `json:"customer_name"`
		CustomerPhone string  `json:"customer_phone"`
		Amount        float64 `json:"amount"`
		Description   string  `json:"description"`
		ProviderCode  string  `json:"provider_code"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid body")
	}
	p, err := h.svc.CreatePaymentRequest(c.Context(), uid, wsID, body.CustomerName, body.CustomerPhone, body.Amount, body.Description, body.ProviderCode, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.Created(c, p)
}

func (h *UltraHandler) ListPaymentRequests(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	list, err := h.svc.ListPaymentRequests(c.Context(), uid, wsID)
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"payment_requests": list})
}

func (h *UltraHandler) CreateDeliveryIntegration(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	var body struct {
		ProviderName string                 `json:"provider_name"`
		ProviderType string                 `json:"provider_type"`
		WebhookURL   string                 `json:"webhook_url"`
		ConfigJSON   map[string]interface{} `json:"config_json"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid body")
	}
	d, err := h.svc.CreateDeliveryIntegration(c.Context(), uid, wsID, body.ProviderName, body.ProviderType, body.WebhookURL, body.ConfigJSON, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.Created(c, d)
}

func (h *UltraHandler) ListDeliveryIntegrations(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	list, err := h.svc.ListDeliveryIntegrations(c.Context(), uid, wsID)
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"delivery_integrations": list})
}

func (h *UltraHandler) CreateCRMCustomer(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	var body models.UltraCRMCustomer
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid body")
	}
	res, err := h.svc.CreateCRMCustomer(c.Context(), uid, wsID, &body, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.Created(c, res)
}

func (h *UltraHandler) ListCRMCustomers(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	list, err := h.svc.ListCRMCustomers(c.Context(), uid, wsID)
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"customers": list})
}

func (h *UltraHandler) CreateAutomation(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	var body models.UltraAutomationRule
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid body")
	}
	res, err := h.svc.CreateAutomationRule(c.Context(), uid, wsID, &body, c.IP())
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.Created(c, res)
}

func (h *UltraHandler) ListAutomations(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	list, err := h.svc.ListAutomationRules(c.Context(), uid, wsID)
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"automations": list})
}

func (h *UltraHandler) ListAuditLogs(c *fiber.Ctx) error {
	uid, err := mustUserID(c)
	if err != nil {
		return err
	}
	wsID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	logs, err := h.svc.ListAuditLogs(c.Context(), uid, wsID, limit)
	if err != nil {
		return writeDomainErr(c, err)
	}
	return response.OK(c, fiber.Map{"audit_logs": logs})
}
