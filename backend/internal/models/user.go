package models

import "time"

type User struct {
	ID                         int        `json:"id"`
	Name                       string     `json:"name"`
	DisplayName                string     `json:"display_name"`
	LegalName                  *string    `json:"legal_name,omitempty"`
	LegalNameVerifiedAt        *time.Time `json:"legal_name_verified_at,omitempty"`
	IdentityVerificationStatus string     `json:"identity_verification_status"`
	IdentityProviderReference  *string    `json:"identity_provider_reference,omitempty"`
	Phone                      string     `json:"phone"`
	PhoneVerifiedAt            *time.Time `json:"phone_verified_at,omitempty"`
	AdditionalPhones           []string   `json:"additional_phones,omitempty"`
	BusinessName               string     `json:"business_name,omitempty"`
	Email                      string     `json:"email"`
	PasswordHash               string     `json:"-"`
	Rating                     float64    `json:"rating"`
	Role                       string     `json:"role"`
	AdminRole                  string     `json:"admin_role,omitempty"`
	Permissions                []string   `json:"permissions,omitempty"`
	IsActive                   bool       `json:"is_active"`
	DeactivationReason         string     `json:"deactivation_reason,omitempty"`
	Tier                       string     `json:"tier"`
	MembershipTier             string     `json:"membership_tier"`
	MembershipPaidAt           *time.Time `json:"membership_paid_at,omitempty"`
	MembershipExpiresAt        *time.Time `json:"membership_expires_at,omitempty"`
	ShowMembershipBadge        bool       `json:"show_membership_badge"`
	TotalValueSold             float64    `json:"total_value_sold"`
	NetProfit                  float64    `json:"net_profit,omitempty"`
	BuyerTier                  string     `json:"buyer_tier"`
	AvatarURL                  *string    `json:"avatar_url,omitempty"`
	OTPVerified                bool       `json:"otp_verified"`
	IdentityVerified           bool       `json:"identity_verified"`
	AccountEntityType          string     `json:"account_entity_type"` // INDIVIDUAL, COMPANY, GOVERNMENT, OTHER_LEGALLY_APPROVED_ENTITY
	OrganizationID             *int       `json:"organization_id,omitempty"`
	SellerPreference           string     `json:"seller_preference,omitempty"` // 'sale', 'rent', or 'both'
	Capabilities               []string   `json:"capabilities,omitempty"`      // additive: 'buyer', 'seller', 'landlord', 'renter', 'service_provider', 'advertiser'
	ScopeType                  string     `json:"scope_type,omitempty"`        // 'national' or 'regional'
	ScopeRegion                string     `json:"scope_region,omitempty"`      // 'ALL' or Ethiopian Region
	ScopeValidUntil            *time.Time `json:"scope_valid_until,omitempty"` // temporary assignment window
	ScopeRevokedAt             *time.Time `json:"scope_revoked_at,omitempty"`  // assignment revocation timestamp
	ParentAdminID              *int       `json:"parent_admin_id,omitempty"`
	SaleProductCount           int        `json:"sale_product_count"`
	RentProductCount           int        `json:"rent_product_count"`
	CreatedAt                  time.Time  `json:"created_at"`
	UpdatedAt                  time.Time  `json:"updated_at"`
}

// EffectiveTier returns the unified account membership tier across legacy/new columns.
func (u *User) EffectiveTier() string {
	rank := func(t string) int {
		switch t {
		case "ultra":
			return 3
		case "premium":
			return 2
		case "gold":
			return 1
		default:
			return 0
		}
	}
	best := "normal"
	for _, cand := range []string{u.MembershipTier, u.Tier, u.BuyerTier} {
		if rank(cand) > rank(best) {
			best = cand
		}
	}
	return best
}

// VisibleDisplayName returns the editable public display name safely without exposing LegalName.
func (u *User) VisibleDisplayName() string {
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return u.Name
}

