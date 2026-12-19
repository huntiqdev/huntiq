# Payment Failure Handling
**Pillar:** 05 — Financial and Payment System  
**Source:** payment/SMS services, adapters, and migrations 074–076.  

**Review date:** 2026-12-18  
**Implementation status:** `PARTIALLY_IMPLEMENTED`

## Current failure cases

| Failure | Current safe interpretation | Required handling |
|---|---|---|
| Provider unavailable or adapter pending | Payment has not been verified | Keep order/upgrade pending or fail initiation; do not grant entitlement. |
| Invalid, duplicate, or unrelated reference | Unverified user claim | Reject or retain for investigation without changing payment state. |
| Development simulator rejected/disabled | No test decision recorded | Keep the test order unchanged; never fall through to production approval. |
| SMS/provider delivery failure | Challenge delivery did not complete | Preserve challenge expiry/attempt controls; do not report successful delivery. |
| Reviewer rejection or incomplete evidence | Payment not verified | Record decision/reason and leave entitlement unchanged. |
| Database or transaction failure | State transition is incomplete | Return safe failure and retry only through an idempotent, audited path. |

No verified automatic payment retry policy, provider callback retry schedule, or production settlement timeout was found. Do not document the historical 15-minute timeout or provider-specific recovery behavior as current behavior without source and test evidence.

## Recovery principles

- Separate order creation, provider initiation, external settlement, verification decision, entitlement activation, and user notification.
- Do not convert an internal order/reference into successful settlement.
- Keep test simulator records segregated by environment, test identity, and development permissions.
- Use bounded retries only where the provider contract permits them and where idempotency is enforced.
- Record the actor, reason, evidence source, and affected order for manual decisions.

See [payment lifecycle](PAYMENT_LIFECYCLE.md) and [payment verification](PAYMENT_VERIFICATION.md).
