package payment

import (
	"context"
	"errors"
	"testing"

	"github.com/your-org/used-tools-marketplace/internal/models"
)

func TestTelebirrAdapterNeverClaimsIntegrationFromPlaceholderCredentials(t *testing.T) {
	adapter := NewTelebirrAdapter(TelebirrAdapterConfig{
		AppID:       "placeholder-app",
		AppKey:      "placeholder-secret",
		ShortCode:   "12345",
		APIEndpoint: "https://example.invalid",
		IsProd:      true,
	})
	if adapter.IsConfigured() {
		t.Fatal("placeholder fields must not enable Telebirr")
	}
	if err := adapter.HealthCheck(context.Background()); !errors.Is(err, ErrTelebirrIntegrationPending) {
		t.Fatalf("HealthCheck() error = %v, want ErrTelebirrIntegrationPending", err)
	}
	if _, err := adapter.InitiatePayment(context.Background(), &models.PaymentOrder{OrderID: "internal-ref"}); !errors.Is(err, ErrTelebirrIntegrationPending) {
		t.Fatalf("InitiatePayment() error = %v, want ErrTelebirrIntegrationPending", err)
	}
	if _, err := adapter.VerifyPayment(context.Background(), &models.PaymentOrder{Status: models.PaymentStatusSuccessful}); !errors.Is(err, ErrTelebirrIntegrationPending) {
		t.Fatalf("VerifyPayment() error = %v, want ErrTelebirrIntegrationPending", err)
	}
	if _, err := adapter.ProcessWebhook(context.Background(), []byte(`{"trade_status":"Completed"}`), "anything"); !errors.Is(err, ErrTelebirrIntegrationPending) {
		t.Fatalf("ProcessWebhook() error = %v, want ErrTelebirrIntegrationPending", err)
	}
}

func TestEthioTelecomAdapterDoesNotTreatGenericSettingsAsMerchantIntegration(t *testing.T) {
	adapter := NewEthioTelecomAdapter(EthioTelecomAdapterConfig{
		MerchantID:  "placeholder-merchant",
		APIKey:      "placeholder-secret",
		APIEndpoint: "https://example.invalid",
		IsProd:      true,
	})
	if adapter.IsConfigured() {
		t.Fatal("unverified generic API settings must not enable payment acceptance")
	}
	if err := adapter.HealthCheck(context.Background()); !errors.Is(err, ErrEthioTelecomIntegrationPending) {
		t.Fatalf("HealthCheck() error = %v, want ErrEthioTelecomIntegrationPending", err)
	}
	if _, err := adapter.ProcessWebhook(context.Background(), []byte(`{"status":"SUCCESS"}`), "anything"); !errors.Is(err, ErrEthioTelecomIntegrationPending) {
		t.Fatalf("ProcessWebhook() error = %v, want ErrEthioTelecomIntegrationPending", err)
	}
}

func TestDevelopmentSimulatorCreatesNoProviderEvidenceAndCannotSelfApprove(t *testing.T) {
	adapter := NewDemoMockAdapter("")
	result, err := adapter.InitiatePayment(context.Background(), &models.PaymentOrder{
		OrderID: "HUNTIQ-INTERNAL-REF", Amount: 500, Currency: "ETB",
	})
	if err != nil {
		t.Fatalf("InitiatePayment() error = %v", err)
	}
	if result.ProviderTxID != "" || result.CheckoutURL != "" {
		t.Fatalf("simulator must not fabricate provider evidence: %+v", result)
	}
	if result.ExtraData["test_only"] != true {
		t.Fatalf("simulator request is not marked test only: %+v", result.ExtraData)
	}
	if _, err := adapter.VerifyPayment(context.Background(), &models.PaymentOrder{OrderID: "HUNTIQ-INTERNAL-REF"}); err == nil {
		t.Fatal("simulator verification must not approve an order")
	}
	if _, err := adapter.ProcessWebhook(context.Background(), []byte(`{"status":"SUCCESSFUL"}`), "valid-looking"); err == nil {
		t.Fatal("simulator callbacks must not be accepted")
	}
}

func TestCBEAdapterIsExplicitlyPendingWithoutMerchantAgreement(t *testing.T) {
	adapter := NewCBEAdapter()
	if adapter.IsConfigured() {
		t.Fatal("CBE must remain unavailable without an official merchant integration")
	}
	if err := adapter.HealthCheck(context.Background()); !errors.Is(err, ErrCBEIntegrationPending) {
		t.Fatalf("HealthCheck() error = %v, want ErrCBEIntegrationPending", err)
	}
	if _, err := adapter.InitiatePayment(context.Background(), &models.PaymentOrder{OrderID: "internal"}); !errors.Is(err, ErrCBEIntegrationPending) {
		t.Fatalf("InitiatePayment() error = %v, want ErrCBEIntegrationPending", err)
	}
}
