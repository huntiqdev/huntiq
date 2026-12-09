package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

// UltraRepo inherits BaseRepo and manages ULTRA enterprise workspaces (unified in `organizations` &
// `organization_members`), optional modular resources (`ultra_resources`), and ULTRA audit trail (`audit_logs`).
type UltraRepo struct {
	BaseRepo
}

func NewUltraRepo(db *pgxpool.Pool) *UltraRepo {
	return &UltraRepo{BaseRepo: NewBaseRepo(db)}
}

func (r *MembershipRepo) TransitionUpgradeStateByOrder(ctx context.Context, orderID, newStatus, reason string) (int, error) {
	var uid string
	var userID int
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(tx_uid, ''), user_id
		FROM transactions
		WHERE tx_scope = 'upgrade' AND payment_order_id = $1
		LIMIT 1`, orderID).Scan(&uid, &userID)
	if err != nil {
		return 0, err
	}
	if uid != "" {
		_, err = r.TransitionUpgradeState(ctx, uid, userID, newStatus, reason)
	}
	return userID, err
}

// CanUserAccessWorkspace verifies whether userID is the organization/workspace owner or active member.
func (r *UltraRepo) CanUserAccessWorkspace(ctx context.Context, workspaceID, userID int, requiredPerm string) (bool, string, error) {
	var ownerID *int
	var status string
	if err := r.db.QueryRow(ctx, `SELECT owner_user_id, workspace_status FROM organizations WHERE id = $1`, workspaceID).Scan(&ownerID, &status); err != nil {
		return false, "", err
	}
	if status != "active" {
		return false, "suspended", nil
	}
	if ownerID != nil && *ownerID == userID {
		return true, "owner", nil
	}
	var permsBytes []byte
	var roleName, staffStatus string
	err := r.db.QueryRow(ctx, `
		SELECT org_role, permissions, status
		FROM organization_members
		WHERE organization_id = $1 AND user_id = $2`, workspaceID, userID).Scan(&roleName, &permsBytes, &staffStatus)
	if err != nil || staffStatus != "active" {
		return false, "", nil
	}
	if requiredPerm == "" || roleName == "admin" || roleName == "owner" {
		return true, roleName, nil
	}
	var perms []string
	_ = json.Unmarshal(permsBytes, &perms)
	for _, p := range perms {
		if p == requiredPerm || p == "*" {
			return true, roleName, nil
		}
	}
	return false, roleName, nil
}

func (r *UltraRepo) CreateWorkspace(ctx context.Context, w *models.UltraWorkspace) error {
	brandRaw := MarshalJSONB(w.BrandingJSON)
	setRaw := MarshalJSONB(w.SettingsJSON)
	if w.OrganizationID != nil && *w.OrganizationID > 0 {
		err := r.db.QueryRow(ctx, `
			UPDATE organizations
			SET workspace_uid = $1, owner_user_id = $2, slug = $3, workspace_status = 'active',
			    branding_json = $4, settings_json = $5, updated_at = NOW()
			WHERE id = $6
			RETURNING id, workspace_status, created_at, updated_at`,
			w.WorkspaceUID, w.OwnerUserID, w.Slug, brandRaw, setRaw, *w.OrganizationID,
		).Scan(&w.ID, &w.Status, &w.CreatedAt, &w.UpdatedAt)
		if err == nil {
			return nil
		}
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO organizations (name, entity_type, verification_status, workspace_uid, owner_user_id, slug, workspace_status, branding_json, settings_json)
		VALUES ($1, 'COMPANY', 'VERIFIED', $2, $3, $4, 'active', $5, $6)
		RETURNING id, workspace_status, created_at, updated_at`,
		w.Name, w.WorkspaceUID, w.OwnerUserID, w.Slug, brandRaw, setRaw,
	).Scan(&w.ID, &w.Status, &w.CreatedAt, &w.UpdatedAt)
}

