package payment

import (
	"context"
	"errors"

	"github.com/your-org/used-tools-marketplace/internal/models"
)

// DemoMockAdapter creates an internal test payment request. It cannot verify,
// settle, or approve a payment; the restricted development workspace records
// the only supported simulator decision.
type DemoMockAdapter struct{}

func NewDemoMockAdapter(_ string) *DemoMockAdapter { return &DemoMockAdapter{} }

func (a *DemoMockAdapter) ProviderCode() string { return "demo_mock" }

func (a *DemoMockAdapter) ProviderName() string { return "HUNTIQ Test Payment Simulator" }

func (a *DemoMockAdapter) HealthCheck(context.Context) error { return nil }

func (a *DemoMockAdapter) InitiatePayment(_ context.Context, order *models.PaymentOrder) (*InitiateResult, error) {
	if order == nil || order.OrderID == "" || order.Amount <= 0 || order.Currency != "ETB" {
		return nil, errors.New("invalid test payment request")
	}
	return &InitiateResult{
		Instructions: "TEST ONLY — no money is moved. An authorized development administrator must decide this request.",
		ExtraData: map[string]interface{}{
			"test_only":       true,
			"environment":     "demo",
			"approval_source": "restricted_development_workspace",
		},
	}, nil
}

func (a *DemoMockAdapter) VerifyPayment(context.Context, *models.PaymentOrder) (*VerificationResult, error) {
	return nil, errors.New("test payments can only be decided in the restricted development workspace")
}

func (a *DemoMockAdapter) ProcessWebhook(context.Context, []byte, string) (*WebhookResult, error) {
	return nil, errors.New("simulator callbacks are not accepted")
}
