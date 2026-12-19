# Payment Provider Integrations
**Pillar:** 05 — Financial and Payment System  
**Source:** `backend/internal/payment/` and `backend/internal/service/payment_service.go`.  

**Review date:** 2026-12-18  
**Authority:** Provider capability status; see individual integration records for details.

| Provider or mode | Status | Current behavior | Production effect |
|---|---|---|---|
| `demo_mock` | `IMPLEMENTED` for isolated development/test use | Generates an internal test request and requires a restricted development decision. Verification/webhook methods do not provide payment proof. | No money moves; must not activate a production entitlement. |
| Telebirr | `BLOCKED` | Adapter and legacy service exist but fail closed pending official merchant integration and verification. | No genuine Telebirr payment is supported. |
| CBE | `BLOCKED` | `CBEAdapter` explicitly returns an integration-pending error. | No CBE payment is supported. |
| Generic Ethio Telecom payment adapter | `BLOCKED` | Provider boundary exists but is not verified as a genuine merchant integration. | No production payment is supported. |
| Chapa | `NOT_IMPLEMENTED` | No supported payment adapter was verified. A callback exemption/name alone is not an integration. | No Chapa payment is supported. |

## Safe payment flow

1. The server resolves the operating mode and authoritative amount.
2. Development mode may create a test-only order if test database, allowlisted account, enabled simulator, and required permission checks pass.
3. Production mode requires an enabled, verified provider. Current Telebirr, CBE, and generic Ethio Telecom adapters fail closed.
4. A user-entered reference is stored as a claim for investigation; it does not verify settlement or entitlement.
5. A business entitlement changes only after the required verified payment or explicitly authorized entitlement action.

See [`PAYMENT_VERIFICATION.md`](PAYMENT_VERIFICATION.md), [`TELEBIRR_INTEGRATION.md`](TELEBIRR_INTEGRATION.md), and [`CBE_INTEGRATION_IF_IMPLEMENTED.md`](CBE_INTEGRATION_IF_IMPLEMENTED.md).
