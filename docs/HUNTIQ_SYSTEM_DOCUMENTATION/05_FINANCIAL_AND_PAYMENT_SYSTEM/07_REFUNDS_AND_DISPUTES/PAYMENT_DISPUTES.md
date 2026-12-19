# Payment Disputes and Refund Requests

**Document ID:** DOC-05-07-03  
**Pillar:** 05 — Financial and Payment System  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19

## Current dispute-related paths

Buyers and sellers can submit refund/dispute requests through /api/buyer/refunds and /api/seller/refunds. When a platform transaction ID is supplied, the repository checks transaction scope, requester authority, and that the requested amount does not exceed the transaction amount. Requests are stored as refund_request moderation cases and reviewed by an administrator.

Payment-provider verification cases are a separate workflow: the user submits payment evidence, an investigator records evidence, and an authorized verifier decides the case. This workflow does not query or settle a provider account automatically.

Abuse reports (POST /api/reports) and account appeals (POST /api/appeals) are separate case types; neither is a payment dispute.

## Limits

The code does not implement buyer-seller arbitration for goods, escrow, chargebacks, automatic provider reversal, or proof of a manual transfer. A recorded refund reference and processed case status represent an administrative record, not independently verified settlement.

See [Refund Processing](REFUND_PROCESSING.md) for review and execution authorization.
