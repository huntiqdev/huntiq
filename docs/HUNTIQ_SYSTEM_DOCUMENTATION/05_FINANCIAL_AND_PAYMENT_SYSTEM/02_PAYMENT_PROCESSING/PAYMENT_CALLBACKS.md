# Payment Callback Handling
**Pillar:** 05 — Financial and Payment System  
**Source:** `backend/cmd/api/routes.go` and payment provider services/adapters.  

**Review date:** 2026-12-18  
**Implementation status:** `BLOCKED` for production provider callbacks

## Registered paths

The API registers `/api/payments/webhook/:provider` and `/api/telebirr/webhook`. Additional provider-named paths may be exempted from CSRF or geographic middleware. A registered or exempt path is not evidence that the provider callback is implemented or authenticated.

Current Telebirr and CBE provider services return an integration-pending error. No provider-specific signature, callback retry contract, or successful production callback was verified. Do not assume that a webhook sender retries or that an internal HMAC authenticates a real provider.

## Required behavior before activation

A production callback handler must authenticate the provider according to its official merchant contract, bind the callback to an existing server-created order, validate expected amount and currency, reject expired or duplicate events, perform an idempotent state transition, and preserve an auditable event. Success must not be inferred from callback payload fields alone. Reconciliation must compare callback outcomes with the provider's server-side status or settlement source.

Development simulator decisions use a separate development route and do not pass through production provider callbacks. They cannot activate production entitlements.

See [payment verification](PAYMENT_VERIFICATION.md), [provider integrations](PAYMENT_PROVIDER_INTEGRATIONS.md), and [`backend/cmd/api/routes.go`](../../../../backend/cmd/api/routes.go).