func (r *UltraRepo) ListUserWorkspaces(ctx context.Context, userID int) ([]models.UltraWorkspace, error) {
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT o.id, COALESCE(o.workspace_uid, 'ORG-' || o.id::text), COALESCE(o.owner_user_id, $1),
		       o.id, o.name, COALESCE(o.slug, 'org-' || o.id::text), o.workspace_status,
		       o.branding_json, o.settings_json, o.created_at, o.updated_at
		FROM organizations o
		LEFT JOIN organization_members s ON s.organization_id = o.id AND s.user_id = $1 AND s.status = 'active'
		WHERE o.workspace_uid IS NOT NULL AND (o.owner_user_id = $1 OR s.user_id = $1)
		ORDER BY o.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.UltraWorkspace
	for rows.Next() {
		var w models.UltraWorkspace
		var brandRaw, setRaw []byte
		if err := rows.Scan(&w.ID, &w.WorkspaceUID, &w.OwnerUserID, &w.OrganizationID, &w.Name, &w.Slug, &w.Status, &brandRaw, &setRaw, &w.CreatedAt, &w.UpdatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal(brandRaw, &w.BrandingJSON)
		_ = json.Unmarshal(setRaw, &w.SettingsJSON)
		out = append(out, w)
	}
	return out, rows.Err()
}

func (r *UltraRepo) AddCustomDomain(ctx context.Context, d *models.UltraCustomDomain) error {
	cfg := map[string]interface{}{
		"verification_token": d.VerificationToken,
		"txt_record_host":    d.TXTRecordHost,
		"cname_target":       d.CNAMETarget,
		"ownership_verified": false,
		"dns_status":         "PENDING",
		"tls_status":         "PENDING",
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_resources (organization_id, resource_type, name, status, config)
		VALUES ($1, 'custom_domain', LOWER($2), 'UNVERIFIED', $3)
		RETURNING id::int, COALESCE((config->>'ownership_verified')::bool, false),
		          COALESCE(config->>'dns_status','PENDING'), COALESCE(config->>'tls_status','PENDING'),
		          status, created_at, updated_at`,
		d.WorkspaceID, d.Domain, MarshalJSONB(cfg),
	).Scan(&d.ID, &d.OwnershipVerified, &d.DNSStatus, &d.TLSStatus, &d.Status, &d.CreatedAt, &d.UpdatedAt)
}

func (r *UltraRepo) ListCustomDomains(ctx context.Context, workspaceID int) ([]models.UltraCustomDomain, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::int, organization_id, name,
		       COALESCE(config->>'verification_token',''), COALESCE(config->>'txt_record_host',''), COALESCE(config->>'cname_target',''),
		       COALESCE((config->>'ownership_verified')::bool, false),
		       COALESCE(config->>'dns_status','PENDING'), COALESCE(config->>'tls_status','PENDING'),
		       status, last_event_at, COALESCE(config->>'failure_reason',''), created_at, updated_at
		FROM ultra_resources
		WHERE organization_id = $1 AND resource_type = 'custom_domain'
		ORDER BY created_at DESC`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.UltraCustomDomain
	for rows.Next() {
		var d models.UltraCustomDomain
		if err := rows.Scan(&d.ID, &d.WorkspaceID, &d.Domain, &d.VerificationToken, &d.TXTRecordHost, &d.CNAMETarget,
			&d.OwnershipVerified, &d.DNSStatus, &d.TLSStatus, &d.Status, &d.LastCheckedAt, &d.FailureReason, &d.CreatedAt, &d.UpdatedAt); err != nil {
			continue
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *UltraRepo) GetCustomDomain(ctx context.Context, workspaceID, domainID int) (*models.UltraCustomDomain, error) {
	var d models.UltraCustomDomain
	err := r.db.QueryRow(ctx, `
		SELECT id::int, organization_id, name,
		       COALESCE(config->>'verification_token',''), COALESCE(config->>'txt_record_host',''), COALESCE(config->>'cname_target',''),
		       COALESCE((config->>'ownership_verified')::bool, false),
		       COALESCE(config->>'dns_status','PENDING'), COALESCE(config->>'tls_status','PENDING'),
		       status, last_event_at, COALESCE(config->>'failure_reason',''), created_at, updated_at
		FROM ultra_resources
		WHERE id = $1 AND organization_id = $2 AND resource_type = 'custom_domain'`, domainID, workspaceID).Scan(
		&d.ID, &d.WorkspaceID, &d.Domain, &d.VerificationToken, &d.TXTRecordHost, &d.CNAMETarget,
		&d.OwnershipVerified, &d.DNSStatus, &d.TLSStatus, &d.Status, &d.LastCheckedAt, &d.FailureReason, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *UltraRepo) UpdateCustomDomainVerification(ctx context.Context, domainID int, ownershipVerified bool, dnsStatus, tlsStatus, overallStatus, reason string) error {
	patch := MarshalJSONB(map[string]interface{}{
		"ownership_verified": ownershipVerified,
		"dns_status":         dnsStatus,
		"tls_status":         tlsStatus,
		"failure_reason":     reason,
	})
	_, err := r.db.Exec(ctx, `
		UPDATE ultra_resources
		SET config = config || $1, status = $2, last_event_at = NOW(), updated_at = NOW()
		WHERE id = $3 AND resource_type = 'custom_domain'`,
		patch, overallStatus, domainID)
	return err
}

func (r *UltraRepo) UpsertStaffMember(ctx context.Context, m *models.UltraStaffMember) error {
	permsRaw := MarshalJSONB(m.Permissions)
	if len(m.Permissions) == 0 {
		permsRaw = []byte("[]")
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO organization_members (organization_id, user_id, org_role, permissions, status, invited_by, is_active, joined_at, updated_at)
		VALUES ($1, $2, $3, $4, 'active', $5, TRUE, NOW(), NOW())
		ON CONFLICT (organization_id, user_id) DO UPDATE SET
			org_role = EXCLUDED.org_role,
			permissions = EXCLUDED.permissions,
			status = 'active',
			is_active = TRUE,
			updated_at = NOW()
		RETURNING id, status, joined_at, updated_at`,
		m.WorkspaceID, m.UserID, m.RoleName, permsRaw, m.InvitedBy,
	).Scan(&m.ID, &m.Status, &m.CreatedAt, &m.UpdatedAt)
}

func (r *UltraRepo) ListStaffMembers(ctx context.Context, workspaceID int) ([]models.UltraStaffMember, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.organization_id, s.user_id, COALESCE(NULLIF(u.display_name,''), u.name,''), COALESCE(u.phone,''),
		       s.org_role, s.permissions, s.status, s.invited_by, s.joined_at, s.updated_at
		FROM organization_members s
		LEFT JOIN users u ON u.id = s.user_id
		WHERE s.organization_id = $1 AND s.status != 'revoked'
		ORDER BY s.joined_at DESC`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.UltraStaffMember
	for rows.Next() {
		var m models.UltraStaffMember
		var permsRaw []byte
		if err := rows.Scan(&m.ID, &m.WorkspaceID, &m.UserID, &m.UserName, &m.UserPhone, &m.RoleName, &permsRaw, &m.Status, &m.InvitedBy, &m.CreatedAt, &m.UpdatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal(permsRaw, &m.Permissions)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *UltraRepo) RevokeStaffMember(ctx context.Context, workspaceID, targetUserID int) error {
	tag, err := r.db.Exec(ctx, `UPDATE organization_members SET status = 'revoked', is_active = FALSE, updated_at = NOW() WHERE organization_id = $1 AND user_id = $2`, workspaceID, targetUserID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("staff member not found")
	}
	return nil
}

func (r *UltraRepo) CreateAPIKey(ctx context.Context, k *models.UltraAPIKey, keyHash string) error {
	cfg := MarshalJSONB(map[string]interface{}{"key_prefix": k.KeyPrefix, "scopes": k.Scopes})
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_resources (organization_id, resource_type, name, secret_hash, is_active, status, config, created_by)
		VALUES ($1, 'api_key', $2, $3, TRUE, 'active', $4, $5)
		RETURNING id::int, is_active, created_at`,
		k.WorkspaceID, k.Name, keyHash, cfg, k.CreatedBy,
	).Scan(&k.ID, &k.IsActive, &k.CreatedAt)
}

func (r *UltraRepo) ListAPIKeys(ctx context.Context, workspaceID int) ([]models.UltraAPIKey, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::int, organization_id, name, COALESCE(config->>'key_prefix',''), COALESCE(config->'scopes','[]'::jsonb),
		       is_active, last_event_at, revoked_at, created_by, created_at
		FROM ultra_resources
		WHERE organization_id = $1 AND resource_type = 'api_key'
		ORDER BY created_at DESC`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.UltraAPIKey
	for rows.Next() {
		var k models.UltraAPIKey
		var scopesRaw []byte
		if err := rows.Scan(&k.ID, &k.WorkspaceID, &k.Name, &k.KeyPrefix, &scopesRaw, &k.IsActive, &k.LastUsedAt, &k.RevokedAt, &k.CreatedBy, &k.CreatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal(scopesRaw, &k.Scopes)
		out = append(out, k)
	}
	return out, rows.Err()
}

func (r *UltraRepo) RevokeAPIKey(ctx context.Context, workspaceID, keyID int) error {
	_, err := r.db.Exec(ctx, `UPDATE ultra_resources SET is_active = FALSE, status = 'revoked', revoked_at = NOW(), updated_at = NOW() WHERE id = $1 AND organization_id = $2 AND resource_type = 'api_key'`, keyID, workspaceID)
	return err
}

func (r *UltraRepo) CreateWebhook(ctx context.Context, w *models.UltraWebhook, secretHash string) error {
	cfg := MarshalJSONB(map[string]interface{}{"events": w.Events, "last_delivery_status": "idle"})
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_resources (organization_id, resource_type, name, secret_hash, is_active, config)
		VALUES ($1, 'webhook', $2, $3, TRUE, $4)
		RETURNING id::int, is_active, COALESCE(config->>'last_delivery_status','idle'), created_at, updated_at`,
		w.WorkspaceID, w.TargetURL, secretHash, cfg,
	).Scan(&w.ID, &w.IsActive, &w.LastDeliveryStatus, &w.CreatedAt, &w.UpdatedAt)
}

func (r *UltraRepo) ListWebhooks(ctx context.Context, workspaceID int) ([]models.UltraWebhook, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::int, organization_id, name, COALESCE(config->'events','[]'::jsonb), is_active,
		       COALESCE(config->>'last_delivery_status','idle'), last_event_at, created_at, updated_at
		FROM ultra_resources
		WHERE organization_id = $1 AND resource_type = 'webhook'
		ORDER BY created_at DESC`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.UltraWebhook
	for rows.Next() {
		var w models.UltraWebhook
		var evRaw []byte
		if err := rows.Scan(&w.ID, &w.WorkspaceID, &w.TargetURL, &evRaw, &w.IsActive, &w.LastDeliveryStatus, &w.LastDeliveryAt, &w.CreatedAt, &w.UpdatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal(evRaw, &w.Events)
		out = append(out, w)
	}
	return out, rows.Err()
}

func (r *UltraRepo) DeleteWebhook(ctx context.Context, workspaceID, hookID int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM ultra_resources WHERE id = $1 AND organization_id = $2 AND resource_type = 'webhook'`, hookID, workspaceID)
	return err
}

func (r *UltraRepo) CreatePaymentRequest(ctx context.Context, p *models.UltraPaymentRequest) error {
	cfg := MarshalJSONB(map[string]interface{}{
		"customer_phone":   p.CustomerPhone,
		"amount":           p.Amount,
		"currency":         p.Currency,
		"description":      p.Description,
		"provider_code":    p.ProviderCode,
		"payment_order_id": p.PaymentOrderID,
		"failure_reason":   p.FailureReason,
	})
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_resources (organization_id, resource_type, resource_uid, name, status, config, created_by)
		VALUES ($1, 'payment_request', $2, $3, $4, $5, $6)
		RETURNING id::int, created_at, updated_at`,
		p.WorkspaceID, p.RequestUID, p.CustomerName, p.Status, cfg, p.CreatedBy,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *UltraRepo) ListPaymentRequests(ctx context.Context, workspaceID int) ([]models.UltraPaymentRequest, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::int, COALESCE(resource_uid,''), organization_id, name,
		       COALESCE(config->>'customer_phone',''), COALESCE((config->>'amount')::float8, 0),
		       COALESCE(config->>'currency','ETB'), COALESCE(config->>'description',''),
		       COALESCE(config->>'provider_code',''), status,
		       COALESCE(config->>'payment_order_id',''), COALESCE(config->>'failure_reason',''),
		       created_by, created_at, updated_at
		FROM ultra_resources
		WHERE organization_id = $1 AND resource_type = 'payment_request'
		ORDER BY created_at DESC`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.UltraPaymentRequest
	for rows.Next() {
		var p models.UltraPaymentRequest
		if err := rows.Scan(&p.ID, &p.RequestUID, &p.WorkspaceID, &p.CustomerName, &p.CustomerPhone, &p.Amount, &p.Currency, &p.Description, &p.ProviderCode, &p.Status, &p.PaymentOrderID, &p.FailureReason, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
			continue
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *UltraRepo) CreateDeliveryIntegration(ctx context.Context, d *models.UltraDeliveryIntegration) error {
	cfg := MarshalJSONB(map[string]interface{}{
		"provider_type": d.ProviderType,
		"webhook_url":   d.WebhookURL,
		"config_json":   d.ConfigJSON,
	})
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_resources (organization_id, resource_type, name, status, config)
		VALUES ($1, 'delivery_integration', $2, $3, $4)
		RETURNING id::int, created_at, updated_at`,
		d.WorkspaceID, d.ProviderName, d.Status, cfg,
	).Scan(&d.ID, &d.CreatedAt, &d.UpdatedAt)
}

func (r *UltraRepo) ListDeliveryIntegrations(ctx context.Context, workspaceID int) ([]models.UltraDeliveryIntegration, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::int, organization_id, name, COALESCE(config->>'provider_type',''),
		       COALESCE(config->>'webhook_url',''), status, COALESCE(config->'config_json','{}'::jsonb), created_at, updated_at
		FROM ultra_resources
		WHERE organization_id = $1 AND resource_type = 'delivery_integration'
		ORDER BY created_at DESC`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.UltraDeliveryIntegration
	for rows.Next() {
		var d models.UltraDeliveryIntegration
		var cfgRaw []byte
		if err := rows.Scan(&d.ID, &d.WorkspaceID, &d.ProviderName, &d.ProviderType, &d.WebhookURL, &d.Status, &cfgRaw, &d.CreatedAt, &d.UpdatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal(cfgRaw, &d.ConfigJSON)
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *UltraRepo) CreateCRMCustomer(ctx context.Context, c *models.UltraCRMCustomer) error {
	cfg := MarshalJSONB(map[string]interface{}{
		"phone":   c.Phone,
		"email":   c.Email,
		"segment": c.Segment,
		"notes":   c.Notes,
		"tags":    c.Tags,
	})
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_resources (organization_id, resource_type, name, config, created_by)
		VALUES ($1, 'crm_customer', $2, $3, $4)
		RETURNING id::int, created_at, updated_at`,
		c.WorkspaceID, c.FullName, cfg, c.CreatedBy,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

func (r *UltraRepo) ListCRMCustomers(ctx context.Context, workspaceID int) ([]models.UltraCRMCustomer, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::int, organization_id, name, COALESCE(config->>'phone',''), COALESCE(config->>'email',''),
		       COALESCE(config->>'segment',''), COALESCE(config->>'notes',''), COALESCE(config->'tags','[]'::jsonb),
		       created_by, created_at, updated_at
		FROM ultra_resources
		WHERE organization_id = $1 AND resource_type = 'crm_customer'
		ORDER BY created_at DESC`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.UltraCRMCustomer
	for rows.Next() {
		var c models.UltraCRMCustomer
		var tagsRaw []byte
		if err := rows.Scan(&c.ID, &c.WorkspaceID, &c.FullName, &c.Phone, &c.Email, &c.Segment, &c.Notes, &tagsRaw, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal(tagsRaw, &c.Tags)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *UltraRepo) CreateAutomationRule(ctx context.Context, a *models.UltraAutomationRule) error {
	cfg := MarshalJSONB(map[string]interface{}{
		"trigger_event": a.TriggerEvent,
		"action_type":   a.ActionType,
		"action_config": a.ActionConfig,
	})
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_resources (organization_id, resource_type, name, is_active, status, config)
		VALUES ($1, 'automation_rule', $2, TRUE, 'active', $3)
		RETURNING id::int, is_active, created_at, updated_at`,
		a.WorkspaceID, a.Name, cfg,
	).Scan(&a.ID, &a.IsEnabled, &a.CreatedAt, &a.UpdatedAt)
}

func (r *UltraRepo) ListAutomationRules(ctx context.Context, workspaceID int) ([]models.UltraAutomationRule, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::int, organization_id, name, COALESCE(config->>'trigger_event',''),
		       COALESCE(config->>'action_type',''), COALESCE(config->'action_config','{}'::jsonb),
		       is_active, created_at, updated_at
		FROM ultra_resources
		WHERE organization_id = $1 AND resource_type = 'automation_rule'
		ORDER BY created_at DESC`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.UltraAutomationRule
	for rows.Next() {
		var a models.UltraAutomationRule
		var cfgRaw []byte
		if err := rows.Scan(&a.ID, &a.WorkspaceID, &a.Name, &a.TriggerEvent, &a.ActionType, &cfgRaw, &a.IsEnabled, &a.CreatedAt, &a.UpdatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal(cfgRaw, &a.ActionConfig)
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *UltraRepo) LogAudit(ctx context.Context, workspaceID int, actorUserID *int, action, resourceType, resourceID string, details map[string]interface{}, ip string) {
	wsID := int64(workspaceID)
	_ = r.WriteAudit(ctx, AuditEvent{
		Domain:      "ultra",
		Action:      action,
		ActorUserID: actorUserID,
		EntityType:  resourceType,
		EntityID:    &wsID,
		EntityUID:   resourceID,
		IPAddress:   ip,
		Details:     details,
	})
}

func (r *UltraRepo) ListAuditLogs(ctx context.Context, workspaceID int, limit int) ([]models.UltraAuditLog, error) {
	limit, _ = NormalizeLimitOffset(limit, 0, 50, 200)
	rows, err := r.db.Query(ctx, `
		SELECT id::int, COALESCE(entity_id, 0)::int, actor_user_id, action, COALESCE(entity_type,''),
		       COALESCE(entity_uid,''), details, COALESCE(ip_address,''), created_at
		FROM audit_logs
		WHERE domain = 'ultra' AND entity_id = $1
		ORDER BY created_at DESC LIMIT $2`, workspaceID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.UltraAuditLog
	for rows.Next() {
		var l models.UltraAuditLog
		var detRaw []byte
		if err := rows.Scan(&l.ID, &l.WorkspaceID, &l.ActorUserID, &l.Action, &l.ResourceType, &l.ResourceID, &detRaw, &l.IPAddress, &l.CreatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal(detRaw, &l.Details)
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *UltraRepo) CountAPIKeys(ctx context.Context, workspaceID int) (int, error) {
	var c int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM ultra_resources WHERE organization_id = $1 AND resource_type = 'api_key' AND is_active = TRUE`, workspaceID).Scan(&c)
	return c, err
}

func (r *UltraRepo) CountStaff(ctx context.Context, workspaceID int) (int, error) {
	var c int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM organization_members WHERE organization_id = $1 AND status = 'active'`, workspaceID).Scan(&c)
	return c, err
}

func (r *UltraRepo) FindUserByPhone(ctx context.Context, phone string) (int, error) {
	pCanon, pLocal, pBare, raw, digits := calcPhoneVariants(phone)
	var id int
	err := r.db.QueryRow(ctx, `
		SELECT id FROM users
		WHERE phone = $1 OR phone = $2 OR phone = $3 OR phone = $4 OR phone LIKE '%' || $5 || '%'
		LIMIT 1`, pCanon, pLocal, pBare, raw, digits).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("user with phone %s not found", strings.TrimSpace(phone))
	}
	return id, nil
}
