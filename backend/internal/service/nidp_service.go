package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/your-org/used-tools-marketplace/internal/config"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/internal/security"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
	"github.com/your-org/used-tools-marketplace/pkg/validations"
)

// OfficialNIDPAdapter defines the integration contract with an authorized Ethiopian National ID provider.
type OfficialNIDPAdapter interface {
	ProviderCode() string
	IsConfigured() bool
	InitiateVerification(ctx context.Context, userID int, fin, nonce, callbackURL string) (*NIDPInitiateResponse, error)
	VerifyWebhookSignature(rawBody []byte, signature string) error
}

type NIDPInitiateResponse struct {
	Available       bool   `json:"available"`
	Status          string `json:"status"` // awaiting_provider_otp | pending | unavailable
	ProviderTxID    string `json:"provider_tx_id,omitempty"`
	RedirectURL     string `json:"redirect_url,omitempty"`
	Message         string `json:"message"`
}

type OfficialEthiopianNIDPAdapter struct {
	enabled       bool
	endpoint      string
	clientID      string
	clientSecret  string
	webhookSecret string
	httpClient    *http.Client
}

func NewOfficialEthiopianNIDPAdapter(cfg *config.Config) *OfficialEthiopianNIDPAdapter {
	timeout := 15 * time.Second
	if cfg != nil && cfg.NIDPTimeoutSec > 0 {
		timeout = time.Duration(cfg.NIDPTimeoutSec) * time.Second
	}
	adapter := &OfficialEthiopianNIDPAdapter{
		httpClient: &http.Client{Timeout: timeout},
	}
	if cfg != nil {
		adapter.enabled = cfg.NIDPEnabled
		adapter.endpoint = strings.TrimSpace(cfg.NIDPEndpoint)
		adapter.clientID = strings.TrimSpace(cfg.NIDPClientID)
		adapter.clientSecret = strings.TrimSpace(cfg.NIDPClientSecret)
		adapter.webhookSecret = strings.TrimSpace(cfg.NIDPWebhookSecret)
	}
	return adapter
}

func (a *OfficialEthiopianNIDPAdapter) ProviderCode() string {
	return "nidp_fayda_official"
}

func (a *OfficialEthiopianNIDPAdapter) IsConfigured() bool {
	return a.enabled && a.endpoint != "" && a.clientID != "" && a.clientSecret != ""
}

