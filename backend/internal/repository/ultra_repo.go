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

type UltraRepo struct {
	db *pgxpool.Pool
}

func NewUltraRepo(db *pgxpool.Pool) *UltraRepo {
	return &UltraRepo{db: db}
}

func (r *MembershipRepo) TransitionUpgradeStateByOrder(ctx context.Context, orderID, newStatus, reason string) (int, error) {
	var uid string
	var userID int
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(upgrade_uid, ''), user_id
		FROM membership_upgrade_transactions
		WHERE payment_order_id = $1
		LIMIT 1`, orderID).Scan(&uid, &userID)
	if err != nil {
		return 0, err
	}
	if uid != "" {
		_, err = r.TransitionUpgradeState(ctx, uid, userID, newStatus, reason)
	}
	return userID, err
}

// CanUserAccessWorkspace verifies whether userID is the workspace owner or an active staff member (optionally checking permission).
func (r *UltraRepo) CanUserAccessWorkspace(ctx context.Context, workspaceID, userID int, requiredPerm string) (bool, string, error) {
	var ownerID int
	var status string
	if err := r.db.QueryRow(ctx, `SELECT owner_user_id, status FROM ultra_workspaces WHERE id = $1`, workspaceID).Scan(&ownerID, &status); err != nil {
		return false, "", err
	}
	if status != "active" {
		return false, "suspended", nil
	}
	if ownerID == userID {
		return true, "owner", nil
	}
	var permsBytes []byte
	var roleName, staffStatus string
	err := r.db.QueryRow(ctx, `
		SELECT role_name, permissions, status
		FROM ultra_staff_members
		WHERE workspace_id = $1 AND user_id = $2`, workspaceID, userID).Scan(&roleName, &permsBytes, &staffStatus)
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
	brandRaw, _ := json.Marshal(w.BrandingJSON)
	setRaw, _ := json.Marshal(w.SettingsJSON)
	if len(brandRaw) == 0 {
		brandRaw = []byte("{}")
	}
	if len(setRaw) == 0 {
		setRaw = []byte("{}")
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_workspaces (workspace_uid, owner_user_id, organization_id, name, slug, status, branding_json, settings_json)
		VALUES ($1, $2, $3, $4, $5, 'active', $6, $7)
		RETURNING id, status, created_at, updated_at`,
		w.WorkspaceUID, w.OwnerUserID, w.OrganizationID, w.Name, w.Slug, brandRaw, setRaw,
	).Scan(&w.ID, &w.Status, &w.CreatedAt, &w.UpdatedAt)
}

func (r *UltraRepo) ListUserWorkspaces(ctx context.Context, userID int) ([]models.UltraWorkspace, error) {
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT w.id, w.workspace_uid, w.owner_user_id, w.organization_id, w.name, w.slug, w.status, w.branding_json, w.settings_json, w.created_at, w.updated_at
		FROM ultra_workspaces w
		LEFT JOIN ultra_staff_members s ON s.workspace_id = w.id AND s.user_id = $1 AND s.status = 'active'
		WHERE w.owner_user_id = $1 OR s.user_id = $1
		ORDER BY w.created_at DESC`, userID)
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
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_custom_domains (workspace_id, domain, verification_token, txt_record_host, cname_target, status)
		VALUES ($1, LOWER($2), $3, $4, $5, 'UNVERIFIED')
		RETURNING id, ownership_verified, dns_status, tls_status, status, created_at, updated_at`,
		d.WorkspaceID, d.Domain, d.VerificationToken, d.TXTRecordHost, d.CNAMETarget,
	).Scan(&d.ID, &d.OwnershipVerified, &d.DNSStatus, &d.TLSStatus, &d.Status, &d.CreatedAt, &d.UpdatedAt)
}

