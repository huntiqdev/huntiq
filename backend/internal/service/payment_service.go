package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/payment"
	"github.com/your-org/used-tools-marketplace/internal/repository"
)

type PaymentService struct {
	paymentRepo                 *repository.PaymentRepo
	userRepo                    *repository.UserRepo
	identitySvc                 *IdentityService
	smsManager                  *SMSManager
	baseURL                     string
	developmentMode             bool
	developmentSimulatorEnabled bool
	developmentTestAccountIDs   map[int]struct{}
}

func NewPaymentService(
	paymentRepo *repository.PaymentRepo,
	userRepo *repository.UserRepo,
	smsManager *SMSManager,
	baseURL string,
) *PaymentService {
	if baseURL == "" {
		baseURL = "http://localhost:3000"
	}
	return &PaymentService{
		paymentRepo: paymentRepo,
		userRepo:    userRepo,
		smsManager:  smsManager,
		baseURL:     baseURL,
	}
}

func (s *PaymentService) WithIdentityService(identitySvc *IdentityService) *PaymentService {
	s.identitySvc = identitySvc
	return s
}

func (s *PaymentService) WithDevelopmentSimulator(devMode, enabled bool, testAccountIDs []int) *PaymentService {
	ids := make(map[int]struct{}, len(testAccountIDs))
	for _, id := range testAccountIDs {
		if id > 0 {
			ids[id] = struct{}{}
		}
	}
	s.developmentMode = devMode
	s.developmentSimulatorEnabled = enabled && devMode && len(ids) > 0
	s.developmentTestAccountIDs = ids
	return s
}

func (s *PaymentService) developmentSimulatorReady(ctx context.Context) error {
	if !s.developmentMode || !s.developmentSimulatorEnabled || len(s.developmentTestAccountIDs) == 0 {
		return errors.New("development payment simulator is disabled")
	}
	isolated, err := s.paymentRepo.IsDevelopmentDatabase(ctx)
	if err != nil {
		return err
	}
	if !isolated {
		return errors.New("development payment simulator requires an isolated database")
	}
	mode, err := s.paymentRepo.GetGlobalOperatingMode(ctx)
	if err != nil {
		return err
	}
	if mode != "demo" {
		return errors.New("development payment simulator is disabled in production mode")
	}
	return nil
}

func (s *PaymentService) ListDevelopmentPaymentOrders(ctx context.Context, search, status string, limit int) ([]models.PaymentOrder, int, error) {
	if err := s.developmentSimulatorReady(ctx); err != nil {
		return nil, 0, err
	}
	ids := make([]int, 0, len(s.developmentTestAccountIDs))
	for id := range s.developmentTestAccountIDs {
		ids = append(ids, id)
	}
	return s.paymentRepo.ListDevelopmentPaymentOrders(ctx, ids, search, status, limit)
}

func (s *PaymentService) DecideDevelopmentPayment(ctx context.Context, orderID string, actorAdminID int, action, reason, displayReference, correlationID string) error {
	if err := s.developmentSimulatorReady(ctx); err != nil {
		return err
	}
	ids := make([]int, 0, len(s.developmentTestAccountIDs))
	for id := range s.developmentTestAccountIDs {
		ids = append(ids, id)
	}
	return s.paymentRepo.DecideDevelopmentPayment(ctx, orderID, ids, actorAdminID, action, reason, displayReference, correlationID)
}

func (s *PaymentService) SubmitPaymentReference(ctx context.Context, userID int, orderID, reference, correlationID string) (*models.PaymentVerificationCase, error) {
	return s.paymentRepo.SubmitPaymentReference(ctx, userID, orderID, reference, correlationID)
}

func (s *PaymentService) GetPaymentVerificationCase(ctx context.Context, userID int, orderID string) (*models.PaymentVerificationCase, error) {
	return s.paymentRepo.GetPaymentVerificationCase(ctx, userID, orderID)
}

func (s *PaymentService) ListPaymentVerificationCases(ctx context.Context, status string, limit int) ([]models.PaymentVerificationCase, error) {
	return s.paymentRepo.ListPaymentVerificationCases(ctx, status, limit)
}