func (a *OfficialEthiopianNIDPAdapter) InitiateVerification(ctx context.Context, userID int, fin, nonce, callbackURL string) (*NIDPInitiateResponse, error) {
	if !a.IsConfigured() {
		return &NIDPInitiateResponse{
			Available: false,
			Status:    "unavailable",
			Message:   "Authorized Ethiopian National ID provider credentials/endpoint are not configured in this environment. Session saved as unavailable/pending without simulated approval.",
		}, nil
	}

	// Production HTTP exchange with authorized NIDP OIDC / eKYC initiation endpoint
	payload := map[string]interface{}{
		"client_id":    a.clientID,
		"fin":          fin,
		"nonce":        nonce,
		"callback_url": callbackURL,
		"purpose":      "kyc_identity_verification",
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(a.endpoint, "/")+"/verify/initiate", strings.NewReader(string(raw)))
	if err != nil {
		return &NIDPInitiateResponse{
			Available: false,
			Status:    "unavailable",
			Message:   "Failed to build authorized National ID provider request.",
		}, nil
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.clientSecret)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return &NIDPInitiateResponse{
			Available: false,
			Status:    "unavailable",
			Message:   fmt.Sprintf("Authorized National ID provider unreachable: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	var body struct {
		ProviderTxID string `json:"provider_tx_id"`
		RedirectURL  string `json:"redirect_url"`
		Status       string `json:"status"`
		Message      string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || resp.StatusCode >= 400 {
		return &NIDPInitiateResponse{
			Available: false,
			Status:    "pending",
			Message:   "Authorized National ID provider did not accept immediate session initiation.",
		}, nil
	}
	return &NIDPInitiateResponse{
		Available:    true,
		Status:       "awaiting_provider_otp",
		ProviderTxID: body.ProviderTxID,
		RedirectURL:  body.RedirectURL,
		Message:      body.Message,
	}, nil
}

func (a *OfficialEthiopianNIDPAdapter) VerifyWebhookSignature(rawBody []byte, signature string) error {
	if a.webhookSecret == "" {
		return apperrors.NIDPUnavailable("NIDP_WEBHOOK_SECRET is not configured: rejecting unverified identity callback (fail-closed)")
	}
	sig := strings.TrimSpace(strings.TrimPrefix(signature, "sha256="))
	if sig == "" {
		return errors.New("missing cryptographic signature header on National ID callback")
	}
	mac := hmac.New(sha256.New, []byte(a.webhookSecret))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(strings.ToLower(sig)), []byte(expected)) {
		return errors.New("invalid National ID provider cryptographic webhook signature")
	}
	return nil
}

func (s *NIDPService) GetLatestSession(ctx context.Context, userID int) (*models.IdentityVerificationSession, error) {
	return s.repo.GetLatestIdentitySessionByUser(ctx, userID)
}

func (s *NIDPService) GetActiveReconciliation(ctx context.Context, userID int) (*models.PhoneReconciliationSession, error) {
	return s.repo.GetActiveReconciliationByUser(ctx, userID)
}

// ComputeCallbackHMAC is a helper to produce valid HMAC-SHA256 signatures for configured secrets.
func ComputeCallbackHMAC(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

type NIDPService struct {
	repo       *repository.NIDPRepo
	userRepo   *repository.UserRepo
	normalOTP  *NormalSMSOTPService
	nidOTP     *NationalIDOTPService
	adapter    OfficialNIDPAdapter
	crypto     *security.OTPCrypto
	appBaseURL string
}

func NewNIDPService(
	repo *repository.NIDPRepo,
	userRepo *repository.UserRepo,
	normalOTP *NormalSMSOTPService,
	nidOTP *NationalIDOTPService,
	adapter OfficialNIDPAdapter,
	crypto *security.OTPCrypto,
	appBaseURL string,
) *NIDPService {
	return &NIDPService{
		repo:       repo,
		userRepo:   userRepo,
		normalOTP:  normalOTP,
		nidOTP:     nidOTP,
		adapter:    adapter,
		crypto:     crypto,
		appBaseURL: appBaseURL,
	}
}

type InitiateIdentityRequest struct {
	UserID         int
	FIN            string
	CredentialType string
	TargetTier     string
	ConsentGiven   bool
	ActorIP        string
}

type InitiateIdentityResult struct {
	Session        *models.IdentityVerificationSession `json:"session"`
	ProviderStatus string                              `json:"provider_status"`
	Message        string                              `json:"message"`
	RedirectURL    string                              `json:"redirect_url,omitempty"`
}

// InitiateIdentityVerification validates FIN + explicit consent and initiates a session with the official National ID provider.
// Never accepts manually typed legal names; never fakes successful verification when provider credentials are absent.
func (s *NIDPService) InitiateIdentityVerification(ctx context.Context, req InitiateIdentityRequest) (*InitiateIdentityResult, error) {
	if !req.ConsentGiven {
		return nil, errors.New("explicit user consent is required for National ID verification")
	}
	cleanFIN := strings.ReplaceAll(strings.TrimSpace(req.FIN), " ", "")
	if len(cleanFIN) != 12 {
		return nil, errors.New("National ID (FIN) must be 12 digits")
	}
	for _, r := range cleanFIN {
		if r < '0' || r > '9' {
			return nil, errors.New("National ID (FIN) must contain digits only")
		}
	}
	if s.crypto == nil {
		return nil, errors.New("identity encryption service unavailable")
	}

	targetTier := strings.ToLower(strings.TrimSpace(req.TargetTier))
	if targetTier == "" {
		targetTier = "gold"
	}
	credType := strings.ToUpper(strings.TrimSpace(req.CredentialType))
	if credType == "" {
		credType = "FIN"
	}

	uidHex, err := security.RandomHexToken(12)
	if err != nil {
		return nil, err
	}
	nonce, err := security.RandomHexToken(16)
	if err != nil {
		return nil, err
	}
	sessionUID := "NID-SESS-" + strings.ToUpper(uidHex)
	credHash := s.crypto.HashIdentifier("nidp_fin", cleanFIN)
	credEncrypted, err := s.crypto.EncryptOTP(cleanFIN)
	if err != nil {
		return nil, err
	}
	idMasked := strings.Repeat("*", 8) + cleanFIN[8:]
	now := time.Now()

	callbackURL := strings.TrimRight(s.appBaseURL, "/") + "/api/identity/callback"
	initResp, err := s.adapter.InitiateVerification(ctx, req.UserID, cleanFIN, nonce, callbackURL)
	if err != nil {
		return nil, err
	}

	sessStatus := initResp.Status
	if sessStatus == "" {
		sessStatus = "unavailable"
	}

	sess := &models.IdentityVerificationSession{
		SessionUID:            sessionUID,
		UserID:                req.UserID,
		TargetTier:            targetTier,
		ProviderCode:          s.adapter.ProviderCode(),
		CredentialType:        credType,
		CredentialIDHash:      credHash,
		CredentialIDEncrypted: credEncrypted,
		IDMasked:              idMasked,
		ConsentRecorded:       true,
		ConsentTimestamp:      &now,
		ProviderTxID:          initResp.ProviderTxID,
		RequestNonce:          nonce,
		SignatureVerified:     false,
		Status:                sessStatus,
		PhoneMatchStatus:      "pending",
		FailureReason:         "",
		ExpiresAt:             now.Add(30 * time.Minute),
	}
	if sessStatus == "unavailable" {
		sess.FailureReason = initResp.Message
	}

	if err := s.repo.CreateIdentitySession(ctx, sess); err != nil {
		return nil, err
	}

	// Keep user's identity_verification_status accurate (NEVER 'verified' on unconfigured/unavailable)
	_ = s.repo.UpdateUserIdentityStatus(ctx, req.UserID, sessStatus)

	uid := req.UserID
	_ = s.repo.LogIdentityAudit(ctx, &uid, &sess.ID, "IDENTITY_INITIATED", s.adapter.ProviderCode(), sessStatus, map[string]interface{}{
		"session_uid":      sessionUID,
		"id_masked":        idMasked,
		"provider_status":  initResp.Status,
		"provider_enabled": s.adapter.IsConfigured(),
	}, &uid, req.ActorIP)

	return &InitiateIdentityResult{
		Session:        sess,
		ProviderStatus: initResp.Status,
		Message:        initResp.Message,
		RedirectURL:    initResp.RedirectURL,
	}, nil
}

type ProviderCallbackPayload struct {
	SessionUID      string `json:"session_uid"`
	ProviderTxID    string `json:"provider_tx_id"`
	RequestNonce    string `json:"nonce"`
	Status          string `json:"status"` // verified | rejected | failed
	LegalName       string `json:"legal_name"`
	RegisteredPhone string `json:"registered_phone"`
	FailureReason   string `json:"failure_reason,omitempty"`
}

type ProviderCallbackResult struct {
	Session                   *models.IdentityVerificationSession `json:"session"`
	NextStep                  string                              `json:"next_step"` // national_id_otp | phone_reconciliation | rejected
	ReconciliationSession     *models.PhoneReconciliationSession  `json:"reconciliation_session,omitempty"`
	NationalIDOTPSession      *models.NationalIDOTPSession        `json:"national_id_otp_session,omitempty"`
	Message                   string                              `json:"message"`
}

// ProcessVerifiedCallback processes a cryptographically signed NIDP callback, extracts legal_name and provider phone,
// detects same-phone vs different-phone reconciliation, and dispatches isolated National ID OTP ONLY to the provider phone.
func (s *NIDPService) ProcessVerifiedCallback(ctx context.Context, rawBody []byte, signature, actorIP string) (*ProviderCallbackResult, error) {
	if err := s.adapter.VerifyWebhookSignature(rawBody, signature); err != nil {
		return nil, err
	}
	var payload ProviderCallbackPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return nil, fmt.Errorf("malformed National ID callback JSON: %w", err)
	}
	if strings.TrimSpace(payload.SessionUID) == "" || strings.TrimSpace(payload.ProviderTxID) == "" {
		return nil, errors.New("session_uid and provider_tx_id are required in provider callback")
	}

	existingSess, err := s.repo.GetIdentitySessionByUID(ctx, payload.SessionUID)
	if err != nil {
		return nil, errors.New("identity verification session not found")
	}
	if existingSess.RequestNonce != "" && payload.RequestNonce != "" && existingSess.RequestNonce != payload.RequestNonce {
		return nil, errors.New("nonce mismatch on National ID provider callback")
	}

	user, err := s.userRepo.GetByID(ctx, existingSess.UserID)
	if err != nil {
		return nil, errors.New("account owner not found")
	}

	if strings.ToLower(strings.TrimSpace(payload.Status)) != "verified" {
		reason := payload.FailureReason
		if reason == "" {
			reason = "National ID provider rejected verification"
		}
		_ = s.repo.RejectIdentitySession(ctx, existingSess.ID, existingSess.UserID, reason)
		uid := existingSess.UserID
		_ = s.repo.LogIdentityAudit(ctx, &uid, &existingSess.ID, "PROVIDER_CALLBACK_REJECTED", s.adapter.ProviderCode(), "rejected", map[string]interface{}{"reason": reason}, nil, actorIP)
		return &ProviderCallbackResult{
			Session:  existingSess,
			NextStep: "rejected",
			Message:  reason,
		}, nil
	}

	if strings.TrimSpace(payload.LegalName) == "" {
		return nil, errors.New("official provider response omitted legal_name")
	}
	pr := validations.ValidateEthiopianPhone(payload.RegisteredPhone)
	if !pr.Valid {
		return nil, errors.New("official provider response did not contain a valid Ethiopian registered phone")
	}

	provPhoneNorm := pr.Normalized
	provPhoneMasked := MaskPhoneNumber(provPhoneNorm)
	provPhoneHash := s.crypto.HashIdentifier("nidp_phone", provPhoneNorm)
	rawEnc, _ := s.crypto.EncryptOTP(string(rawBody))

	// Normalize user's current HUNTIQ phone for exact comparison
	acctPR := validations.ValidateEthiopianPhone(user.Phone)
	acctNorm := user.Phone
	if acctPR.Valid {
		acctNorm = acctPR.Normalized
	}

	samePhone := (acctNorm == provPhoneNorm)
	if samePhone {
		updatedSess, err := s.repo.RecordProviderCallbackResult(
			ctx, existingSess.SessionUID, s.adapter.ProviderCode(), payload.ProviderTxID, payload.RequestNonce,
			strings.TrimSpace(payload.LegalName), provPhoneHash, provPhoneMasked, rawEnc,
			"awaiting_provider_otp", "matched", acctNorm,
		)
		if err != nil {
			return nil, err
		}

		// Dispatch isolated National ID OTP ONLY to the provider-registered phone
		otpSess, err := s.nidOTP.SendProviderBoundOTP(ctx, user.ID, &updatedSess.ID, "national_id_verification", s.adapter.ProviderCode(), provPhoneNorm, provPhoneMasked)
		if err != nil {
			return nil, err
		}
		uid := user.ID
		_ = s.repo.LogIdentityAudit(ctx, &uid, &updatedSess.ID, "PROVIDER_PHONE_MATCHED_OTP_SENT", s.adapter.ProviderCode(), "awaiting_provider_otp", map[string]interface{}{
			"otp_session_uid": otpSess.SessionUID,
			"phone_masked":    provPhoneMasked,
		}, nil, actorIP)

		return &ProviderCallbackResult{
			Session:              updatedSess,
			NextStep:             "national_id_otp",
			NationalIDOTPSession: otpSess,
			Message:              "National ID provider verified details. Enter the OTP sent strictly to your provider-registered phone (" + provPhoneMasked + ").",
		}, nil
	}

	// Phone mismatch -> require authenticated Phone Reconciliation flow! Never silently overwrite!
	updatedSess, err := s.repo.RecordProviderCallbackResult(
		ctx, existingSess.SessionUID, s.adapter.ProviderCode(), payload.ProviderTxID, payload.RequestNonce,
		strings.TrimSpace(payload.LegalName), provPhoneHash, provPhoneMasked, rawEnc,
		"reconciliation_required", "mismatch_reconciliation_required", acctNorm,
	)
	if err != nil {
		return nil, err
	}

	reconUIDToken, err := security.RandomHexToken(12)
	if err != nil {
		return nil, err
	}
	provPhoneEnc, err := s.crypto.EncryptOTP(provPhoneNorm)
	if err != nil {
		return nil, err
	}
	recon := &models.PhoneReconciliationSession{
		ReconciliationUID:         "RECON-" + strings.ToUpper(reconUIDToken),
		UserID:                    user.ID,
		IdentitySessionID:         updatedSess.ID,
		OldPhone:                  acctNorm,
		NewProviderPhoneMasked:    provPhoneMasked,
		NewProviderPhoneEncrypted: provPhoneEnc,
		NewProviderPhoneHash:      provPhoneHash,
		Status:                    "pending",
		ExpiresAt:                 time.Now().Add(30 * time.Minute),
	}
	if err := s.repo.CreatePhoneReconciliationSession(ctx, recon); err != nil {
		return nil, err
	}

	// Send System #2 National ID OTP ONLY to the provider-registered phone (for reconciliation step)
	otpSess, err := s.nidOTP.SendProviderBoundOTP(ctx, user.ID, &updatedSess.ID, "phone_reconciliation_provider", s.adapter.ProviderCode(), provPhoneNorm, provPhoneMasked)
	if err != nil {
		return nil, err
	}
	// Send System #1 Normal SMS OTP to user's existing HUNTIQ phone (purpose=phone_change)
	_ = s.normalOTP.SendPhoneOTP(ctx, acctNorm, "phone_change", user.Role, actorIP, &user.ID)

	uid := user.ID
	_ = s.repo.LogIdentityAudit(ctx, &uid, &updatedSess.ID, "PHONE_RECONCILIATION_INITIATED", s.adapter.ProviderCode(), "reconciliation_required", map[string]interface{}{
		"reconciliation_uid": recon.ReconciliationUID,
		"old_phone_masked":   MaskPhoneNumber(acctNorm),
		"new_phone_masked":   provPhoneMasked,
	}, nil, actorIP)

	return &ProviderCallbackResult{
		Session:               updatedSess,
		NextStep:              "phone_reconciliation",
		ReconciliationSession: recon,
		NationalIDOTPSession:  otpSess,
		Message:               "Your National ID phone (" + provPhoneMasked + ") differs from your HUNTIQ phone. Verify OTPs on both numbers to reconcile safely.",
	}, nil
}

// VerifyNationalIDOTP completes the same-phone National ID OTP verification step and updates LegalName safely.
func (s *NIDPService) VerifyNationalIDOTP(ctx context.Context, userID int, identitySessionUID, otpSessionUID, code, actorIP string) (*models.IdentityVerificationSession, error) {
	sess, err := s.repo.GetIdentitySessionByUID(ctx, identitySessionUID)
	if err != nil || sess.UserID != userID {
		return nil, errors.New("identity verification session not found")
	}
	if sess.Status != "awaiting_provider_otp" {
		return nil, fmt.Errorf("identity session is in %s state and cannot accept OTP completion", sess.Status)
	}
	if _, err := s.nidOTP.VerifyProviderBoundOTP(ctx, userID, otpSessionUID, "national_id_verification", code); err != nil {
		return nil, err
	}
	if err := s.repo.CompleteIdentityVerification(ctx, identitySessionUID); err != nil {
		return nil, err
	}
	_ = s.repo.LogIdentityAudit(ctx, &userID, &sess.ID, "IDENTITY_VERIFIED_VIA_NIDP_OTP", sess.ProviderCode, "verified", map[string]interface{}{
		"session_uid": identitySessionUID,
	}, &userID, actorIP)
	return s.repo.GetIdentitySessionByUID(ctx, identitySessionUID)
}

// VerifyReconciliationStep verifies either old_phone OTP (Normal SMS channel) or provider_phone OTP (National ID channel),
// and finalizes only once BOTH proofs pass and no duplicate phone conflict exists.
func (s *NIDPService) VerifyReconciliationStep(ctx context.Context, userID int, reconUID, oldPhoneOTP, providerOTP, otpSessionUID, actorIP string) (*models.PhoneReconciliationSession, error) {
	recon, err := s.repo.GetPhoneReconciliationByUID(ctx, reconUID)
	if err != nil || recon.UserID != userID {
		return nil, errors.New("phone reconciliation session not found")
	}
	if time.Now().After(recon.ExpiresAt) {
		return nil, errors.New("phone reconciliation session expired")
	}

	if strings.TrimSpace(oldPhoneOTP) != "" {
		if err := s.normalOTP.VerifyPhoneOTP(ctx, recon.OldPhone, oldPhoneOTP, "phone_change"); err != nil {
			return nil, fmt.Errorf("existing HUNTIQ phone verification failed: %w", err)
		}
		recon, err = s.repo.MarkReconciliationOldPhoneVerified(ctx, reconUID, userID)
		if err != nil {
			return nil, err
		}
	}

	if strings.TrimSpace(providerOTP) != "" {
		if _, err := s.nidOTP.VerifyProviderBoundOTP(ctx, userID, otpSessionUID, "phone_reconciliation_provider", providerOTP); err != nil {
			return nil, fmt.Errorf("National ID registered phone verification failed: %w", err)
		}
		recon, err = s.repo.MarkReconciliationProviderPhoneVerified(ctx, reconUID, userID)
		if err != nil {
			return nil, err
		}
	}

	if recon.OldPhoneVerifiedAt != nil && recon.ProviderPhoneVerifiedAt != nil && recon.Status != "completed" {
		resolvedNewPhone, err := s.crypto.DecryptOTP(recon.NewProviderPhoneEncrypted)
		if err != nil {
			return nil, errors.New("failed to decrypt verified provider phone for reconciliation")
		}
		if err := s.repo.FinalizePhoneReconciliation(ctx, reconUID, userID, resolvedNewPhone, actorIP); err != nil {
			return nil, err
		}
		_ = s.repo.LogIdentityAudit(ctx, &userID, &recon.IdentitySessionID, "PHONE_RECONCILIATION_COMPLETED", "nidp_reconciliation", "completed", map[string]interface{}{
			"reconciliation_uid": reconUID,
			"old_phone_masked":   MaskPhoneNumber(recon.OldPhone),
			"new_phone_masked":   recon.NewProviderPhoneMasked,
		}, &userID, actorIP)
		return s.repo.GetPhoneReconciliationByUID(ctx, reconUID)
	}
	return recon, nil
}
