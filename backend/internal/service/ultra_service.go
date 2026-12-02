package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/internal/security"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
)

var domainRegex = regexp.MustCompile(`^([a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,24}$`)

type UltraService struct {
	repo           *repository.UltraRepo
	entitlementSvc *EntitlementService
	baseCNAME      string
}

func NewUltraService(repo *repository.UltraRepo, entSvc *EntitlementService, baseCNAME string) *UltraService {
	if baseCNAME == "" {
		baseCNAME = "domains.huntiq.et"
	}
	return &UltraService{
		repo:           repo,
		entitlementSvc: entSvc,
		baseCNAME:      baseCNAME,
	}
}

func (s *UltraService) ensureUltra(ctx context.Context, userID int) error {
	return s.entitlementSvc.RequireFeature(ctx, userID, "ultra_workspace_enabled", "ultra")
}

func (s *UltraService) ensureWorkspacePerm(ctx context.Context, workspaceID, userID int, requiredPerm string) error {
	allowed, _, err := s.repo.CanUserAccessWorkspace(ctx, workspaceID, userID, requiredPerm)
	if err != nil {
		return apperrors.NotFound("workspace")
	}
	if !allowed {
		return apperrors.PermDenied()
	}
	return nil
}

func (s *UltraService) CreateWorkspace(ctx context.Context, ownerUserID int, name, slug, actorIP string) (*models.UltraWorkspace, error) {
	if err := s.ensureUltra(ctx, ownerUserID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) == "" {
		return nil, apperrors.ValRequired("name")
	}
	cleanSlug := strings.ToLower(strings.TrimSpace(slug))
	if cleanSlug == "" {
		cleanSlug = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(name)), " ", "-")
	}
	tok, _ := security.RandomHexToken(8)
	w := &models.UltraWorkspace{
		WorkspaceUID: "WS-" + strings.ToUpper(tok),
		OwnerUserID:  ownerUserID,
		Name:         strings.TrimSpace(name),
		Slug:         cleanSlug + "-" + tok[:6],
		BrandingJSON: map[string]interface{}{},
		SettingsJSON: map[string]interface{}{},
	}
	if err := s.repo.CreateWorkspace(ctx, w); err != nil {
		return nil, err
	}
	s.repo.LogAudit(ctx, w.ID, &ownerUserID, "WORKSPACE_CREATED", "workspace", w.WorkspaceUID, map[string]interface{}{"name": w.Name}, actorIP)
	return w, nil
}

func (s *UltraService) ListMyWorkspaces(ctx context.Context, userID int) ([]models.UltraWorkspace, error) {
	return s.repo.ListUserWorkspaces(ctx, userID)
}

func (s *UltraService) AddCustomDomain(ctx context.Context, userID, workspaceID int, domainName, actorIP string) (*models.UltraCustomDomain, error) {
	if err := s.ensureUltra(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "domains:manage"); err != nil {
		return nil, err
	}
	dom := strings.ToLower(strings.TrimSpace(domainName))
	if !domainRegex.MatchString(dom) {
		return nil, errors.New("invalid domain hostname format (expected example.com or shop.example.com)")
	}
	tok, _ := security.RandomHexToken(16)
	d := &models.UltraCustomDomain{
		WorkspaceID:       workspaceID,
		Domain:            dom,
		VerificationToken: "huntiq-verify=" + tok,
		TXTRecordHost:     "_huntiq-verify." + dom,
		CNAMETarget:       s.baseCNAME,
	}
	if err := s.repo.AddCustomDomain(ctx, d); err != nil {
		return nil, err
	}
	s.repo.LogAudit(ctx, workspaceID, &userID, "DOMAIN_ADDED", "custom_domain", dom, map[string]interface{}{"txt_host": d.TXTRecordHost}, actorIP)
	return d, nil
}

