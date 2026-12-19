# Telebirr Integration Status

**Document ID:** DOC-05-02-TB  
**Review date:** 2026-12-18  
**Implementation status:** `BLOCKED` for production payments

## Current state

HUNTIQ has Telebirr provider types, configuration fields, routes, and service boundaries. The current `TelebirrAdapter` and legacy `TelebirrService` deliberately return a pending-integration error for health checks, initiation, verification, and webhooks. Configuration values alone do not enable genuine payment processing. No merchant credentials, official integration specification, provider callback verification, or end-to-end settlement were verified.

The development `demo_mock` adapter is a separate test simulator. Its records and decisions are explicitly test-only and move no money. It is not a Telebirr sandbox unless the provider independently confirms that environment.

## Implemented boundaries

| Component | Current behavior |
|---|---|
| Provider selection | `PaymentService.resolveAdapter()` can construct the Telebirr adapter from server-side provider settings. |
| Telebirr adapter | Fails closed with `ErrTelebirrIntegrationPending`; does not create a checkout URL, verify an order, or accept a callback as proof. |
| Legacy `/api/telebirr/*` routes | Order creation and callback handling return unavailable while the official integration is pending; status/list routes expose only stored data. |
| Development simulator | Uses `demo_mock`, is rejected in production mode, and has separate test-account/database/permission gates. |
| Entitlement activation | Must follow verified production payment or an explicit authorized entitlement decision; internal references are not proof. |

Sources: `backend/internal/payment/telebirr_adapter.go`, `backend/internal/service/telebirr_service.go`, `backend/internal/service/payment_service.go`, `backend/internal/payment/demo_adapter.go`, `backend/internal/handler/telebirr_handler.go`, and routes in `backend/cmd/api/routes.go`.

## Production prerequisites

Production use remains blocked until HUNTIQ has an approved official merchant flow, merchant-issued credentials and keys, provider-specific request signing, authenticated callback and server-side query verification, amount/currency/order binding, replay protection, idempotent state transitions, reconciliation, and end-to-end tests against the provider's supported test environment. No provider endpoint or signing scheme is specified here because none was verified for HUNTIQ.

Do not set production payment mode or communicate that a payment was accepted based only on an internal order ID, submitted reference, adapter configuration, or a successful development simulator decision. See [payment verification](PAYMENT_VERIFICATION.md), [payment lifecycle](PAYMENT_LIFECYCLE.md), and the [payment/OTP audit matrix](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/PAYMENT_AND_OTP_EXISTING_VS_MISSING_MATRIX.md).
