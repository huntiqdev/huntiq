package service

import (
	"context"
	"errors"
	"math"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/pkg/dto"
	"github.com/your-org/used-tools-marketplace/pkg/validations"
)

type TransactionService struct {
	repo     *repository.TransactionRepo
	userRepo *repository.UserRepo
}

func NewTransactionService(repo repository.TransactionRepository, _ repository.ProductRepository, userRepo repository.UserRepository) *TransactionService {
	// productRepo is no longer needed here — the pre-check is now inside the DB transaction.
	return &TransactionService{repo: repo, userRepo: userRepo}
}

// WithReferralService is retained for source compatibility. Reported agreements
// are unverified and must not create referral commission.
func (s *TransactionService) WithReferralService(_ *ReferralService) *TransactionService {
	return s
}

func (s *TransactionService) Create(ctx context.Context, sellerID int, req dto.CreateTransactionRequest) (*models.Transaction, error) {
	if req.BuyerName == "" || req.BuyerPhone == "" {
		return nil, errors.New("buyer_name and buyer_phone are required")
	}
	if req.ProductID <= 0 {
		return nil, errors.New("product_id is required")
	}
	if req.Amount <= 0 || math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) || req.Amount > 9999999999.99 {
		return nil, errors.New("amount must be finite, greater than zero, and no more than 9,999,999,999.99")
	}

	phoneRes := validations.ValidateEthiopianPhone(req.BuyerPhone)
	if !phoneRes.Valid {
		return nil, errors.New("invalid Ethiopian phone number for buyer_phone")
	}
	req.BuyerPhone = phoneRes.Normalized

	// Security: Prevent self-contact using the authenticated seller identity and normalized phone.
	if s.userRepo != nil && sellerID > 0 {
		sellerUser, err := s.userRepo.GetByID(ctx, sellerID)
		if err == nil && sellerUser != nil {
			sellerPhone := validations.ValidateEthiopianPhone(sellerUser.Phone)
			if sellerPhone.Valid && sellerPhone.Normalized == req.BuyerPhone {
				return nil, errors.New("cannot create a transaction with your own phone number as the buyer")
			}
		}
	}

	t := &models.Transaction{
		ProductID:  req.ProductID,
		BuyerName:  req.BuyerName,
		BuyerPhone: req.BuyerPhone,
		Amount:     req.Amount,
		Notes:      req.Notes,
	}

	// Store a seller-submitted unverified report; never mark the listing sold or
	// calculate fees, seller proceeds, tier progress, or a referral commission.
	_, err := s.repo.CreateReportedAgreement(ctx, sellerID, t)
	if err != nil {
		return nil, err
	}

	return t, nil
}

// UpdateStatus allows admin to close or cancel a reported agreement record.
func (s *TransactionService) UpdateStatus(ctx context.Context, txID int, status string) error {
	if status == "completed" {
		status = "closed"
	} // legacy admin API alias
	valid := map[string]bool{"closed": true, "cancelled": true}
	if !valid[status] {
		return errors.New("status must be closed or cancelled")
	}
	return s.repo.UpdateStatus(ctx, txID, status)
}
