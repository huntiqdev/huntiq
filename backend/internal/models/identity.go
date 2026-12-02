package models

import "time"

const (
	IdentityStatusPending   = "pending"
	IdentityStatusVerified  = "verified"
	IdentityStatusRejected  = "rejected"
	IdentityStatusEscalated = "escalated"
	IdentityStatusExpired   = "expired"
)

// IdentityVerification records official national identity (e.g. Fayda) verification audits.
type IdentityVerification struct {
	ID                   int64                  `json:"id"`
	UserID               int                    `json:"user_id"`
	ProviderCode         string                 `json:"provider_code"` // fayda, manual_review
	CredentialType       string                 `json:"credential_type"` // national_id, passport, kebele_id
	CredentialIDHash     string                 `json:"-"` // SHA-256 hash for deduplication
	IDMasked             string                 `json:"id_masked"` // Masked identifier (e.g. ******1234)
	FullLegalName        string                 `json:"full_legal_name"`
	PhoneMatched         bool                   `json:"phone_matched"`
	PhoneMatchStatus     string                 `json:"phone_match_status"` // verified, unsupported_by_provider, mismatch
	AuthReference        string                 `json:"auth_reference"`
	Status               string                 `json:"status"` // pending, verified, rejected, escalated, expired
	ConsentRecorded      bool                   `json:"consent_recorded"`
	ConsentTimestamp     time.Time              `json:"consent_timestamp"`
	VerificationMetadata map[string]interface{} `json:"verification_metadata,omitempty"`
	ExceptionReason      *string                `json:"exception_reason,omitempty"`
	ReviewedBy           *int                   `json:"reviewed_by,omitempty"`
	VerifiedAt           *time.Time             `json:"verified_at,omitempty"`
	ExpiresAt            *time.Time             `json:"expires_at,omitempty"`
	CreatedAt            time.Time              `json:"created_at"`
	UpdatedAt            time.Time              `json:"updated_at"`
}

// UploadEligibility reports whether a seller may create/upload a new listing or must pay first after deletion.
type UploadEligibility struct {
	CanUpload               bool    `json:"can_upload"`
	PaymentRequired         bool    `json:"payment_required"`
	DeletedListingsCount    int     `json:"deleted_listings_count"`
	PaidUploadCredits       int     `json:"paid_upload_credits"`
	Tier                    string  `json:"tier"`
	UploadFeeETB            float64 `json:"upload_fee_etb"`
	ReuploadPaymentRequired bool    `json:"reupload_payment_required"`
	Message                 string  `json:"message,omitempty"`
}

// UpgradeKYCRequirements describes authoritative National ID + integrated phone gates for tier upgrades.
type UpgradeKYCRequirements struct {
	Track                      string   `json:"track"` // "seller" or "buyer"
	CurrentTier                string   `json:"current_tier"`
	TargetTier                 string   `json:"target_tier"`
	AccountPhone               string   `json:"account_phone"`
	RequiresNationalID         bool     `json:"requires_national_id"`
	HasVerifiedNationalID      bool     `json:"has_verified_national_id"`
	CanCarryOverNationalID     bool     `json:"can_carry_over_national_id"`
	NationalIDMasked           string   `json:"national_id_masked,omitempty"`
	FullLegalName              string   `json:"full_legal_name,omitempty"`
	IdentityAuthReference      string   `json:"identity_auth_reference,omitempty"`
	IdentityProviderCode       string   `json:"identity_provider_code,omitempty"`
	IdentityVerifiedAt         *string  `json:"identity_verified_at,omitempty"`
	RequiresIntegratedPhone    bool     `json:"requires_integrated_phone"`
	HasIntegratedPhoneVerified bool     `json:"has_integrated_phone_verified"`
	IntegratedVerifiedPhone    string   `json:"integrated_verified_phone,omitempty"`
	IsEligibleToCheckout       bool     `json:"is_eligible_to_checkout"`
	MissingRequirements        []string `json:"missing_requirements"`
}

