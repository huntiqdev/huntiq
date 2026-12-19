package service

import (
	"context"
	"errors"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
)

var ErrTelebirrServicePending = errors.New("Telebirr payments are unavailable until the official merchant integration is configured and verified")

type TelebirrConfig struct {
	AppID       string
	AppKey      string
	ShortCode   string
	APIEndpoint string
	NotifyURL   string
	ReturnURL   string
}

type TelebirrService struct {
	repo *repository.TelebirrRepo
}

func NewTelebirrService(
	repo *repository.TelebirrRepo,
	_ *ReferralTokenService,
	_ *LedgerService,
	_ *TelebirrConfig,
	_ bool,
) *TelebirrService {
	return &TelebirrService{repo: repo}
}

// CreatePaymentOrder is disabled until the official merchant API contract,
// signing keys, and checkout configuration have been verified end to end.
func (s *TelebirrService) CreatePaymentOrder(ctx context.Context, userID int, amount float64, orderType, title string) (*models.TelebirrOrder, string, error) {
	return nil, "", ErrTelebirrServicePending
}

// HandleWebhook rejects all notifications until the official callback signature
// and independent provider-query flow are implemented.
func (s *TelebirrService) HandleWebhook(ctx context.Context, rawBody []byte, signatureHeader string) (*models.TelebirrOrder, error) {
	return nil, ErrTelebirrServicePending
}

func (s *TelebirrService) GetOrderStatus(ctx context.Context, outTradeNo string) (*models.TelebirrOrder, error) {
	return s.repo.GetOrderByOutTradeNo(ctx, outTradeNo)
}

func (s *TelebirrService) GetUserOrders(ctx context.Context, userID, limit, offset int) ([]models.TelebirrOrder, int, error) {
	return s.repo.GetOrdersByUser(ctx, userID, limit, offset)
}
