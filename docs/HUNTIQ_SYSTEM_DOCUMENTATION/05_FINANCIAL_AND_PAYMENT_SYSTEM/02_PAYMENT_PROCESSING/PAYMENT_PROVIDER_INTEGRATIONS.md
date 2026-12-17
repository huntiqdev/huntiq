# Payment Provider Integrations

**Document ID:** 05/02/PAYMENT_PROVIDER_INTEGRATIONS  
**Pillar:** 05 — Financial and Payment System  
**Status:** IMPLEMENTED (Telebirr only)

## Provider Abstraction

The payment system uses a provider interface pattern to allow multiple payment methods to coexist. Each provider implements the same interface, and the payment handler selects the provider based on the user's choice or the payment context.

```go
type PaymentProvider interface {
    Name() string
    InitiatePayment(ctx context.Context, req PaymentRequest) (*InitiationResult, error)
    VerifyCallback(ctx context.Context, payload []byte, headers map[string]string) (*CallbackResult, error)
    GetPaymentStatus(ctx context.Context, txnID string) (*StatusResult, error)
}
```

New providers can be added by implementing this interface and registering them with the payment handler.

## Registered Providers

| Provider | Status | Description |
|---|---|---|
| Telebirr | DEMO_MODE | Ethio Telecom mobile money |
| CBE Birr | NOT_IMPLEMENTED | Commercial Bank of Ethiopia mobile banking |
| Chapa | NOT_IMPLEMENTED | Ethiopian payment gateway |
| Amole | NOT_IMPLEMENTED | Dashen Bank mobile payments |
| HelloCash | NOT_IMPLEMENTED | Mobile money service |

## Telebirr Provider

**Handler:** `backend/internal/handler/telebirr_handler.go`  
**Configuration:** `TELEBIRR_*` environment variables

Telebirr provides:
- USSD-based payment for feature phones
- In-app payment for Telebirr app users
- API-based integration for third-party applications

## Payment Method Selection

Currently, Telebirr is the only available method, so selection is automatic. When multiple providers are available:
1. User selects payment method from a list on the checkout page
2. Frontend passes the provider code with the payment initiation request
3. Backend routes to the correct provider implementation

## Provider Configuration

Each provider requires a set of configuration variables. These are loaded from environment variables at startup. Missing required variables for an enabled provider cause the application to fail at startup (fail-fast pattern), preventing silent payment failures.

## Testing Providers

Each provider implementation should have a demo/sandbox mode controlled by an environment variable (e.g., `TELEBIRR_DEMO_MODE=true`). In demo mode:
- Payment initiations are successful immediately
- Callbacks are simulated
- No real money is transferred
