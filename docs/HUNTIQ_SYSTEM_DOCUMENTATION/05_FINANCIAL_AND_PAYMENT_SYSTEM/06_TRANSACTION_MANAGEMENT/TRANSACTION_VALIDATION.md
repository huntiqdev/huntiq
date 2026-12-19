# Order and Payment Record Validation

**Document ID:** DOC-05-06-04  
**Pillar:** 05 — Financial and Payment System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Order request validation

The shared order-request service validates buyer contact fields, Ethiopian phone format, self-ordering, listing availability and buyer-tier eligibility. Authenticated identity fields are sourced from the account profile. An order request records interest and status; it is not a verified purchase or payment.

See `backend/internal/service/seller_service.go` and the [API endpoint register](../../10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/ENDPOINT_REGISTER.md).

## Seller agreement reports

`POST /api/transactions` validates listing ownership, active listing state, buyer details, phone, and a finite positive amount. It stores a pending, unverified reported-agreement record with zero broker fee and seller proceeds. This record is not a payment receipt or settlement.

## Payment record and provider validation

Payment orders, duplicate provider-reference claims, membership upgrade records, and admin evidence-review records are stored as separate internal states. A user-entered reference is only a claim until the documented independent review is completed.

Telebirr and CBE production adapters currently fail closed. No production Telebirr HMAC callback verification or live provider settlement was established. A registered webhook route or callback field alone is not payment validation. See [payment verification](../02_PAYMENT_PROCESSING/PAYMENT_VERIFICATION.md), [provider integrations](../02_PAYMENT_PROCESSING/PAYMENT_PROVIDER_INTEGRATIONS.md), and the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
