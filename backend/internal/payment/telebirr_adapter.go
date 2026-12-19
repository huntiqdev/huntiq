package payment

import (
	"context"
	"errors"

	"github.com/your-org/used-tools-marketplace/internal/models"
)

var ErrTelebirrIntegrationPending = errors.New("Telebirr merchant integration is pending official merchant credentials and end-to-end verification")

type TelebirrAdapterConfig struct {
	AppID       string
	AppKey      string
	ShortCode   string
	APIEndpoint string
	NotifyURL   string
	ReturnURL   string
	IsProd      bool
}

type TelebirrAdapter struct {
	config TelebirrAdapterConfig
}

func NewTelebirrAdapter(cfg TelebirrAdapterConfig) *TelebirrAdapter {
	return &TelebirrAdapter{config: cfg}
}

func (a *TelebirrAdapter) ProviderCode() string {
	return "telebirr"
}

func (a *TelebirrAdapter) ProviderName() string {
	return "Ethio Telecom Telebirr SuperApp"
}

func (a *TelebirrAdapter) IsConfigured() bool {
	// The previous implementation only assembled a fabricated URL and used a
	// locally computed HMAC. Credentials alone do not make that a valid
	// Telebirr integration. Keep this provider unavailable until the official
	// merchant flow, RSA signing keys, callback verification key, and query API
	// are implemented and verified against merchant-issued credentials.
	return false
}

func (a *TelebirrAdapter) HealthCheck(ctx context.Context) error {
	return ErrTelebirrIntegrationPending
}

func (a *TelebirrAdapter) InitiatePayment(ctx context.Context, order *models.PaymentOrder) (*InitiateResult, error) {
	return nil, ErrTelebirrIntegrationPending
}

func (a *TelebirrAdapter) VerifyPayment(ctx context.Context, order *models.PaymentOrder) (*VerificationResult, error) {
	return nil, ErrTelebirrIntegrationPending
}

func (a *TelebirrAdapter) ProcessWebhook(ctx context.Context, rawBody []byte, signature string) (*WebhookResult, error) {
	return nil, ErrTelebirrIntegrationPending
}
