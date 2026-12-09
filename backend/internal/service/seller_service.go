package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/pkg/dto"
	"github.com/your-org/used-tools-marketplace/pkg/validations"
)

type SellerService struct {
	repo        *repository.SellerRepoExport
	identitySvc *IdentityService
}

func NewSellerService(repo *repository.SellerRepoExport) *SellerService {
	return &SellerService{repo: repo}
}

func (s *SellerService) WithIdentityService(identitySvc *IdentityService) *SellerService {
	s.identitySvc = identitySvc
	return s
}

func (s *SellerService) GetStats(ctx context.Context, sellerID int) (*repository.SellerStats, error) {
	return s.repo.GetStats(ctx, sellerID)
}

func (s *SellerService) GetProfile(ctx context.Context, sellerID int) (*models.User, error) {
	return s.repo.GetProfile(ctx, sellerID)
}

func (s *SellerService) UpdateProfile(ctx context.Context, u *models.User) error {
	if err := s.repo.UpdateProfile(ctx, u); err != nil {
		if strings.Contains(err.Error(), "users_email_key") {
			return errors.New("email address already in use by another account")
		}
		return err
	}
	return nil
}

func (s *SellerService) ListTransactions(ctx context.Context, sellerID int) ([]models.Transaction, error) {
	return s.repo.ListTransactionsBySeller(ctx, sellerID)
}

func (s *SellerService) ListProductsWithFee(ctx context.Context, sellerID int) ([]models.Product, error) {
	return s.repo.ListProductsWithFee(ctx, sellerID)
}

func (s *SellerService) DeleteProduct(ctx context.Context, productID, sellerID int) error {
	return s.repo.DeleteProduct(ctx, productID, sellerID)
}

// RecordListingFeePayment stores the seller's payment reference for admin verification.
// Sets fee_payment_pending=true so admin can see it needs review.
// fee_paid remains FALSE until admin explicitly verifies the payment.
// The product stays in 'pending' status until admin approves.
func (s *SellerService) RecordListingFeePayment(ctx context.Context, sellerID int, req dto.ListingFeePaymentRequest) error {
	return s.repo.RecordListingFeePayment(ctx, sellerID, req)
}

// ── Order Requests ────────────────────────────────────────────────────────────

func (s *SellerService) CreateOrderRequest(ctx context.Context, req dto.CreateOrderRequest) (*models.OrderRequest, error) {
	if req.BuyerID != nil && *req.BuyerID > 0 {
		// Authenticated contact details come from the registered account. Ignore any
		// client-supplied name, phone, or email; there is no verified alternate-contact flow.
		buyer, err := s.repo.GetProfile(ctx, *req.BuyerID)
		if err != nil || buyer == nil || !buyer.IsActive {
			return nil, errors.New("authenticated account not available")
		}
		req.BuyerName, req.BuyerPhone, req.BuyerEmail = buyer.Name, buyer.Phone, buyer.Email
		req.BuyerTier = buyer.BuyerTier
	}
	if strings.TrimSpace(req.BuyerName) == "" || strings.TrimSpace(req.BuyerPhone) == "" {
		return nil, errors.New("buyer_name and buyer_phone are required")
	}
	phoneRes := validations.ValidateEthiopianPhone(req.BuyerPhone)
	if !phoneRes.Valid {
		return nil, errors.New("invalid Ethiopian phone number for buyer_phone")
	}
	req.BuyerPhone = phoneRes.Normalized

	if req.OfferPrice != nil && *req.OfferPrice <= 0 {
		return nil, errors.New("offer_price must be greater than zero")
	}

	if req.ProductID <= 0 {
		return nil, errors.New("product_id is required")
	}
	sellerID, requiredTier, err := s.repo.GetProductSellerIDAndTier(ctx, req.ProductID)
	if err != nil {
		return nil, errors.New("product not found or not available")
	}

	// Security: Prevent self-ordering wash trading
	if req.BuyerID != nil && *req.BuyerID == sellerID {
		return nil, errors.New("cannot create an order request on your own product")
	}
	if sellerUser, err := s.repo.GetProfile(ctx, sellerID); err == nil && sellerUser != nil {
		sellerPhone := validations.ValidateEthiopianPhone(sellerUser.Phone)
		if sellerPhone.Valid && sellerPhone.Normalized == req.BuyerPhone {
			return nil, errors.New("cannot create an order request on your own product")
		}
	}

	// Enforce order hierarchy:
	// normal product → any buyer
	// gold product   → buyer must be gold or premium
	// premium product → buyer must be premium
	// BUG FIX #5: Updated argument order to match new TierAllowed signature
	if !TierAllowed(req.BuyerTier, requiredTier) {
		return nil, fmt.Errorf("this product requires a %s buyer account to place an order", requiredTier)
	}
	o := &models.OrderRequest{
		ProductID:        req.ProductID,
		SellerID:         sellerID,
		BuyerID:          req.BuyerID,
		BuyerName:        req.BuyerName,
		BuyerPhone:       req.BuyerPhone,
		BuyerEmail:       req.BuyerEmail,
		Message:          req.Message,
		OfferPrice:       req.OfferPrice,
		BuyerTierAtOrder: req.BuyerTier,
	}
	id, err := s.repo.CreateOrderRequest(ctx, o)
	if err != nil {
		return nil, err
	}
	o.ID = id
	o.Status = "pending"
	return o, nil
}

