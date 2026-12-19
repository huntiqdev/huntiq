package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/your-org/used-tools-marketplace/internal/config"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/payment"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/internal/security"
	"github.com/your-org/used-tools-marketplace/pkg/constants"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
)

type MembershipService struct {
	repo            *repository.MembershipRepo
	entitlementRepo *repository.EntitlementRepo
	entitlementSvc  *EntitlementService
	nidpRepo        *repository.NIDPRepo
	telebirr        *payment.TelebirrAdapter
	ethioTelecom    *payment.EthioTelecomAdapter
	simulator       *payment.DemoMockAdapter
	cfg             *config.Config
}

func NewMembershipService(
	repo *repository.MembershipRepo,
	entRepo *repository.EntitlementRepo,
	entSvc *EntitlementService,
	nidpRepo *repository.NIDPRepo,
	telebirr *payment.TelebirrAdapter,
	ethio *payment.EthioTelecomAdapter,
	cfg *config.Config,
) *MembershipService {
	return &MembershipService{
		repo:            repo,
		entitlementRepo: entRepo,
		entitlementSvc:  entSvc,
		nidpRepo:        nidpRepo,
		telebirr:        telebirr,
		ethioTelecom:    ethio,
		simulator:       payment.NewDemoMockAdapter(""),
		cfg:             cfg,
	}
}

type InitiateUpgradeRequest struct {
	UserID         int
	TargetTier     string
	ProviderCode   string
	DurationDays   int
	PayerPhone     string
	IdempotencyKey string
	ClientIP       string
}

type InitiateUpgradeResult struct {
	Upgrade        *models.MembershipUpgradeTransaction `json:"upgrade"`
	PaymentOrder   *models.PaymentOrder                 `json:"payment_order"`
	ProviderStatus string                               `json:"provider_status"` // configured | unavailable
	CheckoutURL    string                               `json:"checkout_url,omitempty"`
	Message        string                               `json:"message"`
}

