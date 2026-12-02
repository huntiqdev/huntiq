package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
)

// MaskNationalID produces a privacy-preserving masked credential representation (e.g., ******1234).
func MaskNationalID(idStr string) string {
	clean := strings.TrimSpace(idStr)
	if len(clean) < 4 {
		return "******"
	}
	suffix := clean[len(clean)-4:]
	return "******" + suffix
}

// HashNationalID computes a one-way deterministic SHA-256 hash for duplicate account detection.
func HashNationalID(idStr string) string {
	clean := strings.ToUpper(strings.TrimSpace(idStr))
	h := sha256.Sum256([]byte(clean))
	return hex.EncodeToString(h[:])
}

// FaydaVerificationRequest represents inbound payload for National ID verification.
type FaydaVerificationRequest struct {
	UserID       int    `json:"user_id"`
	FIN          string `json:"fin"` // Fayda Identification Number
	FullName     string `json:"full_legal_name"`
	Phone        string `json:"phone"`
	ConsentGiven bool   `json:"consent_given"`
	AuthCode     string `json:"auth_code,omitempty"`
}

// FaydaVerificationResponse represents authoritative provider verification response.
type FaydaVerificationResponse struct {
	IsValid          bool                   `json:"is_valid"`
	LegalName        string                 `json:"legal_name"`
	IDMasked         string                 `json:"id_masked"`
	PhoneMatched     bool                   `json:"phone_matched"`
	PhoneMatchStatus string                 `json:"phone_match_status"`
	AuthReference    string                 `json:"auth_reference"`
	Metadata         map[string]interface{} `json:"metadata"`
}

// IdentityVerificationProvider defines the contract for official eKYC verification adapters.
type IdentityVerificationProvider interface {
	VerifyIdentity(ctx context.Context, req *FaydaVerificationRequest) (*FaydaVerificationResponse, error)
	HealthCheck(ctx context.Context) error
	ProviderCode() string
}

// MockFaydaDevProvider is deprecated and disabled for verification approvals to comply with strict NIDP rules.
// Kept solely so type signatures compile while returning honest unavailable status.
type MockFaydaDevProvider struct{}

func NewMockFaydaDevProvider() *MockFaydaDevProvider {
	return &MockFaydaDevProvider{}
}

func (p *MockFaydaDevProvider) ProviderCode() string {
	return "nidp_unconfigured"
}

func (p *MockFaydaDevProvider) HealthCheck(ctx context.Context) error {
	return errors.New("authorized National ID provider credentials required; mock auto-approval disabled")
}

func (p *MockFaydaDevProvider) VerifyIdentity(ctx context.Context, req *FaydaVerificationRequest) (*FaydaVerificationResponse, error) {
	return nil, errors.New("fayda_unavailable: simulated National ID auto-verification is disabled; connect official NIDP provider or submit signed provider callback")
}

// OfficialFaydaOIDCProvider connects to Ethiopia's National ID Program (NIDP) MOSIP eKYC gateway.
type OfficialFaydaOIDCProvider struct {
	clientID     string
	clientSecret string
	endpointURL  string
}

func NewOfficialFaydaOIDCProvider(clientID, clientSecret, endpointURL string) *OfficialFaydaOIDCProvider {
	return &OfficialFaydaOIDCProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		endpointURL:  endpointURL,
	}
}

func (p *OfficialFaydaOIDCProvider) ProviderCode() string {
	return "fayda"
}

func (p *OfficialFaydaOIDCProvider) HealthCheck(ctx context.Context) error {
	if p.endpointURL == "" {
		return errors.New("fayda eKYC endpoint URL is not configured")
	}
	return nil
}

func (p *OfficialFaydaOIDCProvider) VerifyIdentity(ctx context.Context, req *FaydaVerificationRequest) (*FaydaVerificationResponse, error) {
	if p.endpointURL == "" || p.clientID == "" {
		// When official production credentials have not yet been provisioned by NIDP,
		// the account must not be falsely approved.
		return nil, errors.New("fayda_unavailable: official NIDP production connection is pending merchant provisioning")
	}

	// Production eKYC handshake with NIDP OAuth2 / OIDC assertion verification
	// (Moses / OpenID Connect UserInfo exchange with cryptographic JWT signature verification)
	return nil, errors.New("fayda_service_pending: awaiting NIDP production network authorization")
}

// IdentityService orchestrates identity verification, fraud prevention, and audit records.
type IdentityService struct {
	repo     *repository.IdentityRepo
	provider IdentityVerificationProvider
	devMode  bool
}

func NewIdentityService(repo *repository.IdentityRepo, devMode bool) *IdentityService {
	// Never instantiate fake auto-approval MockFaydaDevProvider.
	// Always use honest OfficialFaydaOIDCProvider (returns unavailable/pending when credentials are unconfigured).
	return &IdentityService{
		repo:     repo,
		provider: NewOfficialFaydaOIDCProvider("", "", ""),
		devMode:  devMode,
	}
}

// WithProvider sets a custom verification provider adapter.
func (s *IdentityService) WithProvider(p IdentityVerificationProvider) *IdentityService {
	s.provider = p
	return s
}