func (s *PaymentService) RecordPaymentVerificationEvidence(
	ctx context.Context, caseID int64, adminID int, source, evidenceReference string,
	verifiedAmount float64, verifiedCurrency, providerTransactionID, notes, correlationID string,
) error {
	return s.paymentRepo.RecordPaymentVerificationEvidence(ctx, caseID, adminID, source, evidenceReference, verifiedAmount, verifiedCurrency, providerTransactionID, notes, correlationID)
}

func (s *PaymentService) DecidePaymentVerificationCase(ctx context.Context, caseID int64, adminID int, decision, reason, correlationID string) error {
	return s.paymentRepo.DecidePaymentVerificationCase(ctx, caseID, adminID, decision, reason, correlationID)
}

func (s *PaymentService) GetUpgradeRequirements(ctx context.Context, userID int, track, targetTier string) (*models.UpgradeKYCRequirements, error) {
	if s.identitySvc == nil {
		return nil, errors.New("identity service not configured")
	}
	return s.identitySvc.GetUpgradeKYCRequirements(ctx, userID, track, targetTier)
}

func (s *PaymentService) generateOrderID(prefix string) string {
	bytes := make([]byte, 4)
	_, _ = rand.Read(bytes)
	randSuffix := hex.EncodeToString(bytes)
	return fmt.Sprintf("ORD-%s-%d-%s", strings.ToUpper(prefix), time.Now().Unix(), strings.ToUpper(randSuffix))
}

// resolveAdapter instantiates provider adapter with fresh database credentials
func (s *PaymentService) resolveAdapter(ctx context.Context, providerCode string, isProd bool) (payment.Provider, error) {
	switch providerCode {
	case "demo_mock":
		if isProd {
			return nil, errors.New("demo_mock adapter is strictly forbidden in production mode")
		}
		return payment.NewDemoMockAdapter(s.baseURL), nil

	case "telebirr":
		cfg, err := s.paymentRepo.GetProviderConfigByCode(ctx, "telebirr")
		if err != nil || cfg == nil {
			return nil, errors.New("telebirr provider configuration not found")
		}
		decryptedKey, _ := s.paymentRepo.GetDecryptedAppKey(ctx, "telebirr")
		return payment.NewTelebirrAdapter(payment.TelebirrAdapterConfig{
			AppID:       cfg.AppID,
			AppKey:      decryptedKey,
			ShortCode:   cfg.ShortCode,
			APIEndpoint: cfg.APIEndpoint,
			NotifyURL:   cfg.NotifyURL,
			ReturnURL:   cfg.ReturnURL,
			IsProd:      isProd,
		}), nil

	case "ethio_telecom":
		cfg, err := s.paymentRepo.GetProviderConfigByCode(ctx, "ethio_telecom")
		if err != nil || cfg == nil {
			return nil, errors.New("ethio telecom provider configuration not found")
		}
		decryptedKey, _ := s.paymentRepo.GetDecryptedAppKey(ctx, "ethio_telecom")
		return payment.NewEthioTelecomAdapter(payment.EthioTelecomAdapterConfig{
			MerchantID:  cfg.AppID,
			APIKey:      decryptedKey,
			APIEndpoint: cfg.APIEndpoint,
			NotifyURL:   cfg.NotifyURL,
			ReturnURL:   cfg.ReturnURL,
			IsProd:      isProd,
		}), nil

	case "cbe":
		return payment.NewCBEAdapter(), nil

	default:
		return nil, fmt.Errorf("unsupported payment provider: %s", providerCode)
	}
}

