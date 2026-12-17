# DOC-05-02-04 | CBE Integration
**Document ID:** DOC-05-02-04 | **Pillar:** 05 | **Status:** NOT_IMPLEMENTED | **Reviewed:** 2026-12-10

## Current State
Commercial Bank of Ethiopia (CBE) is NOT implemented as a payment provider.

Only a webhook exempt path exists in the CSRF middleware:
`ExemptPaths: []string{"/api/cbe/webhook", ...}`

No CBE service, handler, model, or adapter was found in the codebase.

## Why Referenced
The CSRF middleware exempts webhook paths for future providers. The exempt path was added
speculatively but no implementation backs it.

## Future Requirement (PLANNED, P2)
CBE Birr is a significant Ethiopian payment channel. Implementation would follow the same `payment.Provider` interface:
```go
type Provider interface {
    ProviderCode() string
    InitiatePayment(ctx, order *models.PaymentOrder) (*InitiateResult, error)
    VerifyPayment(ctx, order *models.PaymentOrder) (*VerificationResult, error)
    ProcessWebhook(ctx, rawBody []byte, signature string) (*WebhookResult, error)
    HealthCheck(ctx context.Context) error
}
```
Configuration would mirror Telebirr: app credentials, API endpoint, notify/return URLs via env vars.

## Acceptance Criteria
1. CBE payment adapter implements `payment.Provider` interface
2. Registered in payment service `resolveAdapter()`
3. Webhook handler processes CBE callbacks
4. HMAC signature verification implemented
5. Integration tests pass in demo mode
6. `CBE_APP_ID`, `CBE_APP_KEY`, `CBE_API_ENDPOINT` env vars documented