// UserCapability represents an individual additive capability assigned to a user account
type UserCapability struct {
	ID          int                    `json:"id"`
	UserID      int                    `json:"user_id"`
	Capability  string                 `json:"capability"` // buyer, seller, landlord, renter
	Status      string                 `json:"status"`     // active, pending, suspended, revoked
	VerifiedAt  *time.Time             `json:"verified_at,omitempty"`
	ActivatedAt time.Time              `json:"activated_at"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// HasCapability checks if the user possesses an active marketplace capability
func (u *User) HasCapability(cap string) bool {
	for _, c := range u.Capabilities {
		if c == cap {
			return true
		}
	}
	// Backward compatibility fallback: seller role includes buyer and seller capabilities
	if cap == "buyer" {
		return true // all registered accounts are buyers
	}
	if cap == "seller" && u.Role == "seller" {
		return true
	}
	if cap == "landlord" && (u.SellerPreference == "rent" || u.SellerPreference == "both") {
		return true
	}
	return false
}

// MaxAdditionalPhones returns the maximum number of additional phones allowed for a tier
func (u *User) MaxAdditionalPhones() int {
	switch u.EffectiveTier() {
	case "gold":
		return 3
	case "premium", "ultra":
		return -1 // unlimited / high-quota
	default:
		return 0 // normal tier: no additional phones
	}
}

// IsPlatformOwner checks if user is Platform Owner or legacy super admin
func (u *User) IsPlatformOwner() bool {
	return u.Role == "admin" && (u.AdminRole == RolePlatformOwner || u.AdminRole == LegacyRoleSuper)
}

// IsPlatformAdmin checks if user is Platform Admin or Platform Owner
func (u *User) IsPlatformAdmin() bool {
	return u.Role == "admin" && (u.AdminRole == RolePlatformAdmin || u.IsPlatformOwner())
}

// IsSecurityAdmin checks if user is Security Admin or Platform Owner
func (u *User) IsSecurityAdmin() bool {
	return u.Role == "admin" && (u.AdminRole == RoleSecurityAdmin || u.IsPlatformOwner())
}

// IsOperationsAdmin checks if user is Operations Admin or Platform Owner
func (u *User) IsOperationsAdmin() bool {
	return u.Role == "admin" && (u.AdminRole == RoleOperationsAdmin || u.IsPlatformOwner())
}

// RoleDomainPermissions defines role defaults. Explicit database rows override
// these defaults, including explicit revocations for platform owners.
var RoleDomainPermissions = map[string]map[string]bool{
	// ── Department 1: Executive & Strategic Governance ──
	RolePlatformOwner: {
		// Governance has oversight views by default; department permissions must
		// be granted explicitly and can be revoked in admin_permissions.
		"dashboard": true, "analytics": true, "logs": true, "operations": true,
		"admin.approvals.view": true,
	},
	RoleGovComplianceOfficer: {
		"dashboard": true, "operations": true, "logs": true,
		"seller_verification": true, "trust_safety": true, "appeals": true,
		"admin.approvals.view": true, "admin.roles.approve": true,
		"security.policy.approve": true, "accounts.restrictions.approve": true,
		"admin.approvals.decide": true,
	},
	RoleLegalCounsel: {
		"dashboard": true, "trust_safety": true, "appeals": true,
		"seller_verification": true, "logs": true,
	},
	RoleHRDirector: {
		"dashboard": true, "logs": true, "notifications": true, "operations": true,
	},

	// ── Department 2: Cybersecurity, SOC & Trust & Safety ──
	RoleCISO: {
		"dashboard": true, "logs": true, "trust_safety": true,
		"operations": true, "notifications": true,
		"admin.approvals.view": true, "security.policy.request": true,
		"accounts.restrictions.approve": true, "admin.approvals.request": true,
	},
	RoleSecurityAdmin: {
		"dashboard": true, "logs": true, "trust_safety": true,
		"operations": true, "analytics": true,
		"admin.approvals.view": true, "security.policy.approve": true,
		"accounts.restrictions.approve": true, "admin.approvals.decide": true,
	},
	RoleSOCAnalyst: {
		"dashboard": true, "logs": true, "trust_safety": true,
		"operations": true,
	},
	RoleFraudInvestigator: {
		"dashboard": true, "trust_safety": true, "transactions": true, "logs": true,
		"seller_verification": true, "appeals": true,
	},
	RoleComplianceAuditor: {
		"dashboard": true, "logs": true, "transactions": true,
		"profit": true, "operations": true, "finance": true,
		"admin.approvals.view": true, "admin.roles.approve": true,
		"identity.override.approve": true, "platform.data.destroy.approve": true,
		"admin.approvals.decide": true,
	},

	// ── Department 3: Banking, Treasury, Tax & Financial Operations ──
	RoleFinanceDirector: {
		"dashboard": true, "finance": true, "finance:manage": true, "profit": true,
		"transactions": true, "withdrawals": true, "referrals": true, "analytics": true,
		"admin.approvals.view": true, "finance.refunds.approve": true,
		"finance.refunds.execute": true, "finance.adjustments.request": true,
		"admin.approvals.request": true,
		"admin.approvals.decide":  true,
	},
	RoleTransactionAuditor: {
		"dashboard": true, "transactions": true, "profit": true, "withdrawals": true,
		"finance":              true,
		"admin.approvals.view": true, "finance.refunds.approve": true,
		"finance.adjustments.approve": true, "admin.approvals.decide": true,
	},
	RoleTaxController: {
		"dashboard": true, "finance": true, "profit": true, "transactions": true,
		"analytics": true,
	},
	RoleEscrowReconciler: {
		"dashboard": true, "transactions": true, "refunds": true, "withdrawals": true,
		"profit": true,
	},
	RoleFinanceSupportAgent: {
		"dashboard": true, "transactions": true,
	},

	// ── Department 4: VIP Concierge, Premium & Growth Services ──
	RoleVIPAccountDirector: {
		"dashboard": true, "sellers": true, "seller_upgrades": true, "buyer_upgrades": true,
		"premium_users": true, "analytics": true, "referrals": true,
	},
	RoleGoldConcierge: {
		"dashboard": true, "sellers": true, "seller_upgrades": true, "products": true,
		"premium_users": true,
	},
	RolePremiumConcierge: {
		"dashboard": true, "sellers": true, "seller_upgrades": true, "buyer_upgrades": true,
		"products": true, "banners": true, "premium_users": true,
	},
	RoleReferralDirector: {
		"dashboard": true, "referrals": true, "withdrawals": true, "analytics": true,
	},
	RoleRetentionSpecialist: {
		"dashboard": true, "sellers": true, "analytics": true, "category_trends": true,
		"premium_users": true,
	},

	// ── Department 5: Marketplace Operations & KYC Verification ──
	RoleOperationsAdmin: {
		"dashboard": true, "operations": true, "seller_verification": true,
		"appeals": true, "pending": true, "products": true, "sellers": true,
		"admin.approvals.view": true, "accounts.restrictions.request": true,
		"admin.approvals.request": true,
	},
	RoleKYCVerificationOfficer: {
		"dashboard": true, "seller_verification": true, "sellers": true,
		"trust_safety":         true,
		"admin.approvals.view": true, "identity.override.request": true,
		"admin.approvals.request": true,
	},
	RoleProductInspectionOfficer: {
		"dashboard": true, "pending": true, "products": true,
	},
	RoleDisputeRefundOfficer: {
		"dashboard": true, "refunds": true, "transactions": true, "appeals": true,
		"admin.approvals.view": true, "finance.refunds.request": true,
		"admin.approvals.request": true,
	},
	RoleAppealsOfficer: {
		"dashboard": true, "appeals": true, "trust_safety": true, "sellers": true,
	},

	// ── Department 6: Catalog, Taxonomy, Logistics & Support ──
	RolePlatformAdmin: {
		"dashboard": true, "settings": true, "categories": true, "category_trends": true,
		"analytics": true, "locations": true, "banners": true, "notifications": true,
		"operations":           true,
		"admin.approvals.view": true,
	},
	RoleTaxonomyArchitect: {
		"dashboard": true, "categories": true, "category_trends": true, "analytics": true,
	},
	RoleGISLocationSpecialist: {
		"dashboard": true, "locations": true, "analytics": true,
	},
	RoleContentModerator: {
		"dashboard": true, "pending": true, "products": true, "trust_safety": true,
	},
	RoleModerator: {
		"dashboard": true, "pending": true, "products": true, "trust_safety": true,
	},
	RoleCustomerSupportLead: {
		"dashboard": true, "sellers": true, "appeals": true, "products": true,
		"admin.approvals.view": true, "finance.refunds.request": true,
		"admin.approvals.request": true,
	},
	RoleSupportAgent: {
		"dashboard": true, "sellers": true, "appeals": true,
		"admin.approvals.view": true, "finance.refunds.request": true,
		"admin.approvals.request": true,
	},
}

// AllAdminPermissions is the canonical list of page/feature permission keys
// assigned through the admin governance interface and used to resolve the
// effective permissions returned to all administrator accounts.
// Keys are grouped by feature area for the UI.
var AllAdminPermissions = []string{
	// Management
	"dashboard", "pending", "products", "sold",
	// People
	"sellers", "seller_upgrades", "buyer_upgrades", "transactions",
	// Finance (sensitive — off by default for new admins)
	"profit",
	"finance",        // Financial Planning & Analysis (FP&A) view
	"finance:manage", // Financial Planning & Analysis (FP&A) manage assumptions
	"referrals",      // referral management + withdrawals
	"withdrawals",    // alias for referral withdrawal processing
	// Users
	"premium_users",
	// System
	"analytics", "notifications", "locations", "settings", "categories", "category_trends",
	// Audit — all sensitive, off by default
	"logs",
	// Content
	"banners",
	// Operations & Safety (Priority 1 enhancements - off by default)
	"operations",          // Platform operations dashboard, job monitoring
	"seller_verification", // Seller identity and business document verification
	"trust_safety",        // Fraud detection, abuse reports, trust & safety
	"refunds",             // Refund and dispute management
	"appeals",             // Account appeals and recovery
	// Centrally governed high-risk approval workflows. Action permissions are
	// checked against live database authority for each request and decision.
	"admin.approvals.view", "admin.approvals.request", "admin.approvals.decide",
	"finance.refunds.request", "finance.refunds.approve",
	"finance.refunds.execute",
	"finance.payment.investigate", "finance.payment.verify",
	"finance.adjustments.request", "finance.adjustments.approve",
	"admin.roles.request", "admin.roles.approve",
	"security.policy.request", "security.policy.approve",
	"accounts.restrictions.request", "accounts.restrictions.approve",
	"identity.override.request", "identity.override.approve",
	"platform.data.destroy.request", "platform.data.destroy.approve",
	// Development-only controls. These are never in new-admin defaults and
	// backend route registration also requires explicit development config.
	"development.payment.approve", "development.otp.generate",
}

// DefaultAdminPermissions are granted automatically to new normal admins.
// Sensitive keys (profit, logs, transactions, premium_users, referrals, withdrawals) are excluded.
var DefaultAdminPermissions = []string{
	"dashboard", "pending", "products", "sold", "sellers",
	"analytics", "notifications", "locations", "settings", "categories",
}