// InitiateUpgradePayment initiates tier upgrade payment with authoritative server pricing
func (s *PaymentService) InitiateUpgradePayment(
	ctx context.Context,
	userID int,
	role string,
	targetTier string,
	durationDays int,
	providerCode string,
	payerPhone string,
	otpVerified bool,
) (*models.PaymentOrder, error) {
	globalMode, err := s.paymentRepo.GetGlobalOperatingMode(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to determine payment operating mode: %w", err)
	}
	isProd := globalMode == "production"

	// Membership upgrades use the membership transaction coordinator, which
	// persists the upgrade and its linked payment order atomically.
	if providerCode == "demo_mock" {
		return nil, errors.New("development simulator requests must use the membership upgrade workflow")
	}
	if providerCode == "" {
		providerCode = "telebirr"
	}

	prices, err := s.paymentRepo.GetTierPricing(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch authoritative pricing: %w", err)
	}

	targetTierClean := strings.ToLower(strings.TrimSpace(targetTier))
	if targetTierClean != "gold" && targetTierClean != "premium" && targetTierClean != "ultra" {
		return nil, errors.New("target tier must be 'gold', 'premium', or 'ultra'")
	}

	// Enforce strict progressive hierarchy NORMAL -> GOLD -> PREMIUM -> ULTRA (never skip tiers).
	curSellerTier, _, tErr := s.userRepo.GetTier(ctx, userID)
	curBuyerTier, _ := s.userRepo.GetBuyerTier(ctx, userID)
	if tErr == nil {
		eff := (&models.User{Tier: curSellerTier, BuyerTier: curBuyerTier}).EffectiveTier()
		rank := map[string]int{"normal": 0, "gold": 1, "premium": 2, "ultra": 3}
		if rank[targetTierClean] != rank[eff]+1 {
			nextMap := map[string]string{"normal": "gold", "gold": "premium", "premium": "ultra"}
			return nil, fmt.Errorf("progressive membership upgrade required: %s cannot skip directly to %s (next allowed tier: %s)", eff, targetTierClean, nextMap[eff])
		}
	}

	// Enforce server-side National ID KYC & Gold->Premium Carry-Over / Direct Premium Integrated Phone KYC
	var kycReq *models.UpgradeKYCRequirements
	if s.identitySvc != nil {
		var kycErr error
		kycReq, kycErr = s.identitySvc.ValidateUpgradeKYC(ctx, userID, role, targetTierClean, payerPhone)
		if kycErr != nil {
			return nil, kycErr
		}
	}

	if durationDays <= 0 {
		durationDays = 30
	}

	var amount float64
	var orderTitle string
	if role == "buyer" {
		basePrice := prices["buyer_gold_price_etb"]
		switch targetTierClean {
		case "premium":
			basePrice = prices["buyer_premium_price_etb"]
		case "ultra":
			basePrice = prices["buyer_ultra_price_etb"]
			if basePrice <= 0 {
				basePrice = 7500.0
			}
		}
		amount = math.Round(basePrice*(float64(durationDays)/30.0)*100.0) / 100.0
		orderTitle = fmt.Sprintf("Buyer %s Upgrade (%d Days)", strings.ToUpper(targetTierClean), durationDays)
	} else {
		// Seller upgrade
		basePrice := prices["seller_gold_price_etb"]
		switch targetTierClean {
		case "premium":
			basePrice = prices["seller_premium_price_etb"]
		case "ultra":
			basePrice = prices["seller_ultra_price_etb"]
			if basePrice <= 0 {
				basePrice = 7500.0
			}
		}
		amount = math.Round(basePrice*(float64(durationDays)/30.0)*100.0) / 100.0
		orderTitle = fmt.Sprintf("Seller %s Upgrade (%d Days)", strings.ToUpper(targetTierClean), durationDays)
	}

	orderID := s.generateOrderID(role[:1] + "-" + targetTierClean[:1])

	envMode := models.PaymentEnvDemo
	if isProd {
		envMode = models.PaymentEnvProduction
	}

	serverOTPVerified := otpVerified
	if kycReq != nil {
		serverOTPVerified = kycReq.HasIntegratedPhoneVerified
	}

	order := &models.PaymentOrder{
		OrderID:      orderID,
		UserID:       userID,
		Provider:     providerCode,
		Environment:  envMode,
		OrderType:    models.OrderTypeTierUpgrade,
		TargetTier:   &targetTierClean,
		UserRole:     role,
		DurationDays: durationDays,
		Amount:       amount,
		Currency:     "ETB",
		Title:        orderTitle,
		Status:       models.PaymentStatusCreated,
		IsDemo:       !isProd,
		OTPVerified:  serverOTPVerified,
	}

	if payerPhone != "" {
		order.PayerPhone = &payerPhone
	}
	if serverOTPVerified {
		now := time.Now()
		order.OTPVerifiedAt = &now
	}

	// Resolve provider adapter
	adapter, err := s.resolveAdapter(ctx, providerCode, isProd)
	if err != nil {
		return nil, err
	}

	initResult, err := adapter.InitiatePayment(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("provider initiation failed: %w", err)
	}

	order.Status = models.PaymentStatusPending
	if strings.TrimSpace(initResult.CheckoutURL) != "" {
		order.CheckoutURL = &initResult.CheckoutURL
	}
	if strings.TrimSpace(initResult.ProviderTxID) != "" {
		order.ProviderTxID = &initResult.ProviderTxID
	}
	meta := initResult.ExtraData
	if meta == nil {
		meta = make(map[string]interface{})
	}
	if kycReq != nil {
		meta["national_id_masked"] = kycReq.NationalIDMasked
		meta["kyc_carry_over"] = kycReq.CanCarryOverNationalID
		meta["integrated_phone_verified"] = kycReq.HasIntegratedPhoneVerified
		if kycReq.IntegratedVerifiedPhone != "" {
			meta["integrated_verified_phone"] = kycReq.IntegratedVerifiedPhone
		}
		meta["identity_auth_reference"] = kycReq.IdentityAuthReference
	}
	order.VerificationMetadata = meta

	if err := s.paymentRepo.CreateOrder(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to persist payment order: %w", err)
	}

	return order, nil
}