func (s *MembershipService) InitiateUpgrade(ctx context.Context, req InitiateUpgradeRequest) (*InitiateUpgradeResult, error) {
	targetTier := strings.ToLower(strings.TrimSpace(req.TargetTier))
	if !constants.IsTierValid(targetTier) || targetTier == constants.TierNormal {
		return nil, apperrors.ValRequired("valid target_tier (gold, premium, ultra)")
	}
	if req.DurationDays <= 0 {
		req.DurationDays = 30
	}

	// 1. Idempotency check
	if strings.TrimSpace(req.IdempotencyKey) != "" {
		if existing, err := s.repo.GetUpgradeByIdempotencyKey(ctx, req.UserID, req.IdempotencyKey); err == nil && existing != nil {
			return &InitiateUpgradeResult{
				Upgrade:        existing,
				ProviderStatus: existing.Status,
				Message:        "Idempotent replay: returning existing upgrade transaction.",
			}, nil
		}
	} else {
		tok, _ := security.RandomHexToken(12)
		req.IdempotencyKey = "UPG-" + tok
	}

	// 2. Check live user state & strict progressive step (NORMAL -> GOLD -> PREMIUM -> ULTRA)
	snap, err := s.entitlementRepo.GetUserSnapshot(ctx, req.UserID)
	if err != nil {
		return nil, apperrors.NotFound("user")
	}
	if !constants.IsValidProgressiveTransition(snap.MembershipTier, targetTier) {
		next, _ := constants.NextProgressiveTier(snap.MembershipTier)
		return nil, apperrors.ProgressiveTierSkip(snap.MembershipTier, targetTier, next)
	}

	// 3. Enforce DB plan requirements (National ID + verified legal_name)
	plan, err := s.entitlementRepo.GetPlan(ctx, targetTier)
	if err != nil {
		return nil, err
	}
	if plan.RequiresNationalID {
		if snap.IdentityVerificationStatus != "verified" || snap.LegalName == nil || strings.TrimSpace(*snap.LegalName) == "" {
			return nil, apperrors.KYCNationalIDRequired(targetTier)
		}
	}

	// 4. Authoritative price calculation from DB membership_plans
	amount := plan.MonthlyPriceETB * (float64(req.DurationDays) / 30.0)
	if req.DurationDays == 365 && plan.YearlyPriceETB > 0 {
		amount = plan.YearlyPriceETB
	}
	if amount < 1 {
		amount = plan.MonthlyPriceETB
	}

	simulator, err := s.developmentSimulatorForUser(ctx, req.UserID)
	if err != nil {
		return nil, err
	}
	provCode := strings.ToLower(strings.TrimSpace(req.ProviderCode))
	if simulator {
		// Provider choice is controlled by server configuration for test users.
		provCode = "demo_mock"
	} else {
		if provCode == "" {
			provCode = "telebirr"
		}
		if provCode == "demo_mock" {
			return nil, apperrors.New(apperrors.ErrPayInvalidMethod, "development payment simulator is disabled for this account", 400)
		}
		if provCode != "telebirr" && provCode != "ethio_telecom" && provCode != "cbe" {
			return nil, apperrors.New(apperrors.ErrPayInvalidMethod, "unsupported payment provider", 400)
		}
	}

	paymentMode, err := s.repo.GetPaymentOperatingMode(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to determine payment operating mode: %w", err)
	}
	isProduction := paymentMode == "production"

	providerConfigured := false
	var checkoutURL, providerTxID, providerMsg string
	if provCode == "telebirr" && s.telebirr != nil && s.telebirr.IsConfigured() {
		providerConfigured = true
	} else if provCode == "ethio_telecom" && s.ethioTelecom != nil && s.ethioTelecom.IsConfigured() {
		providerConfigured = true
	}

	nRand, _ := rand.Int(rand.Reader, big.NewInt(900000))
	orderID := fmt.Sprintf("HUNTIQ-UPG-%d-%06d", time.Now().Unix(), nRand.Int64()+100000)
	uidHex, _ := security.RandomHexToken(10)
	upgradeUID := "UPG-" + strings.ToUpper(uidHex)

	ordStatus := models.PaymentStatusPending
	upgStatus := "awaiting_payment"
	provStatusLabel := "configured"
	providerMsg = "Payment order initiated. Membership activates only after authoritative payment verification."
	if simulator {
		provStatusLabel = "test_only"
		providerMsg = "TEST ONLY — no money is moved. This simulated membership request awaits an authorized development administrator decision."
	}

	strPtrOrNil := func(v string) *string {
		if strings.TrimSpace(v) == "" {
			return nil
		}
		c := v
		return &c
	}

	ord := &models.PaymentOrder{
		OrderID:      orderID,
		UserID:       req.UserID,
		Provider:     provCode,
		Environment:  models.PaymentEnvDemo,
		OrderType:    "tier_upgrade",
		TargetTier:   &targetTier,
		UserRole:     "master",
		DurationDays: req.DurationDays,
		Amount:       amount,
		Currency:     "ETB",
		Title:        fmt.Sprintf("HUNTIQ %s Membership (%d Days)", strings.ToUpper(targetTier), req.DurationDays),
		Status:       ordStatus,
		PayerPhone:   strPtrOrNil(req.PayerPhone),
		IsDemo:       !isProduction,
		OTPVerified:  true,
		VerificationMetadata: map[string]interface{}{
			"from_tier":       snap.MembershipTier,
			"target_tier":     targetTier,
			"idempotency_key": req.IdempotencyKey,
			"provider_ready":  providerConfigured,
		},
	}
	if isProduction {
		ord.Environment = models.PaymentEnvProduction
	}
	if simulator {
		ord.VerificationMetadata["test_only"] = true
		ord.VerificationMetadata["simulator_notice"] = providerMsg
	}

	if simulator {
		// This adapter creates instructions only; approval remains in the restricted workspace.
		initRes, initErr := s.simulator.InitiatePayment(ctx, ord)
		if initErr != nil {
			return nil, initErr
		}
		for key, value := range initRes.ExtraData {
			ord.VerificationMetadata[key] = value
		}
	} else if providerConfigured && provCode == "telebirr" {
		initRes, initErr := s.telebirr.InitiatePayment(ctx, ord)
		if initErr != nil || initRes == nil {
			provStatusLabel = "unavailable"
			providerMsg = "Telebirr gateway currently unavailable. Upgrade stays safely in pending state."
			ord.FailureReason = strPtrOrNil(providerMsg)
		} else {
			checkoutURL = initRes.CheckoutURL
			providerTxID = initRes.ProviderTxID
			ord.CheckoutURL = strPtrOrNil(checkoutURL)
			ord.ProviderTxID = strPtrOrNil(providerTxID)
		}
	} else if providerConfigured && provCode == "ethio_telecom" {
		initRes, initErr := s.ethioTelecom.InitiatePayment(ctx, ord)
		if initErr != nil || initRes == nil {
			provStatusLabel = "unavailable"
			providerMsg = "Ethio Telecom gateway currently unavailable. Upgrade stays safely in pending state."
			ord.FailureReason = strPtrOrNil(providerMsg)
		} else {
			checkoutURL = initRes.CheckoutURL
			providerTxID = initRes.ProviderTxID
			ord.CheckoutURL = strPtrOrNil(checkoutURL)
			ord.ProviderTxID = strPtrOrNil(providerTxID)
		}
	} else {
		provStatusLabel = "unavailable"
		providerMsg = fmt.Sprintf("Payment provider (%s) live merchant credentials are not configured in this environment. Order created in awaiting_payment/pending state without fabricated approval.", provCode)
		ord.FailureReason = strPtrOrNil(providerMsg)
	}

	var idSessionID *int
	if s.nidpRepo != nil {
		if latest, lErr := s.nidpRepo.GetLatestIdentitySessionByUser(ctx, req.UserID); lErr == nil && latest != nil {
			idSessionID = &latest.ID
		}
	}

	failStr := ""
	if ord.FailureReason != nil {
		failStr = *ord.FailureReason
	}
	upg := &models.MembershipUpgradeTransaction{
		UpgradeUID:        upgradeUID,
		IdempotencyKey:    req.IdempotencyKey,
		UserID:            req.UserID,
		FromTier:          snap.MembershipTier,
		ToTier:            targetTier,
		Status:            upgStatus,
		Amount:            amount,
		Currency:          "ETB",
		DurationDays:      req.DurationDays,
		PaymentOrderID:    orderID,
		IdentitySessionID: idSessionID,
		ProviderCode:      provCode,
		FailureReason:     failStr,
		InitiatedIP:       req.ClientIP,
		ExpiresAt:         time.Now().Add(24 * time.Hour),
	}

	if err := s.repo.CreateUpgradeWithOrder(ctx, upg, ord); err != nil {
		return nil, err
	}

	return &InitiateUpgradeResult{
		Upgrade:        upg,
		PaymentOrder:   ord,
		ProviderStatus: provStatusLabel,
		CheckoutURL:    checkoutURL,
		Message:        providerMsg,
	}, nil
}

