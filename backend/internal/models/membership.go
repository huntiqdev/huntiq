package models

import "time"

type MembershipPlan struct {
	TierCode              string    `json:"tier_code"`
	TierRank              int       `json:"tier_rank"`
	DisplayName           string    `json:"display_name"`
	Description           string    `json:"description"`
	MonthlyPriceETB       float64   `json:"monthly_price_etb"`
	YearlyPriceETB        float64   `json:"yearly_price_etb"`
	RequiresNationalID    bool      `json:"requires_national_id"`
	RequiresNationalIDOTP bool      `json:"requires_national_id_otp"`
	RequiresPayment       bool      `json:"requires_payment"`
	BadgeLabel            string    `json:"badge_label"`
	BadgeColor            string    `json:"badge_color"`
	IsActive              bool      `json:"is_active"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type MembershipEntitlement struct {
	ID           int       `json:"id"`
	TierCode     string    `json:"tier_code"`
	FeatureKey   string    `json:"feature_key"`
	BoolValue    *bool     `json:"bool_value,omitempty"`
	IntValue     *int      `json:"int_value,omitempty"`
	NumericValue *float64  `json:"numeric_value,omitempty"`
	TextValue    *string   `json:"text_value,omitempty"`
	Description  string    `json:"description"`
	UpdatedBy    *int      `json:"updated_by,omitempty"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AccountEntitlements struct {
	UserID                     int                    `json:"user_id"`
	MembershipTier             string                 `json:"membership_tier"`
	TierRank                   int                    `json:"tier_rank"`
	NextProgressiveTier        *string                `json:"next_progressive_tier"`
	DisplayName                string                 `json:"display_name"`
	LegalName                  *string                `json:"legal_name,omitempty"`
	LegalNameVerifiedAt        *time.Time             `json:"legal_name_verified_at,omitempty"`
	IdentityVerificationStatus string                 `json:"identity_verification_status"`
	ShowMembershipBadge        bool                   `json:"show_membership_badge"`
	Capabilities               []string               `json:"capabilities"`
	Limits                     map[string]int         `json:"limits"`
	Rates                      map[string]float64     `json:"rates"`
	Features                   map[string]bool        `json:"features"`
	RawEntitlements            map[string]interface{} `json:"raw_entitlements,omitempty"`
}

type MembershipUpgradeTransaction struct {
	ID                int        `json:"id"`
	UpgradeUID        string     `json:"upgrade_uid"`
	IdempotencyKey    string     `json:"idempotency_key"`
	UserID            int        `json:"user_id"`
	UserName          string     `json:"user_name,omitempty"`
	UserPhone         string     `json:"user_phone,omitempty"`
	FromTier          string     `json:"from_tier"`
	ToTier            string     `json:"to_tier"`
	Status            string     `json:"status"`
	Amount            float64    `json:"amount"`
	Currency          string     `json:"currency"`
	DurationDays      int        `json:"duration_days"`
	PaymentOrderID    string     `json:"payment_order_id,omitempty"`
	IdentitySessionID *int       `json:"identity_session_id,omitempty"`
	ProviderCode      string     `json:"provider_code,omitempty"`
	FailureReason     string     `json:"failure_reason,omitempty"`
	InitiatedIP       string     `json:"initiated_ip,omitempty"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
	ExpiresAt         time.Time  `json:"expires_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type IdentityVerificationSession struct {
	ID                           int        `json:"id"`
	SessionUID                   string     `json:"session_uid"`
	UserID                       int        `json:"user_id"`
	TargetTier                   string     `json:"target_tier"`
	ProviderCode                 string     `json:"provider_code"`
	CredentialType               string     `json:"credential_type"`
	CredentialIDHash             string     `json:"-"`
	CredentialIDEncrypted        string     `json:"-"`
	IDMasked                     string     `json:"id_masked"`
	ConsentRecorded              bool       `json:"consent_recorded"`
	ConsentTimestamp             *time.Time `json:"consent_timestamp,omitempty"`
	ProviderTxID                 string     `json:"provider_tx_id,omitempty"`
	RequestNonce                 string     `json:"request_nonce,omitempty"`
	SignatureVerified            bool       `json:"signature_verified"`
	Status                       string     `json:"status"`
	ProviderRegisteredPhoneHash  string     `json:"-"`
	ProviderRegisteredPhoneMasked string    `json:"provider_registered_phone_masked,omitempty"`
	PhoneMatchStatus             string     `json:"phone_match_status"`
	RetrievedLegalName           string     `json:"retrieved_legal_name,omitempty"`
	RawResponseEncrypted         string     `json:"-"`
	FailureReason                string     `json:"failure_reason,omitempty"`
	ExpiresAt                    time.Time  `json:"expires_at"`
	VerifiedAt                   *time.Time `json:"verified_at,omitempty"`
	CreatedAt                    time.Time  `json:"created_at"`
	UpdatedAt                    time.Time  `json:"updated_at"`
}

type NationalIDOTPSession struct {
	ID                  int        `json:"id"`
	SessionUID          string     `json:"session_uid"`
	UserID              int        `json:"user_id"`
	IdentitySessionID   *int       `json:"identity_session_id,omitempty"`
	Purpose             string     `json:"purpose"`
	ProviderCode        string     `json:"provider_code"`
	ProviderPhoneHash   string     `json:"-"`
	ProviderPhoneMasked string     `json:"provider_phone_masked"`
	CodeHash            string     `json:"-"`
	Attempts            int        `json:"attempts"`
	MaxAttempts         int        `json:"max_attempts"`
	Status              string     `json:"status"`
	Used                bool       `json:"used"`
	LockedUntil         *time.Time `json:"locked_until,omitempty"`
	ExpiresAt           time.Time  `json:"expires_at"`
	VerifiedAt          *time.Time `json:"verified_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
}

type PhoneReconciliationSession struct {
	ID                       int        `json:"id"`
	ReconciliationUID        string     `json:"reconciliation_uid"`
	UserID                   int        `json:"user_id"`
	IdentitySessionID        int        `json:"identity_session_id"`
	OldPhone                 string     `json:"old_phone"`
	NewProviderPhoneMasked   string     `json:"new_provider_phone_masked"`
	NewProviderPhoneEncrypted string    `json:"-"`
	NewProviderPhoneHash     string     `json:"-"`
	OldPhoneVerifiedAt       *time.Time `json:"old_phone_verified_at,omitempty"`
	ProviderPhoneVerifiedAt  *time.Time `json:"provider_phone_verified_at,omitempty"`
	Status                   string     `json:"status"`
	ConflictUserID           *int       `json:"conflict_user_id,omitempty"`
	FailureReason            string     `json:"failure_reason,omitempty"`
	ExpiresAt                time.Time  `json:"expires_at"`
	CompletedAt              *time.Time `json:"completed_at,omitempty"`
	CreatedAt                time.Time  `json:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at"`
}

type PhoneChangeRecord struct {
	ID                int       `json:"id"`
	UserID            int       `json:"user_id"`
	OldPhone          string    `json:"old_phone"`
	NewPhone          string    `json:"new_phone"`
	Reason            string    `json:"reason"`
	ReconciliationUID string    `json:"reconciliation_uid,omitempty"`
	ActorUserID       *int      `json:"actor_user_id,omitempty"`
	ActorIP           string    `json:"actor_ip,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}