// InitiateListingFeePayment initiates a pay-per-listing fee payment
func (s *PaymentService) InitiateListingFeePayment(
	ctx context.Context,
	userID int,
	productID int,
	providerCode string,
	payerPhone string,
) (*models.PaymentOrder, error) {
	globalMode, err := s.paymentRepo.GetGlobalOperatingMode(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to determine payment operating mode: %w", err)
	}
	isProd := globalMode == "production"

	if providerCode == "" {
		providerCode = "telebirr"
	}
	if providerCode == "demo_mock" {
		return nil, errors.New("development payment simulator only supports allowlisted membership upgrades")
	}

	prices, err := s.paymentRepo.GetTierPricing(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load pricing: %w", err)
	}

	amount := prices["listing_fee_etb"]
	if amount <= 0 {
		amount = 50.0
	}

	orderID := s.generateOrderID(fmt.Sprintf("LST-%d", productID))
	envMode := models.PaymentEnvDemo
	if isProd {
		envMode = models.PaymentEnvProduction
	}

	order := &models.PaymentOrder{
		OrderID:      orderID,
		UserID:       userID,
		Provider:     providerCode,
		Environment:  envMode,
		OrderType:    models.OrderTypeListingFee,
		ProductID:    &productID,
		UserRole:     "seller",
		DurationDays: 30,
		Amount:       amount,
		Currency:     "ETB",
		Title:        fmt.Sprintf("Listing Fee for Product #%d", productID),
		Status:       models.PaymentStatusCreated,
		IsDemo:       !isProd,
		OTPVerified:  true,
	}

	if payerPhone != "" {
		order.PayerPhone = &payerPhone
	}

	adapter, err := s.resolveAdapter(ctx, providerCode, isProd)
	if err != nil {
		return nil, err
	}

	initResult, err := adapter.InitiatePayment(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("provider initiation failed: %w", err)
	}

	order.Status = models.PaymentStatusPending
	order.CheckoutURL = &initResult.CheckoutURL
	order.ProviderTxID = &initResult.ProviderTxID
	order.VerificationMetadata = initResult.ExtraData

	if err := s.paymentRepo.CreateOrder(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to persist listing fee order: %w", err)
	}

	return order, nil
}

