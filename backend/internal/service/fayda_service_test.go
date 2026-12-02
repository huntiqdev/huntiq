package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/your-org/used-tools-marketplace/internal/config"
)

func TestOfficialNIDPAdapterAndNoMockApproval(t *testing.T) {
	ctx := context.Background()

	t.Run("MockFaydaDevProvider must refuse fake auto-verification", func(t *testing.T) {
		prov := NewMockFaydaDevProvider()
		if _, err := prov.VerifyIdentity(ctx, &FaydaVerificationRequest{
			UserID:       101,
			FIN:          "123456789012",
			ConsentGiven: true,
		}); err == nil {
			t.Fatalf("expected error from deprecated mock provider; fake identity approval must remain disabled")
		}
	})

	t.Run("OfficialEthiopianNIDPAdapter returns honest unavailable state when unconfigured", func(t *testing.T) {
		adapter := NewOfficialEthiopianNIDPAdapter(&config.Config{
			NIDPEnabled: false,
		})
		if adapter.IsConfigured() {
			t.Fatalf("expected unconfigured NIDP adapter")
		}
		res, err := adapter.InitiateVerification(ctx, 101, "123456789012", "nonce-1", "http://localhost/cb")
		if err != nil {
			t.Fatalf("expected structured unavailable result, got error: %v", err)
		}
		if res.Available || res.Status != "unavailable" {
			t.Fatalf("expected Available=false Status=unavailable, got available=%v status=%s", res.Available, res.Status)
		}
		if err := adapter.VerifyWebhookSignature([]byte(`{"status":"verified"}`), "deadbeef"); err == nil {
			t.Fatalf("expected webhook signature verification to fail closed when NIDPWebhookSecret is absent")
		}
	})

	t.Run("OfficialEthiopianNIDPAdapter verifies genuine HMAC callback signatures", func(t *testing.T) {
		secret := "nidp-test-webhook-secret-xyz"
		adapter := NewOfficialEthiopianNIDPAdapter(&config.Config{
			NIDPEnabled:       true,
			NIDPEndpoint:      "https://nidp.example.et",
			NIDPClientID:      "client",
			NIDPClientSecret:  "secret",
			NIDPWebhookSecret: secret,
		})
		payload, _ := json.Marshal(map[string]interface{}{
			"session_uid":      "NID-SESS-123",
			"provider_tx_id":   "NIDP-TX-1",
			"status":           "verified",
			"legal_name":       "Dawit Abebe Bekele",
			"registered_phone": "+251911223344",
		})
		validSig := ComputeCallbackHMAC(secret, payload)
		if err := adapter.VerifyWebhookSignature(payload, validSig); err != nil {
			t.Fatalf("expected valid HMAC signature to pass, got: %v", err)
		}
		if err := adapter.VerifyWebhookSignature(payload, "tampered-sig"); err == nil {
			t.Fatalf("expected tampered signature to fail")
		}
	})
}
