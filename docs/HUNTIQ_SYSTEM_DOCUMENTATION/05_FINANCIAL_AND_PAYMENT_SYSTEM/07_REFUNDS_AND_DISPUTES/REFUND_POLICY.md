# Refund Request Rules

**Document ID:** DOC-05-07-01  
**Pillar:** 05 — Financial and Payment System  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19

## Implemented request checks

Authenticated buyers and sellers can submit refund requests with an amount, reason, optional description, optional transaction/product IDs, and evidence URLs. Evidence URLs are checked by the media/document URL validator.

When a platform transaction ID is supplied, the backend checks that the requester is the seller or that a buyer's account phone matches the transaction's buyer phone. The request amount cannot exceed that transaction's amount, and a duplicate pending, approved, or processed request for that transaction is rejected.

Requests are recorded as refund_request moderation cases. An administrator other than the requester must review the case. Approved cases need a separate approved central authorization before an administrator can mark them processed.

## Policy boundary

These code checks do not constitute a published customer refund policy or establish which real-world products/services qualify. The request handler accepts optional transaction and product IDs, but a missing transaction ID means the transaction-specific authorization and amount checks do not run. The system does not automatically transfer funds or verify an external refund.

See [Payment Disputes](PAYMENT_DISPUTES.md) and [Refund Processing](REFUND_PROCESSING.md).
