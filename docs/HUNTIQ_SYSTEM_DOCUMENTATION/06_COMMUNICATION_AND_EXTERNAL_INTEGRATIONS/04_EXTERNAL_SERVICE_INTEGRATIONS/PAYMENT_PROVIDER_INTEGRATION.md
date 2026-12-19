# Payment Provider Integration Boundary

**Pillar:** 06  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED` provider interface; live providers are blocked.

The `payment.Provider` interface in `backend/internal/payment/adapter.go` defines provider code/name, configuration, health, initiation, verification, and webhook methods. Telebirr and CBE implementations currently return integration-pending errors; the development simulator is a separate, restricted test adapter. An interface implementation does not establish a genuine payment integration.

## Current providers

| Provider | State |
|---|---|
| `demo_mock` | Test-only simulator; no funds move and it cannot prove provider payment. |
| Telebirr | Adapter fails closed pending official merchant flow, keys, callback/query validation, and end-to-end tests. |
| CBE | Explicit pending adapter; merchant integration unavailable. |
| Ethio Telecom generic payment | Pending provider boundary; not verified as a live merchant integration. |
| Chapa | No supported adapter verified. |

## Integration requirements

Before adding or enabling a production provider, document the official merchant contract, server-side credential storage, authenticated initiation/query/callback semantics, amount/currency/order binding, replay and idempotency rules, failure/reconciliation process, audit fields, and test evidence. Do not specify provider endpoints or signature algorithms without official integration material.