func (s *SellerService) ListOrders(ctx context.Context, sellerID int) ([]models.OrderRequest, error) {
	return s.repo.ListOrdersBySeller(ctx, sellerID)
}

func (s *SellerService) UpdateOrderStatus(ctx context.Context, orderID, sellerID int, req dto.UpdateOrderRequest) error {
	allowed := map[string]bool{"contacted": true, "accepted": true, "declined": true, "completed": true, "closed": true, "cancelled": true}
	if !allowed[req.Status] {
		return errors.New("invalid status")
	}
	return s.repo.UpdateOrderStatus(ctx, orderID, sellerID, req.Status, req.SellerNote)
}

func (s *SellerService) CancelBuyerOrder(ctx context.Context, orderID, buyerID int) error {
	return s.repo.CancelBuyerOrder(ctx, orderID, buyerID)
}

// ── Tier Upgrade Requests ─────────────────────────────────────────────────────

// SubmitUpgradeRequest validates and stores a progressive tier upgrade payment request.
func (s *SellerService) SubmitUpgradeRequest(ctx context.Context, sellerID int, requestedTier, paymentMethod, payerPhone, reference, notes string, amount float64) (int, error) {
	requestedTier = strings.ToLower(strings.TrimSpace(requestedTier))
	if requestedTier != "gold" && requestedTier != "premium" && requestedTier != "ultra" {
		return 0, errors.New("requested_tier must be gold, premium, or ultra")
	}
	validMethods := map[string]bool{"telebirr": true, "ethio_telecom": true}
	if !validMethods[paymentMethod] {
		return 0, errors.New("payment_method must be telebirr or ethio_telecom")
	}
	if payerPhone == "" {
		return 0, errors.New("payer_phone is required")
	}
	phoneResult := validations.ValidateEthiopianPhone(payerPhone)
	if !phoneResult.Valid {
		return 0, errors.New("invalid Ethiopian phone number for payer_phone")
	}
	payerPhone = phoneResult.Normalized

	if reference == "" {
		return 0, errors.New("payment reference is required")
	}
	if amount <= 0 {
		return 0, errors.New("amount must be greater than zero")
	}
	// Verify user exists and enforce progressive upgrade NORMAL -> GOLD -> PREMIUM -> ULTRA
	profile, err := s.repo.GetProfile(ctx, sellerID)
	if err != nil {
		return 0, errors.New("account not found")
	}
	curTier := profile.EffectiveTier()
	if TierRank[requestedTier] != TierRank[curTier]+1 {
		return 0, fmt.Errorf("progressive membership upgrade required: %s cannot skip directly to %s", curTier, requestedTier)
	}
	var maskedID string
	var carryOver, phoneVerified bool
	if s.identitySvc != nil {
		kycReq, kycErr := s.identitySvc.ValidateUpgradeKYC(ctx, sellerID, "seller", requestedTier, payerPhone)
		if kycErr != nil {
			return 0, kycErr
		}
		if kycReq != nil {
			maskedID = kycReq.NationalIDMasked
			carryOver = kycReq.CanCarryOverNationalID
			phoneVerified = kycReq.HasIntegratedPhoneVerified
		}
	}
	return s.repo.SubmitUpgradeRequestWithKYC(ctx, sellerID, requestedTier, paymentMethod, payerPhone, reference, notes, amount, maskedID, carryOver, phoneVerified)
}

// GetUpgradeRequests returns the seller's upgrade request history.
func (s *SellerService) GetUpgradeRequests(ctx context.Context, sellerID int) ([]map[string]interface{}, error) {
	return s.repo.GetUpgradeRequests(ctx, sellerID)
}

// ListNotifications returns seller notifications (expiry alerts, etc.).
func (s *SellerService) ListNotifications(ctx context.Context, sellerID int) ([]map[string]interface{}, error) {
	return s.repo.ListNotifications(ctx, sellerID)
}

// MarkNotificationRead marks a seller notification as read.
func (s *SellerService) MarkNotificationRead(ctx context.Context, notifID, sellerID int) error {
	return s.repo.MarkNotificationRead(ctx, notifID, sellerID)
}

// CreateNotification inserts a notification for a seller. Fire-and-forget safe.
func (s *SellerService) CreateNotification(ctx context.Context, sellerID int, title, message, ntype string) error {
	return s.repo.CreateSellerNotification(ctx, sellerID, title, message, ntype)
}

// UpdatePreference updates a seller's listing preference.
func (s *SellerService) UpdatePreference(ctx context.Context, sellerID int, preference string) error {
	return s.repo.UpdatePreference(ctx, sellerID, preference)
}