// InitiateReuploadFeePayment initiates an advance upload pass payment required after a prior listing deletion.
func (s *PaymentService) InitiateReuploadFeePayment(
	ctx context.Context,
	userID int,
	providerCode string,
	payerPhone string,
) (*models.PaymentOrder, error) {
	globalMode, err := s.paymentRepo.GetGlobalOperatingMode(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to determine payment operating mode: %w", err)
	}
	isProd := globalMode == "production"

	if providerCode == "" {
		providerCode = "telebirr"
	}
	if providerCode == "demo_mock" {
		return nil, errors.New("development payment simulator only supports allowlisted membership upgrades")
	}

	prices, err := s.paymentRepo.GetTierPricing(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load pricing: %w", err)
	}

	amount := prices["listing_fee_etb"]
	if amount <= 0 {
		amount = 50.0
	}

	orderID := s.generateOrderID("REUP")
	envMode := models.PaymentEnvDemo
	if isProd {
		envMode = models.PaymentEnvProduction
	}

	order := &models.PaymentOrder{
		OrderID:      orderID,
		UserID:       userID,
		Provider:     providerCode,
		Environment:  envMode,
		OrderType:    models.OrderTypeReuploadFee,
		UserRole:     "seller",
		DurationDays: 30,
		Amount:       amount,
		Currency:     "ETB",
		Title:        "Paid Listing Upload Pass",
		Status:       models.PaymentStatusCreated,
		IsDemo:       !isProd,
		OTPVerified:  true,
	}

	if payerPhone != "" {
		order.PayerPhone = &payerPhone
	}

	adapter, err := s.resolveAdapter(ctx, providerCode, isProd)
	if err != nil {
		return nil, err
	}

	initResult, err := adapter.InitiatePayment(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("provider initiation failed: %w", err)
	}

	order.Status = models.PaymentStatusPending
	order.CheckoutURL = &initResult.CheckoutURL
	order.ProviderTxID = &initResult.ProviderTxID
	order.VerificationMetadata = initResult.ExtraData

	if err := s.paymentRepo.CreateOrder(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to persist upload pass order: %w", err)
	}

	return order, nil
}

func validateProviderPayment(expectedAmount float64, expectedCurrency string, receivedAmount float64, receivedCurrency, providerTxID string) error {
	if strings.TrimSpace(providerTxID) == "" {
		return errors.New("provider payment reference is missing")
	}
	if expectedAmount <= 0 || receivedAmount <= 0 || math.IsNaN(expectedAmount) || math.IsNaN(receivedAmount) || math.IsInf(expectedAmount, 0) || math.IsInf(receivedAmount, 0) || math.Abs(math.Round(receivedAmount*100)-math.Round(expectedAmount*100)) > 0 {
		return fmt.Errorf("payment amount mismatch: expected %.2f %s but received %.2f %s", expectedAmount, expectedCurrency, receivedAmount, receivedCurrency)
	}
	if !strings.EqualFold(strings.TrimSpace(expectedCurrency), strings.TrimSpace(receivedCurrency)) {
		return fmt.Errorf("payment currency mismatch: expected %s but received %s", expectedCurrency, receivedCurrency)
	}
	return nil
}

func (s *PaymentService) fulfillVerifiedOrder(ctx context.Context, order *models.PaymentOrder) error {
	if order.Provider == "demo_mock" && order.FulfillmentStatus != "completed" {
		if order.Environment != models.PaymentEnvDemo || !order.IsDemo || order.VerificationSource == nil || *order.VerificationSource != "development_simulator" || order.SimulatorTxID == nil || !s.developmentMode || !s.developmentSimulatorEnabled {
			return errors.New("simulated payments may only be fulfilled inside the isolated simulator decision transaction")
		}
		if _, allowed := s.developmentTestAccountIDs[order.UserID]; !allowed {
			return errors.New("simulated payment account is not allowlisted")
		}
		if err := s.developmentSimulatorReady(ctx); err != nil {
			return err
		}
	}
	if order.FulfillmentStatus == "completed" {
		return nil
	}
	var err error
	switch order.OrderType {
	case models.OrderTypeTierUpgrade:
		if order.TargetTier != nil {
			err = s.paymentRepo.ActivateTier(ctx, order.UserID, order.UserRole, *order.TargetTier, order.DurationDays, order.OrderID)
		} else {
			err = s.paymentRepo.MarkOrderFulfilled(ctx, order.OrderID)
		}
	case models.OrderTypeListingFee:
		if order.ProductID != nil {
			err = s.paymentRepo.ActivateListingFee(ctx, *order.ProductID, order.Amount, order.OrderID)
		} else {
			err = s.paymentRepo.MarkOrderFulfilled(ctx, order.OrderID)
		}
	case models.OrderTypeReuploadFee:
		err = s.paymentRepo.ActivateReuploadCredit(ctx, order.UserID, order.Amount, order.OrderID)
	default:
		err = s.paymentRepo.MarkOrderFulfilled(ctx, order.OrderID)
	}
	if err != nil {
		return err
	}
	order.FulfillmentStatus = "completed"
	_ = s.paymentRepo.RecordTransaction(ctx, order)
	return nil
}