// VerifyCustomDomain performs live DNS TXT/CNAME inspection and sets honest lifecycle state
// (DNS_PENDING if DNS records do not match; TLS_PENDING when ownership verified but automated TLS certificate edge is not yet active).
func (s *UltraService) VerifyCustomDomain(ctx context.Context, userID, workspaceID, domainID int, actorIP string) (*models.UltraCustomDomain, error) {
	if err := s.ensureUltra(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "domains:manage"); err != nil {
		return nil, err
	}
	d, err := s.repo.GetCustomDomain(ctx, workspaceID, domainID)
	if err != nil {
		return nil, apperrors.NotFound("custom domain")
	}

	lookupCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	txtMatched := false
	txts, txtErr := net.DefaultResolver.LookupTXT(lookupCtx, d.TXTRecordHost)
	if txtErr == nil {
		for _, rec := range txts {
			if strings.Contains(rec, d.VerificationToken) {
				txtMatched = true
				break
			}
		}
	}

	cnameMatched := false
	if cname, cErr := net.DefaultResolver.LookupCNAME(lookupCtx, d.Domain); cErr == nil {
		if strings.EqualFold(strings.TrimSuffix(cname, "."), strings.TrimSuffix(d.CNAMETarget, ".")) {
			cnameMatched = true
		}
	}

	if !txtMatched {
		reason := fmt.Sprintf("TXT verification record (%s -> %s) not detected in public DNS yet", d.TXTRecordHost, d.VerificationToken)
		_ = s.repo.UpdateCustomDomainVerification(ctx, d.ID, false, "DNS_PENDING", "NOT_PROVISIONED", "DNS_PENDING", reason)
	} else if !cnameMatched {
		reason := fmt.Sprintf("TXT ownership verified, but CNAME (%s -> %s) is still pending in DNS", d.Domain, d.CNAMETarget)
		_ = s.repo.UpdateCustomDomainVerification(ctx, d.ID, true, "DNS_CNAME_PENDING", "NOT_PROVISIONED", "OWNERSHIP_VERIFIED", reason)
	} else {
		reason := "DNS ownership and CNAME verified; automated TLS provisioning awaits infrastructure ACME/reverse-proxy integration"
		_ = s.repo.UpdateCustomDomainVerification(ctx, d.ID, true, "VERIFIED", "TLS_PENDING", "TLS_PENDING", reason)
	}

	s.repo.LogAudit(ctx, workspaceID, &userID, "DOMAIN_DNS_CHECKED", "custom_domain", d.Domain, map[string]interface{}{
		"txt_matched": txtMatched, "cname_matched": cnameMatched,
	}, actorIP)
	return s.repo.GetCustomDomain(ctx, workspaceID, domainID)
}

func (s *UltraService) ListCustomDomains(ctx context.Context, userID, workspaceID int) ([]models.UltraCustomDomain, error) {
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, ""); err != nil {
		return nil, err
	}
	return s.repo.ListCustomDomains(ctx, workspaceID)
}

func (s *UltraService) AddStaffMember(ctx context.Context, userID, workspaceID int, phone, roleName string, permissions []string, actorIP string) (*models.UltraStaffMember, error) {
	if err := s.ensureUltra(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "staff:manage"); err != nil {
		return nil, err
	}
	count, _ := s.repo.CountStaff(ctx, workspaceID)
	limit := s.entitlementSvc.GetIntLimitForTier(ctx, "ultra", "ultra_staff_accounts_limit", 25)
	if count >= limit {
		return nil, fmt.Errorf("staff account quota reached (%d)", limit)
	}
	staffUserID, err := s.repo.FindUserByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}
	if roleName == "" {
		roleName = "operator"
	}
	m := &models.UltraStaffMember{
		WorkspaceID: workspaceID,
		UserID:      staffUserID,
		RoleName:    roleName,
		Permissions: permissions,
		InvitedBy:   &userID,
	}
	if err := s.repo.UpsertStaffMember(ctx, m); err != nil {
		return nil, err
	}
	s.repo.LogAudit(ctx, workspaceID, &userID, "STAFF_ADDED", "staff", fmt.Sprintf("%d", staffUserID), map[string]interface{}{"role": roleName, "permissions": permissions}, actorIP)
	return m, nil
}

func (s *UltraService) ListStaff(ctx context.Context, userID, workspaceID int) ([]models.UltraStaffMember, error) {
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "staff:read"); err != nil {
		return nil, err
	}
	return s.repo.ListStaffMembers(ctx, workspaceID)
}

func (s *UltraService) RevokeStaff(ctx context.Context, userID, workspaceID, targetUserID int, actorIP string) error {
	if err := s.ensureUltra(ctx, userID); err != nil {
		return err
	}
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "staff:manage"); err != nil {
		return err
	}
	if err := s.repo.RevokeStaffMember(ctx, workspaceID, targetUserID); err != nil {
		return err
	}
	s.repo.LogAudit(ctx, workspaceID, &userID, "STAFF_REVOKED", "staff", fmt.Sprintf("%d", targetUserID), nil, actorIP)
	return nil
}

