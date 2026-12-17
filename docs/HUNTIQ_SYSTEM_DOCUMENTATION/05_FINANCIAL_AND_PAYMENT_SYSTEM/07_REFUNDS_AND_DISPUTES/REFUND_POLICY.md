# DOC-05-07-01 | Refund Policy
**Pillar:** 05 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Scope
Processes refunds for: listing fees, membership upgrade fees, referral commission reversals.
Does NOT process: goods purchased between parties, cash transactions between users.

## Eligibility
Admin-reviewed. No automatic processing. Requests via `POST /api/seller/refunds` or `POST /api/buyer/refunds`.
Fields: transaction_id, product_id, amount, reason, description, evidence_urls[]