// VerifyAndActivatePayment verifies the transaction status and automatically activates membership/fee if successful
func (s *PaymentService) VerifyAndActivatePayment(ctx context.Context, orderID string) (*models.PaymentOrder, error) {
	order, err := s.paymentRepo.GetOrderByOrderID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	// Idempotency: If already completed, return immediately
	if order.Status == models.PaymentStatusSuccessful {
		if err := s.fulfillVerifiedOrder(ctx, order); err != nil {
			return nil, fmt.Errorf("payment is verified but fulfillment is pending: %w", err)
		}
		return order, nil
	}

	// Never approve demo_mock or unconfigured providers via manual verify polling
	if order.Provider == "demo_mock" {
		return order, nil
	}

	isProd := order.Environment == models.PaymentEnvProduction
	adapter, err := s.resolveAdapter(ctx, order.Provider, isProd)
	if err != nil {
		return nil, err
	}
	if hErr := adapter.HealthCheck(ctx); hErr != nil {
		// Honest pending/unavailable state when provider merchant credentials are not configured
		return order, nil
	}

	verResult, err := adapter.VerifyPayment(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("verification call failed: %w", err)
	}

	if verResult.Status == models.PaymentStatusSuccessful {
		if err := validateProviderPayment(order.Amount, order.Currency, verResult.AmountPaid, verResult.Currency, verResult.ProviderTxID); err != nil {
			return nil, err
		}
		now := time.Now()
		order.Status = models.PaymentStatusSuccessful
		order.VerifiedAt = &now
		if verResult.ProviderTxID != "" {
			order.ProviderTxID = &verResult.ProviderTxID
		}
		if verResult.PayerPhone != "" {
			order.PayerPhone = &verResult.PayerPhone
		}

		// Compare-and-set success so only one callback/verifier can fulfill an order.
		marked, err := s.paymentRepo.TryMarkOrderSuccessful(
			ctx,
			order.OrderID,
			order.Provider,
			order.ProviderTxID,
			order.PayerPhone,
			verResult.RawResponse,
			order.VerificationMetadata,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to update order status: %w", err)
		}
		if !marked {
			current, getErr := s.paymentRepo.GetOrderByOrderID(ctx, order.OrderID)
			if getErr == nil && current.Status == models.PaymentStatusSuccessful {
				if err := s.fulfillVerifiedOrder(ctx, current); err != nil {
					return nil, fmt.Errorf("payment is verified but fulfillment is pending: %w", err)
				}
				return current, nil
			}
			return nil, errors.New("payment order is no longer eligible for verification")
		}
		if err := s.fulfillVerifiedOrder(ctx, order); err != nil {
			return nil, fmt.Errorf("payment verified but fulfillment failed: %w", err)
		}
		return order, nil
	}

	if verResult.Status == models.PaymentStatusFailed ||
		verResult.Status == models.PaymentStatusCancelled ||
		verResult.Status == models.PaymentStatusExpired {
		order.Status = verResult.Status
		order.FailureReason = &verResult.FailureReason
		if err := s.paymentRepo.UpdateOrderStatus(
			ctx,
			order.OrderID,
			verResult.Status,
			order.ProviderTxID,
			order.PayerPhone,
			&verResult.FailureReason,
			verResult.RawResponse,
			order.VerificationMetadata,
		); err != nil {
			return nil, fmt.Errorf("failed to update payment status: %w", err)
		}
		current, getErr := s.paymentRepo.GetOrderByOrderID(ctx, order.OrderID)
		if getErr == nil {
			if current.Status == models.PaymentStatusSuccessful {
				if err := s.fulfillVerifiedOrder(ctx, current); err != nil {
					return nil, fmt.Errorf("payment is verified but fulfillment is pending: %w", err)
				}
			}
			return current, nil
		}
		return order, nil
	}

	return order, nil
}

