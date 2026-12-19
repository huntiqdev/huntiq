package payment

import (
	"context"
	"errors"

	"github.com/your-org/used-tools-marketplace/internal/models"
)

var ErrEthioTelecomIntegrationPending = errors.New("Ethio Telecom payment integration is pending an official merchant API specification and credentials")

type EthioTelecomAdapterConfig struct {
	MerchantID  string
	APIKey      string
	APIEndpoint string
	NotifyURL   string
	ReturnURL   string
	IsProd      bool
}

type EthioTelecomAdapter struct {
	config EthioTelecomAdapterConfig
}

func NewEthioTelecomAdapter(cfg EthioTelecomAdapterConfig) *EthioTelecomAdapter {
	return &EthioTelecomAdapter{config: cfg}
}

func (a *EthioTelecomAdapter) ProviderCode() string {
	return "ethio_telecom"
}

func (a *EthioTelecomAdapter) ProviderName() string {
	return "Ethio Telecom TelePay / Direct Carrier Billing"
}

func (a *EthioTelecomAdapter) IsConfigured() bool {
	return false
}

func (a *EthioTelecomAdapter) HealthCheck(ctx context.Context) error {
	return ErrEthioTelecomIntegrationPending
}

func (a *EthioTelecomAdapter) InitiatePayment(ctx context.Context, order *models.PaymentOrder) (*InitiateResult, error) {
	return nil, ErrEthioTelecomIntegrationPending
}

func (a *EthioTelecomAdapter) VerifyPayment(ctx context.Context, order *models.PaymentOrder) (*VerificationResult, error) {
	return nil, ErrEthioTelecomIntegrationPending
}

func (a *EthioTelecomAdapter) ProcessWebhook(ctx context.Context, rawBody []byte, signature string) (*WebhookResult, error) {
	return nil, ErrEthioTelecomIntegrationPending
}