func (s *UltraService) CreateAPIKey(ctx context.Context, userID, workspaceID int, name string, scopes []string, actorIP string) (*models.UltraAPIKey, error) {
	if err := s.ensureUltra(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "api_keys:manage"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) == "" {
		return nil, apperrors.ValRequired("name")
	}
	count, _ := s.repo.CountAPIKeys(ctx, workspaceID)
	limit := s.entitlementSvc.GetIntLimitForTier(ctx, "ultra", "ultra_api_keys_limit", 10)
	if count >= limit {
		return nil, fmt.Errorf("API key quota reached (%d)", limit)
	}
	secretHex, err := security.RandomHexToken(24)
	if err != nil {
		return nil, err
	}
	plainKey := "hq_live_" + secretHex
	prefix := plainKey[:16]
	sum := sha256.Sum256([]byte(plainKey))
	keyHash := hex.EncodeToString(sum[:])

	k := &models.UltraAPIKey{
		WorkspaceID: workspaceID,
		Name:        strings.TrimSpace(name),
		KeyPrefix:   prefix,
		Scopes:      scopes,
		CreatedBy:   &userID,
		PlainKey:    plainKey,
	}
	if err := s.repo.CreateAPIKey(ctx, k, keyHash); err != nil {
		return nil, err
	}
	s.repo.LogAudit(ctx, workspaceID, &userID, "API_KEY_CREATED", "api_key", prefix, map[string]interface{}{"name": k.Name}, actorIP)
	return k, nil
}

func (s *UltraService) ListAPIKeys(ctx context.Context, userID, workspaceID int) ([]models.UltraAPIKey, error) {
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "api_keys:read"); err != nil {
		return nil, err
	}
	return s.repo.ListAPIKeys(ctx, workspaceID)
}

func (s *UltraService) RevokeAPIKey(ctx context.Context, userID, workspaceID, keyID int, actorIP string) error {
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "api_keys:manage"); err != nil {
		return err
	}
	if err := s.repo.RevokeAPIKey(ctx, workspaceID, keyID); err != nil {
		return err
	}
	s.repo.LogAudit(ctx, workspaceID, &userID, "API_KEY_REVOKED", "api_key", fmt.Sprintf("%d", keyID), nil, actorIP)
	return nil
}

func (s *UltraService) CreateWebhook(ctx context.Context, userID, workspaceID int, targetURL, secret string, events []string, actorIP string) (*models.UltraWebhook, error) {
	if err := s.ensureUltra(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "webhooks:manage"); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(targetURL, "https://") && !strings.HasPrefix(targetURL, "http://localhost") {
		return nil, errors.New("webhook target_url must use https://")
	}
	if secret == "" {
		secret, _ = security.RandomHexToken(16)
	}
	sum := sha256.Sum256([]byte(secret))
	w := &models.UltraWebhook{WorkspaceID: workspaceID, TargetURL: targetURL, Events: events}
	if err := s.repo.CreateWebhook(ctx, w, hex.EncodeToString(sum[:])); err != nil {
		return nil, err
	}
	s.repo.LogAudit(ctx, workspaceID, &userID, "WEBHOOK_CREATED", "webhook", fmt.Sprintf("%d", w.ID), map[string]interface{}{"target_url": targetURL}, actorIP)
	return w, nil
}

func (s *UltraService) ListWebhooks(ctx context.Context, userID, workspaceID int) ([]models.UltraWebhook, error) {
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "webhooks:read"); err != nil {
		return nil, err
	}
	return s.repo.ListWebhooks(ctx, workspaceID)
}

func (s *UltraService) CreatePaymentRequest(ctx context.Context, userID, workspaceID int, customerName, customerPhone string, amount float64, desc, providerCode, actorIP string) (*models.UltraPaymentRequest, error) {
	if err := s.ensureUltra(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "payments:manage"); err != nil {
		return nil, err
	}
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}
	if providerCode == "" {
		providerCode = "unconfigured"
	}
	tok, _ := security.RandomHexToken(10)
	p := &models.UltraPaymentRequest{
		RequestUID:    "UPR-" + strings.ToUpper(tok),
		WorkspaceID:   workspaceID,
		CustomerName:  customerName,
		CustomerPhone: customerPhone,
		Amount:        amount,
		Currency:      "ETB",
		Description:   desc,
		ProviderCode:  providerCode,
		Status:        "PENDING_PROVIDER_CONFIG",
		FailureReason: "Workspace merchant payment credentials not yet configured; request saved honestly without fake payment execution.",
		CreatedBy:     &userID,
	}
	if err := s.repo.CreatePaymentRequest(ctx, p); err != nil {
		return nil, err
	}
	s.repo.LogAudit(ctx, workspaceID, &userID, "PAYMENT_REQUEST_CREATED", "payment_request", p.RequestUID, map[string]interface{}{"amount": amount, "status": p.Status}, actorIP)
	return p, nil
}

