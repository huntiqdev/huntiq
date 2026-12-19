package payment

import (
	"context"
	"errors"

	"github.com/your-org/used-tools-marketplace/internal/models"
)

var ErrCBEIntegrationPending = errors.New("CBE payment integration is pending an official merchant specification and agreement")

// CBEAdapter reserves the provider boundary without assuming that CBE exposes
// any particular merchant API, callback, query, or refund capability.
type CBEAdapter struct{}

func NewCBEAdapter() *CBEAdapter { return &CBEAdapter{} }

func (a *CBEAdapter) ProviderCode() string { return "cbe" }

func (a *CBEAdapter) ProviderName() string { return "Commercial Bank of Ethiopia" }

func (a *CBEAdapter) IsConfigured() bool { return false }

func (a *CBEAdapter) HealthCheck(context.Context) error { return ErrCBEIntegrationPending }

func (a *CBEAdapter) InitiatePayment(context.Context, *models.PaymentOrder) (*InitiateResult, error) {
	return nil, ErrCBEIntegrationPending
}

func (a *CBEAdapter) VerifyPayment(context.Context, *models.PaymentOrder) (*VerificationResult, error) {
	return nil, ErrCBEIntegrationPending
}

func (a *CBEAdapter) ProcessWebhook(context.Context, []byte, string) (*WebhookResult, error) {
	return nil, ErrCBEIntegrationPending
}
