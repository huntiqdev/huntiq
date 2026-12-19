# Payment Verification
**Pillar:** 05 — Financial and Payment System  
**Source:** payment services/adapters and migration 076.  

**Review date:** 2026-12-18  
**Implementation status:** `PARTIALLY_IMPLEMENTED`

## Verification boundary

Payment verification means evidence from a configured provider or an authorized, independently evidenced review tied to the exact order. These values are not proof on their own: HUNTIQ order IDs, user-entered transaction references, provider configuration fields, or a development simulator decision.

## Current provider behavior

- The Telebirr, CBE, and generic Ethio Telecom adapters currently fail closed. Do not document HMAC or another callback signature as implemented unless the official provider contract and code path are verified.
- The development simulator records a test-only decision for an allowlisted test account and isolated test database. It cannot confirm real payment.
- Migration 076 introduces a payment-reference verification case and event workflow. A reference remains pending until a permitted finance reviewer records evidence and a separate authorized reviewer decides the case. Current reviewer evidence may require an external provider query or approved settlement record.
- The workflow does not provide an automated provider query, general settlement reconciliation, or provider refund.

## Minimum production verification requirements

Before enabling a provider, document and test its official merchant flow, signature/authorization scheme, callback origin, server-side status query, amount/currency/order binding, replay protection, duplicate handling, timeouts, and reconciliation. Provider-specific rules must come from the official integration materials available to the merchant; this document does not invent endpoints or cryptographic schemes.

## Audit and entitlement handling

Store evidence source, external reference, amount, currency, provider identifier, reviewer identity, decision, and reason where the verification workflow supports them. Keep user claim, provider evidence, reviewer decision, payment order state, and entitlement state distinguishable. Link a decision to the exact order and update related state atomically where implemented.

Sources: `backend/internal/service/payment_service.go`, payment adapters under `backend/internal/payment/`, payment exception/verification handlers, migration 076, and the [payment and OTP status report](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/PAYMENT_AND_OTP_PROMPT_B_IMPLEMENTATION_STATUS.md).
