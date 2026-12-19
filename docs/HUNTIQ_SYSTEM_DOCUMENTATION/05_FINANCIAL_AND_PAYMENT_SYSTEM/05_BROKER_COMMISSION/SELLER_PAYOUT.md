# Seller Payout and Referral Withdrawal Boundaries

**Document ID:** DOC-05-05-03  
**Pillar:** 05 — Financial and Payment System  
**Review date:** 2026-12-19  
**Status:** `NOT_IMPLEMENTED` for seller sale payouts; `PARTIALLY_IMPLEMENTED` for referral withdrawal records

## Seller sale payouts

HUNTIQ does not currently provide a verified seller payout flow for marketplace sales. The seller agreement report path writes an unverified record with `broker_fee=0` and `seller_gets=0`; it does not settle a buyer payment, calculate proceeds, or transfer funds to the seller.

## Referral withdrawal workflow

Referral withdrawal requests are stored and can be approved or rejected by administrators. An approved request can be marked paid with an administrator-entered reference, after which the ledger records a settlement entry. The application does not make a Telebirr, bank, or other provider transfer. The external transfer must occur and be verified outside this workflow; the stored reference is not independent proof of payment.

The application enforces maker-checker separation for withdrawal review and settlement. For settlements of ETB 5,000 or more, the approving administrator cannot also mark the request paid. These controls are source-level behavior; live database rollout and operational enforcement were not verified.

## Future work

Any automated seller or referral disbursement requires an approved provider, an authenticated payout API, idempotent request handling, callback or query verification, reconciliation, and end-to-end tests. Escrow is not part of the current implementation. Do not describe a proposed escrow design as an available buyer-protection feature.

See [commission rules](COMMISSION_RULES.md), [payment provider integrations](../02_PAYMENT_PROCESSING/PAYMENT_PROVIDER_INTEGRATIONS.md), and the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