// SimulatePaymentAction is permanently disabled so fake/simulated payments never approve upgrades.
func (s *PaymentService) SimulatePaymentAction(ctx context.Context, orderID, action string) (*models.PaymentOrder, error) {
	return nil, errors.New("payment simulation is disabled: membership upgrades and listing fees require verified provider callbacks")
}

// HandleWebhook processes inbound webhook callbacks from payment providers
func (s *PaymentService) HandleWebhook(ctx context.Context, providerCode string, rawBody []byte, signature string) (*models.PaymentOrder, error) {
	if providerCode == "demo_mock" {
		return nil, errors.New("demo_mock webhook processing is disabled")
	}
	globalMode, err := s.paymentRepo.GetGlobalOperatingMode(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to determine payment operating mode: %w", err)
	}
	isProd := globalMode == "production"

	adapter, err := s.resolveAdapter(ctx, providerCode, isProd)
	if err != nil {
		return nil, err
	}

	res, err := adapter.ProcessWebhook(ctx, rawBody, signature)
	if err != nil {
		return nil, fmt.Errorf("webhook processing error: %w", err)
	}

	order, err := s.paymentRepo.GetOrderByOrderID(ctx, res.OrderID)
	if err != nil {
		return nil, fmt.Errorf("webhook order not found: %s", res.OrderID)
	}
	if !strings.EqualFold(strings.TrimSpace(order.Provider), strings.TrimSpace(providerCode)) {
		return nil, errors.New("payment provider does not match the payment order")
	}

	if order.Status == models.PaymentStatusSuccessful {
		if err := s.fulfillVerifiedOrder(ctx, order); err != nil {
			return nil, fmt.Errorf("payment is verified but fulfillment is pending: %w", err)
		}
		return order, nil // Idempotent duplicate delivery
	}

	if res.Status == models.PaymentStatusSuccessful {
		if err := validateProviderPayment(order.Amount, order.Currency, res.AmountPaid, res.Currency, res.ProviderTxID); err != nil {
			return nil, err
		}

		now := time.Now()
		order.Status = models.PaymentStatusSuccessful
		order.VerifiedAt = &now
		if res.ProviderTxID != "" {
			order.ProviderTxID = &res.ProviderTxID
		}
		if res.PayerPhone != "" {
			order.PayerPhone = &res.PayerPhone
		}

		marked, markErr := s.paymentRepo.TryMarkOrderSuccessful(
			ctx,
			order.OrderID,
			providerCode,
			order.ProviderTxID,
			order.PayerPhone,
			res.RawPayload,
			order.VerificationMetadata,
		)
		if markErr != nil {
			return nil, markErr
		}
		if !marked {
			current, getErr := s.paymentRepo.GetOrderByOrderID(ctx, order.OrderID)
			if getErr == nil && current.Status == models.PaymentStatusSuccessful {
				if err := s.fulfillVerifiedOrder(ctx, current); err != nil {
					return nil, fmt.Errorf("payment is verified but fulfillment is pending: %w", err)
				}
				return current, nil
			}
			return nil, errors.New("payment order is no longer eligible for verification")
		}
		if err := s.fulfillVerifiedOrder(ctx, order); err != nil {
			return nil, fmt.Errorf("payment verified but fulfillment failed: %w", err)
		}
		return order, nil
	}

	order.Status = res.Status
	order.FailureReason = &res.FailureReason
	if err := s.paymentRepo.UpdateOrderStatus(
		ctx,
		order.OrderID,
		res.Status,
		&res.ProviderTxID,
		&res.PayerPhone,
		&res.FailureReason,
		res.RawPayload,
		order.VerificationMetadata,
	); err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}
	current, getErr := s.paymentRepo.GetOrderByOrderID(ctx, order.OrderID)
	if getErr == nil {
		if current.Status == models.PaymentStatusSuccessful {
			if err := s.fulfillVerifiedOrder(ctx, current); err != nil {
				return nil, fmt.Errorf("payment is verified but fulfillment is pending: %w", err)
			}
		}
		return current, nil
	}
	return order, nil
}

