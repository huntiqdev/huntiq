# DOC-06-04-06 | Payment Provider Integration
**Pillar:** 06 | **Status:** IMPLEMENTED (Telebirr demo) | **Reviewed:** 2026-12-10

## Canonical Specification
See `05_FINANCIAL.../02_PAYMENT_PROCESSING/TELEBIRR_INTEGRATION.md`.

## Provider Interface
```go
type Provider interface {
    ProviderCode() string
    InitiatePayment(ctx, order *models.PaymentOrder) (*InitiateResult, error)
    VerifyPayment(ctx, order *models.PaymentOrder) (*VerificationResult, error)
    ProcessWebhook(ctx, rawBody, signature) (*WebhookResult, error)
    HealthCheck(ctx) error
}
```
Both `TelebirrAdapter` and `EthioTelecomAdapter` implement this interface.

## Provider Configurations
Stored in `provider_configs` table: provider_code, is_enabled, api_endpoint, app_id, app_key_masked, short_code, notify_url, return_url, extra_config (jsonb).

## Adding New Providers (CBE, Chapa)
1. Implement `payment.Provider` interface
2. Register in `resolveAdapter()` in `payment_service.go`
3. Add env vars for credentials
4. Add webhook exempt path in CSRF middleware
5. Test in demo mode before production switch