func (s *MembershipService) developmentSimulatorForUser(ctx context.Context, userID int) (bool, error) {
	if !developmentSimulatorAccountAllowed(s.cfg, userID) {
		return false, nil
	}
	isolated, err := s.repo.IsDevelopmentDatabase(ctx)
	if err != nil {
		return false, err
	}
	if !isolated {
		return false, errors.New("development payment simulator requires an isolated database")
	}
	mode, err := s.repo.GetPaymentOperatingMode(ctx)
	if err != nil {
		return false, err
	}
	if mode != "demo" {
		return false, errors.New("development payment simulator is disabled in production mode")
	}
	return true, nil
}

func developmentSimulatorAccountAllowed(cfg *config.Config, userID int) bool {
	if cfg == nil || !cfg.DevMode || !cfg.EnableDevelopmentPaymentSimulator || userID <= 0 {
		return false
	}
	for _, id := range cfg.DevelopmentTestAccountIDs {
		if id == userID {
			return true
		}
	}
	return false
}

func (s *MembershipService) InvalidateEntitlementCache() {
	if s.entitlementSvc != nil {
		s.entitlementSvc.InvalidateCache()
	}
}

func (s *MembershipService) ProcessPaymentWebhook(ctx context.Context, providerCode string, rawBody []byte, signature string) (*models.MembershipUpgradeTransaction, error) {
	provCode := strings.ToLower(strings.TrimSpace(providerCode))
	var wh *payment.WebhookResult
	var err error

	switch provCode {
	case "telebirr":
		if s.telebirr == nil {
			return nil, apperrors.NIDPUnavailable("telebirr adapter unavailable")
		}
		wh, err = s.telebirr.ProcessWebhook(ctx, rawBody, signature)
	case "ethio_telecom":
		if s.ethioTelecom == nil {
			return nil, apperrors.NIDPUnavailable("ethio telecom adapter unavailable")
		}
		wh, err = s.ethioTelecom.ProcessWebhook(ctx, rawBody, signature)
	case "cbe":
		return nil, payment.ErrCBEIntegrationPending
	default:
		return nil, errors.New("unsupported payment webhook provider: fabricated demo webhooks rejected")
	}
	if err != nil {
		return nil, err
	}
	if wh == nil || wh.OrderID == "" {
		return nil, errors.New("webhook response missing order_id")
	}

	if wh.Status != models.PaymentStatusSuccessful {
		mapped := "failed"
		if wh.Status == models.PaymentStatusCancelled {
			mapped = "cancelled"
		} else if wh.Status == models.PaymentStatusExpired {
			mapped = "expired"
		}
		_, _ = s.repo.TransitionUpgradeStateByOrder(ctx, wh.OrderID, mapped, wh.FailureReason)
		return nil, fmt.Errorf("payment reported %s (%s)", wh.Status, wh.FailureReason)
	}

	upg, err := s.repo.ApplyVerifiedPaymentAndUpgrade(ctx, wh.OrderID, provCode, wh.ProviderTxID, wh.PayerPhone, wh.AmountPaid, wh.Currency, wh.RawPayload)
	if err != nil {
		return nil, err
	}
	if s.entitlementSvc != nil {
		s.entitlementSvc.InvalidateCache()
	}
	return upg, nil
}

func (s *MembershipService) CancelUpgrade(ctx context.Context, userID int, upgradeUID, reason string) (*models.MembershipUpgradeTransaction, error) {
	if strings.TrimSpace(reason) == "" {
		reason = "cancelled by user"
	}
	return s.repo.TransitionUpgradeState(ctx, upgradeUID, userID, "cancelled", reason)
}