// SendUpgradeOTP sends an isolated National ID OTP ONLY to the verified provider phone associated with the user (never arbitrary numbers).
func (s *PaymentService) SendUpgradeOTP(ctx context.Context, userID int, rawPhone, targetTier, role string) (string, error) {
	if s.identitySvc == nil {
		return "", errors.New("identity service not configured")
	}
	u, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return "", errors.New("user not found")
	}
	if u.IdentityVerificationStatus != "verified" {
		return "", errors.New("complete National ID verification before requesting upgrade confirmation OTP")
	}
	normalized, err := NormalizeEthiopianPhone(u.Phone)
	if err != nil {
		return "", err
	}
	if rawPhone != "" {
		reqNorm, rErr := NormalizeEthiopianPhone(rawPhone)
		if rErr != nil || reqNorm != normalized {
			return "", errors.New("National ID upgrade OTP can only be sent to your verified registered phone number")
		}
	}
	return "", errors.New("use /api/identity/otp/verify and /api/membership/upgrades for official National ID OTP confirmation")
}

// VerifyUpgradeOTP validates the upgrade OTP and persists server-side integrated phone verification.
func (s *PaymentService) VerifyUpgradeOTP(ctx context.Context, userID int, rawPhone, code, role string) error {
	normalized, err := NormalizeEthiopianPhone(rawPhone)
	if err != nil {
		return err
	}

	if err := s.userRepo.VerifyOTPForRole(ctx, normalized, code, "tier_upgrade", role); err != nil {
		return err
	}
	if s.identitySvc != nil {
		if recErr := s.identitySvc.RecordVerifiedPhone(ctx, userID, normalized, "tier_upgrade"); recErr != nil {
			return fmt.Errorf("failed to persist integrated phone verification: %w", recErr)
		}
	}
	return nil
}

// SetOperatingMode sets the global payment environment (demo or production)
func (s *PaymentService) SetOperatingMode(ctx context.Context, adminID int, mode string) error {
	modeClean := strings.ToLower(strings.TrimSpace(mode))
	if modeClean != "demo" && modeClean != "production" {
		return errors.New("operating mode must be either 'demo' or 'production'")
	}

	// Fail-closed verification if switching to production
	if modeClean == "production" {
		tbCfg, err := s.paymentRepo.GetProviderConfigByCode(ctx, "telebirr")
		if err != nil || tbCfg == nil || tbCfg.AppID == "" || tbCfg.APIEndpoint == "" {
			return errors.New("cannot activate production: Telebirr credentials incomplete (AppID/Endpoint missing)")
		}
		tbKey, _ := s.paymentRepo.GetDecryptedAppKey(ctx, "telebirr")
		if tbKey == "" {
			return errors.New("cannot activate production: Telebirr AppKey is missing")
		}

		etCfg, err := s.paymentRepo.GetProviderConfigByCode(ctx, "ethio_telecom")
		if err != nil || etCfg == nil || etCfg.AppID == "" || etCfg.APIEndpoint == "" {
			return errors.New("cannot activate production: Ethio Telecom credentials incomplete")
		}
	}

	return s.paymentRepo.SetGlobalOperatingMode(ctx, modeClean)
}

func (s *PaymentService) GetPaymentRepo() *repository.PaymentRepo {
	return s.paymentRepo
}
