# DOC-05-06-04 | Transaction Validation
**Pillar:** 05 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Order Request Validation
1. Phone: valid Ethiopian number
2. Self-order: rejected by user ID and by phone number
3. Tier: buyer must meet product access_tier
4. Offer price: must be > 0 if provided
5. Authenticated buyers: contact details from DB, not client-supplied

## Payment Validation
Currency tolerance: 0.1%. Idempotency: payment_provider_reference_claims. HMAC: Telebirr webhook verified. Demo mode: demo_mock blocked.