func (r *UltraRepo) ListCustomDomains(ctx context.Context, workspaceID int) ([]models.UltraCustomDomain, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, workspace_id, domain, verification_token, txt_record_host, cname_target,
		       ownership_verified, dns_status, tls_status, status, last_checked_at, COALESCE(failure_reason,''), created_at, updated_at
		FROM ultra_custom_domains
		WHERE workspace_id = $1 ORDER BY created_at DESC`, workspaceID)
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
		SELECT id, workspace_id, domain, verification_token, txt_record_host, cname_target,
		       ownership_verified, dns_status, tls_status, status, last_checked_at, COALESCE(failure_reason,''), created_at, updated_at
		FROM ultra_custom_domains
		WHERE id = $1 AND workspace_id = $2`, domainID, workspaceID).Scan(
		&d.ID, &d.WorkspaceID, &d.Domain, &d.VerificationToken, &d.TXTRecordHost, &d.CNAMETarget,
		&d.OwnershipVerified, &d.DNSStatus, &d.TLSStatus, &d.Status, &d.LastCheckedAt, &d.FailureReason, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *UltraRepo) UpdateCustomDomainVerification(ctx context.Context, domainID int, ownershipVerified bool, dnsStatus, tlsStatus, overallStatus, reason string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE ultra_custom_domains
		SET ownership_verified = $1, dns_status = $2, tls_status = $3, status = $4,
		    failure_reason = NULLIF($5,''), last_checked_at = NOW(), updated_at = NOW()
		WHERE id = $6`,
		ownershipVerified, dnsStatus, tlsStatus, overallStatus, reason, domainID)
	return err
}

func (r *UltraRepo) UpsertStaffMember(ctx context.Context, m *models.UltraStaffMember) error {
	permsRaw, _ := json.Marshal(m.Permissions)
	if len(permsRaw) == 0 {
		permsRaw = []byte("[]")
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_staff_members (workspace_id, user_id, role_name, permissions, status, invited_by)
		VALUES ($1, $2, $3, $4, 'active', $5)
		ON CONFLICT (workspace_id, user_id) DO UPDATE SET
			role_name = EXCLUDED.role_name,
			permissions = EXCLUDED.permissions,
			status = 'active',
			updated_at = NOW()
		RETURNING id, status, created_at, updated_at`,
		m.WorkspaceID, m.UserID, m.RoleName, permsRaw, m.InvitedBy,
	).Scan(&m.ID, &m.Status, &m.CreatedAt, &m.UpdatedAt)
}

func (r *UltraRepo) ListStaffMembers(ctx context.Context, workspaceID int) ([]models.UltraStaffMember, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.workspace_id, s.user_id, COALESCE(NULLIF(u.display_name,''), u.name,''), COALESCE(u.phone,''),
		       s.role_name, s.permissions, s.status, s.invited_by, s.created_at, s.updated_at
		FROM ultra_staff_members s
		LEFT JOIN users u ON u.id = s.user_id
		WHERE s.workspace_id = $1 AND s.status != 'revoked'
		ORDER BY s.created_at DESC`, workspaceID)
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
	tag, err := r.db.Exec(ctx, `UPDATE ultra_staff_members SET status = 'revoked', updated_at = NOW() WHERE workspace_id = $1 AND user_id = $2`, workspaceID, targetUserID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("staff member not found")
	}
	return nil
}

func (r *UltraRepo) CreateAPIKey(ctx context.Context, k *models.UltraAPIKey, keyHash string) error {
	scopesRaw, _ := json.Marshal(k.Scopes)
	if len(scopesRaw) == 0 {
		scopesRaw = []byte("[]")
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_api_keys (workspace_id, name, key_prefix, key_hash, scopes, is_active, created_by)
		VALUES ($1, $2, $3, $4, $5, TRUE, $6)
		RETURNING id, is_active, created_at`,
		k.WorkspaceID, k.Name, k.KeyPrefix, keyHash, scopesRaw, k.CreatedBy,
	).Scan(&k.ID, &k.IsActive, &k.CreatedAt)
}

func (r *UltraRepo) ListAPIKeys(ctx context.Context, workspaceID int) ([]models.UltraAPIKey, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, workspace_id, name, key_prefix, scopes, is_active, last_used_at, revoked_at, created_by, created_at
		FROM ultra_api_keys WHERE workspace_id = $1 ORDER BY created_at DESC`, workspaceID)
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
	_, err := r.db.Exec(ctx, `UPDATE ultra_api_keys SET is_active = FALSE, revoked_at = NOW() WHERE id = $1 AND workspace_id = $2`, keyID, workspaceID)
	return err
}

func (r *UltraRepo) CreateWebhook(ctx context.Context, w *models.UltraWebhook, secretHash string) error {
	evRaw, _ := json.Marshal(w.Events)
	if len(evRaw) == 0 {
		evRaw = []byte("[]")
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_webhooks (workspace_id, target_url, events, secret_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING id, is_active, last_delivery_status, created_at, updated_at`,
		w.WorkspaceID, w.TargetURL, evRaw, secretHash,
	).Scan(&w.ID, &w.IsActive, &w.LastDeliveryStatus, &w.CreatedAt, &w.UpdatedAt)
}