func (s *UltraService) ListPaymentRequests(ctx context.Context, userID, workspaceID int) ([]models.UltraPaymentRequest, error) {
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "payments:read"); err != nil {
		return nil, err
	}
	return s.repo.ListPaymentRequests(ctx, workspaceID)
}

func (s *UltraService) CreateDeliveryIntegration(ctx context.Context, userID, workspaceID int, name, pType, webhookURL string, cfgMap map[string]interface{}, actorIP string) (*models.UltraDeliveryIntegration, error) {
	if err := s.ensureUltra(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "delivery:manage"); err != nil {
		return nil, err
	}
	d := &models.UltraDeliveryIntegration{
		WorkspaceID:  workspaceID,
		ProviderName: name,
		ProviderType: pType,
		WebhookURL:   webhookURL,
		Status:       "CONFIG_REQUIRED",
		ConfigJSON:   cfgMap,
	}
	if err := s.repo.CreateDeliveryIntegration(ctx, d); err != nil {
		return nil, err
	}
	s.repo.LogAudit(ctx, workspaceID, &userID, "DELIVERY_INTEGRATION_ADDED", "delivery", name, nil, actorIP)
	return d, nil
}

func (s *UltraService) ListDeliveryIntegrations(ctx context.Context, userID, workspaceID int) ([]models.UltraDeliveryIntegration, error) {
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "delivery:read"); err != nil {
		return nil, err
	}
	return s.repo.ListDeliveryIntegrations(ctx, workspaceID)
}

func (s *UltraService) CreateCRMCustomer(ctx context.Context, userID, workspaceID int, c *models.UltraCRMCustomer, actorIP string) (*models.UltraCRMCustomer, error) {
	if err := s.ensureUltra(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "crm:manage"); err != nil {
		return nil, err
	}
	c.WorkspaceID = workspaceID
	c.CreatedBy = &userID
	if err := s.repo.CreateCRMCustomer(ctx, c); err != nil {
		return nil, err
	}
	s.repo.LogAudit(ctx, workspaceID, &userID, "CRM_CUSTOMER_CREATED", "crm_customer", fmt.Sprintf("%d", c.ID), map[string]interface{}{"segment": c.Segment}, actorIP)
	return c, nil
}

func (s *UltraService) ListCRMCustomers(ctx context.Context, userID, workspaceID int) ([]models.UltraCRMCustomer, error) {
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "crm:read"); err != nil {
		return nil, err
	}
	return s.repo.ListCRMCustomers(ctx, workspaceID)
}

func (s *UltraService) CreateAutomationRule(ctx context.Context, userID, workspaceID int, a *models.UltraAutomationRule, actorIP string) (*models.UltraAutomationRule, error) {
	if err := s.ensureUltra(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "automations:manage"); err != nil {
		return nil, err
	}
	a.WorkspaceID = workspaceID
	if err := s.repo.CreateAutomationRule(ctx, a); err != nil {
		return nil, err
	}
	s.repo.LogAudit(ctx, workspaceID, &userID, "AUTOMATION_CREATED", "automation_rule", fmt.Sprintf("%d", a.ID), map[string]interface{}{"trigger": a.TriggerEvent}, actorIP)
	return a, nil
}

func (s *UltraService) ListAutomationRules(ctx context.Context, userID, workspaceID int) ([]models.UltraAutomationRule, error) {
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "automations:read"); err != nil {
		return nil, err
	}
	return s.repo.ListAutomationRules(ctx, workspaceID)
}

func (s *UltraService) ListAuditLogs(ctx context.Context, userID, workspaceID, limit int) ([]models.UltraAuditLog, error) {
	if err := s.ensureWorkspacePerm(ctx, workspaceID, userID, "audit:read"); err != nil {
		return nil, err
	}
	return s.repo.ListAuditLogs(ctx, workspaceID, limit)
}