// ProcessIndividualIdentityVerification initiates National ID verification honestly without trusting manually typed legal names.
func (s *IdentityService) ProcessIndividualIdentityVerification(ctx context.Context, req *FaydaVerificationRequest) (*models.IdentityVerification, error) {
	if req.UserID <= 0 {
		return nil, errors.New("invalid user ID")
	}
	cleanFIN := strings.ReplaceAll(strings.TrimSpace(req.FIN), " ", "")
	if len(cleanFIN) != 12 {
		return nil, errors.New("national identity credential (FIN) must be 12 digits")
	}
	for _, ch := range cleanFIN {
		if ch < '0' || ch > '9' {
			return nil, errors.New("national identity credential (FIN) must contain digits only")
		}
	}
	if !req.ConsentGiven {
		return nil, errors.New("explicit consent to identity verification and data processing is required")
	}

	finHash := HashNationalID(cleanFIN)
	finMasked := MaskNationalID(cleanFIN)

	res, err := s.provider.VerifyIdentity(ctx, req)
	if err != nil {
		log.Printf("[IdentityService] Official NIDP provider unavailable/pending for user %d: %v", req.UserID, err)
		pendingVerification := &models.IdentityVerification{
			UserID:               req.UserID,
			ProviderCode:         s.provider.ProviderCode(),
			CredentialType:       "national_id",
			CredentialIDHash:     finHash,
			IDMasked:             finMasked,
			FullLegalName:        "", // Never persist user-typed legal name as authoritative
			PhoneMatched:         false,
			PhoneMatchStatus:     "pending_provider",
			AuthReference:        fmt.Sprintf("PENDING-%d", time.Now().UnixNano()),
			Status:               models.IdentityStatusPending,
			ConsentRecorded:      true,
			ConsentTimestamp:     time.Now(),
			VerificationMetadata: map[string]interface{}{"provider_status": "unavailable", "detail": err.Error()},
		}
		_ = s.repo.CreateIdentityVerification(ctx, pendingVerification)
		return pendingVerification, fmt.Errorf("official National ID provider unavailable/pending: %w", err)
	}

	now := time.Now()
	status := models.IdentityStatusPending
	if res.IsValid {
		status = models.IdentityStatusVerified
	}

	verification := &models.IdentityVerification{
		UserID:               req.UserID,
		ProviderCode:         s.provider.ProviderCode(),
		CredentialType:       "national_id",
		CredentialIDHash:     finHash,
		IDMasked:             res.IDMasked,
		FullLegalName:        res.LegalName,
		PhoneMatched:         res.PhoneMatched,
		PhoneMatchStatus:     res.PhoneMatchStatus,
		AuthReference:        res.AuthReference,
		Status:               status,
		ConsentRecorded:      true,
		ConsentTimestamp:     now,
		VerificationMetadata: res.Metadata,
		VerifiedAt:           &now,
	}

	if err := s.repo.CreateIdentityVerification(ctx, verification); err != nil {
		return nil, fmt.Errorf("failed to store identity verification record: %w", err)
	}

	return verification, nil
}

// GetUserIdentityVerification fetches the verification record for a user.
func (s *IdentityService) GetUserIdentityVerification(ctx context.Context, userID int) (*models.IdentityVerification, error) {
	return s.repo.GetIdentityVerificationByUserID(ctx, userID)
}

// RecordVerifiedPhone stores an OTP-verified phone record tied to integrated KYC tier upgrades.
func (s *IdentityService) RecordVerifiedPhone(ctx context.Context, userID int, phone, purpose string) error {
	return s.repo.RecordVerifiedPhone(ctx, userID, phone, purpose)
}

// GetUpgradeKYCRequirements returns National ID, carry-over pass, and integrated phone requirements for a tier upgrade.
func (s *IdentityService) GetUpgradeKYCRequirements(ctx context.Context, userID int, track, targetTier string) (*models.UpgradeKYCRequirements, error) {
	return s.repo.GetUpgradeKYCRequirements(ctx, userID, track, targetTier)
}

// ValidateUpgradeKYC strictly enforces:
// 1. Both Gold and Premium upgrades require verified National ID.
// 2. Gold -> Premium carries over an existing verified Gold National ID pass seamlessly.
// 3. Starting directly/fresh on Premium (not from Gold) ALSO requires integrated phone OTP verification.
func (s *IdentityService) ValidateUpgradeKYC(ctx context.Context, userID int, track, targetTier, candidatePhone string) (*models.UpgradeKYCRequirements, error) {
	req, err := s.repo.GetUpgradeKYCRequirements(ctx, userID, track, targetTier)
	if err != nil {
		return nil, err
	}
	targetClean := strings.ToLower(strings.TrimSpace(targetTier))
	if targetClean != "gold" && targetClean != "premium" && targetClean != "ultra" {
		return req, errors.New("target_tier must be 'gold', 'premium', or 'ultra'")
	}
	tierRank := map[string]int{"normal": 0, "gold": 1, "premium": 2, "ultra": 3}
	if tierRank[targetClean] <= tierRank[strings.ToLower(strings.TrimSpace(req.CurrentTier))] {
		return req, fmt.Errorf("you are already on %s tier or higher", req.CurrentTier)
	}
	if !req.HasVerifiedNationalID {
		return req, apperrors.KYCNationalIDRequired(targetClean)
	}
	if req.RequiresIntegratedPhone && !req.HasIntegratedPhoneVerified {
		return req, apperrors.KYCIntegratedPhoneRequired()
	}
	return req, nil
}

// ResolveException allows authorized KYC Verification Officers to approve or reject escalated identity verifications.
func (s *IdentityService) ResolveException(ctx context.Context, id int64, status string, reviewerID int, reason string) error {
	if status != models.IdentityStatusVerified && status != models.IdentityStatusRejected {
		return errors.New("invalid decision status: must be 'verified' or 'rejected'")
	}
	if strings.TrimSpace(reason) == "" {
		return errors.New("documented review reason is required")
	}
	return s.repo.UpdateIdentityStatus(ctx, id, status, reviewerID, reason)
}

// ListPendingVerifications lists pending identity records for administrative review.
func (s *IdentityService) ListPendingVerifications(ctx context.Context, limit, offset int) ([]models.IdentityVerification, int, error) {
	return s.repo.ListPendingIdentityVerifications(ctx, limit, offset)
}