func (r *UltraRepo) ListWebhooks(ctx context.Context, workspaceID int) ([]models.UltraWebhook, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, workspace_id, target_url, events, is_active, last_delivery_status, last_delivery_at, created_at, updated_at
		FROM ultra_webhooks WHERE workspace_id = $1 ORDER BY created_at DESC`, workspaceID)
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
	_, err := r.db.Exec(ctx, `DELETE FROM ultra_webhooks WHERE id = $1 AND workspace_id = $2`, hookID, workspaceID)
	return err
}

func (r *UltraRepo) CreatePaymentRequest(ctx context.Context, p *models.UltraPaymentRequest) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_payment_requests
			(request_uid, workspace_id, customer_name, customer_phone, amount, currency, description, provider_code, status, failure_reason, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10,''), $11)
		RETURNING id, created_at, updated_at`,
		p.RequestUID, p.WorkspaceID, p.CustomerName, p.CustomerPhone, p.Amount, p.Currency, p.Description, p.ProviderCode, p.Status, p.FailureReason, p.CreatedBy,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *UltraRepo) ListPaymentRequests(ctx context.Context, workspaceID int) ([]models.UltraPaymentRequest, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, request_uid, workspace_id, customer_name, customer_phone, amount, currency, description, provider_code, status, COALESCE(payment_order_id,''), COALESCE(failure_reason,''), created_by, created_at, updated_at
		FROM ultra_payment_requests WHERE workspace_id = $1 ORDER BY created_at DESC`, workspaceID)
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
	cfgRaw, _ := json.Marshal(d.ConfigJSON)
	if len(cfgRaw) == 0 {
		cfgRaw = []byte("{}")
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_delivery_integrations (workspace_id, provider_name, provider_type, webhook_url, status, config_json)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`,
		d.WorkspaceID, d.ProviderName, d.ProviderType, d.WebhookURL, d.Status, cfgRaw,
	).Scan(&d.ID, &d.CreatedAt, &d.UpdatedAt)
}

func (r *UltraRepo) ListDeliveryIntegrations(ctx context.Context, workspaceID int) ([]models.UltraDeliveryIntegration, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, workspace_id, provider_name, provider_type, webhook_url, status, config_json, created_at, updated_at
		FROM ultra_delivery_integrations WHERE workspace_id = $1 ORDER BY created_at DESC`, workspaceID)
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
	tagsRaw, _ := json.Marshal(c.Tags)
	if len(tagsRaw) == 0 {
		tagsRaw = []byte("[]")
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_crm_customers (workspace_id, full_name, phone, email, segment, notes, tags, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at`,
		c.WorkspaceID, c.FullName, c.Phone, c.Email, c.Segment, c.Notes, tagsRaw, c.CreatedBy,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

func (r *UltraRepo) ListCRMCustomers(ctx context.Context, workspaceID int) ([]models.UltraCRMCustomer, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, workspace_id, full_name, phone, email, segment, notes, tags, created_by, created_at, updated_at
		FROM ultra_crm_customers WHERE workspace_id = $1 ORDER BY created_at DESC`, workspaceID)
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
	cfgRaw, _ := json.Marshal(a.ActionConfig)
	if len(cfgRaw) == 0 {
		cfgRaw = []byte("{}")
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO ultra_automation_rules (workspace_id, name, trigger_event, action_type, action_config, is_enabled)
		VALUES ($1, $2, $3, $4, $5, TRUE)
		RETURNING id, is_enabled, created_at, updated_at`,
		a.WorkspaceID, a.Name, a.TriggerEvent, a.ActionType, cfgRaw,
	).Scan(&a.ID, &a.IsEnabled, &a.CreatedAt, &a.UpdatedAt)
}

func (r *UltraRepo) ListAutomationRules(ctx context.Context, workspaceID int) ([]models.UltraAutomationRule, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, workspace_id, name, trigger_event, action_type, action_config, is_enabled, created_at, updated_at
		FROM ultra_automation_rules WHERE workspace_id = $1 ORDER BY created_at DESC`, workspaceID)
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
	if details == nil {
		details = map[string]interface{}{}
	}
	raw, _ := json.Marshal(details)
	_, _ = r.db.Exec(ctx, `
		INSERT INTO ultra_audit_logs (workspace_id, actor_user_id, action, resource_type, resource_id, details, ip_address)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		workspaceID, actorUserID, action, resourceType, resourceID, raw, ip)
}

func (r *UltraRepo) ListAuditLogs(ctx context.Context, workspaceID int, limit int) ([]models.UltraAuditLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, workspace_id, actor_user_id, action, resource_type, resource_id, details, ip_address, created_at
		FROM ultra_audit_logs WHERE workspace_id = $1 ORDER BY created_at DESC LIMIT $2`, workspaceID, limit)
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
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM ultra_api_keys WHERE workspace_id = $1 AND is_active = TRUE`, workspaceID).Scan(&c)
	return c, err
}

func (r *UltraRepo) CountStaff(ctx context.Context, workspaceID int) (int, error) {
	var c int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM ultra_staff_members WHERE workspace_id = $1 AND status = 'active'`, workspaceID).Scan(&c)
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
