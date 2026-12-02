package models

import "time"

type UltraWorkspace struct {
	ID             int                    `json:"id"`
	WorkspaceUID   string                 `json:"workspace_uid"`
	OwnerUserID    int                    `json:"owner_user_id"`
	OrganizationID *int                   `json:"organization_id,omitempty"`
	Name           string                 `json:"name"`
	Slug           string                 `json:"slug"`
	Status         string                 `json:"status"`
	BrandingJSON   map[string]interface{} `json:"branding_json"`
	SettingsJSON   map[string]interface{} `json:"settings_json"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type UltraCustomDomain struct {
	ID                int        `json:"id"`
	WorkspaceID       int        `json:"workspace_id"`
	Domain            string     `json:"domain"`
	VerificationToken string     `json:"verification_token"`
	TXTRecordHost     string     `json:"txt_record_host"`
	CNAMETarget       string     `json:"cname_target"`
	OwnershipVerified bool       `json:"ownership_verified"`
	DNSStatus         string     `json:"dns_status"`
	TLSStatus         string     `json:"tls_status"`
	Status            string     `json:"status"`
	LastCheckedAt     *time.Time `json:"last_checked_at,omitempty"`
	FailureReason     string     `json:"failure_reason,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type UltraStaffMember struct {
	ID          int       `json:"id"`
	WorkspaceID int       `json:"workspace_id"`
	UserID      int       `json:"user_id"`
	UserName    string    `json:"user_name,omitempty"`
	UserPhone   string    `json:"user_phone,omitempty"`
	RoleName    string    `json:"role_name"`
	Permissions []string  `json:"permissions"`
	Status      string    `json:"status"`
	InvitedBy   *int      `json:"invited_by,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UltraAPIKey struct {
	ID          int        `json:"id"`
	WorkspaceID int        `json:"workspace_id"`
	Name        string     `json:"name"`
	KeyPrefix   string     `json:"key_prefix"`
	Scopes      []string   `json:"scopes"`
	IsActive    bool       `json:"is_active"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	RevokedAt   *time.Time `json:"revoked_at,omitempty"`
	CreatedBy   *int       `json:"created_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	PlainKey    string     `json:"plain_key,omitempty"` // Only returned once at creation time
}

type UltraWebhook struct {
	ID                 int        `json:"id"`
	WorkspaceID        int        `json:"workspace_id"`
	TargetURL          string     `json:"target_url"`
	Events             []string   `json:"events"`
	IsActive           bool       `json:"is_active"`
	LastDeliveryStatus string     `json:"last_delivery_status"`
	LastDeliveryAt     *time.Time `json:"last_delivery_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type UltraPaymentRequest struct {
	ID             int       `json:"id"`
	RequestUID     string    `json:"request_uid"`
	WorkspaceID    int       `json:"workspace_id"`
	CustomerName   string    `json:"customer_name"`
	CustomerPhone  string    `json:"customer_phone"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
	Description    string    `json:"description"`
	ProviderCode   string    `json:"provider_code"`
	Status         string    `json:"status"`
	PaymentOrderID string    `json:"payment_order_id,omitempty"`
	FailureReason  string    `json:"failure_reason,omitempty"`
	CreatedBy      *int      `json:"created_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type UltraDeliveryIntegration struct {
	ID           int                    `json:"id"`
	WorkspaceID  int                    `json:"workspace_id"`
	ProviderName string                 `json:"provider_name"`
	ProviderType string                 `json:"provider_type"`
	WebhookURL   string                 `json:"webhook_url"`
	Status       string                 `json:"status"`
	ConfigJSON   map[string]interface{} `json:"config_json"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

type UltraCRMCustomer struct {
	ID          int       `json:"id"`
	WorkspaceID int       `json:"workspace_id"`
	FullName    string    `json:"full_name"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email"`
	Segment     string    `json:"segment"`
	Notes       string    `json:"notes"`
	Tags        []string  `json:"tags"`
	CreatedBy   *int      `json:"created_by,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UltraAutomationRule struct {
	ID           int                    `json:"id"`
	WorkspaceID  int                    `json:"workspace_id"`
	Name         string                 `json:"name"`
	TriggerEvent string                 `json:"trigger_event"`
	ActionType   string                 `json:"action_type"`
	ActionConfig map[string]interface{} `json:"action_config"`
	IsEnabled    bool                   `json:"is_enabled"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

type UltraAuditLog struct {
	ID           int                    `json:"id"`
	WorkspaceID  int                    `json:"workspace_id"`
	ActorUserID  *int                   `json:"actor_user_id,omitempty"`
	Action       string                 `json:"action"`
	ResourceType string                 `json:"resource_type"`
	ResourceID   string                 `json:"resource_id"`
	Details      map[string]interface{} `json:"details"`
	IPAddress    string                 `json:"ip_address"`
	CreatedAt    time.Time              `json:"created_at"`
}
