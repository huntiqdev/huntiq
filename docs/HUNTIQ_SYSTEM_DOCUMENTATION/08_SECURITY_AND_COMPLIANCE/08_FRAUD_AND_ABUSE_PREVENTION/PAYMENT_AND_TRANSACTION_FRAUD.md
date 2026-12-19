# Payment and Transaction Fraud Controls
**Pillar:** 08 — Security and Compliance  
**Source:** payment service/adapters, verification workflow, and migrations 073–076.  

**Review date:** 2026-12-19  
**Implementation status:** `PARTIALLY_IMPLEMENTED`

## Business boundary

The `transactions` table may record a party-declared marketplace outcome. It is not necessarily a provider payment receipt. Membership/listing-fee payment orders are separate records. HUNTIQ does not currently provide verified goods checkout, escrow, or seller payout.

## Current controls and gaps

| Risk | Existing evidence | Current limit |
|---|---|---|
| Forged provider callback | Telebirr and CBE services/adapters fail closed while provider integration is pending. | No production callback verification or provider settlement flow is implemented; do not claim an HMAC scheme. |
| Fake payment reference | Migration 076 stores user claims separately from evidence and requires an investigator plus a different reviewer to verify a case. | Reviewers must inspect an external provider query or settlement record; HUNTIQ does not fetch it automatically. Migration/database execution is unverified. |
| Test payment mistaken for real money | `demo_mock` is development-only and explicitly test-labeled; simulator decisions are stored separately and append-only. | Runtime test database/account isolation must be checked per environment. |
| Duplicate or reused reference | Payment verification workflow normalizes claims and records first-claim/duplicate relationships. | Cross-provider reconciliation and provider event idempotency are not production-verified. |
| Referral abuse | Referral and wallet code records qualifying activity and related states. | Self-referral, concurrent reward, reversal, and payout correctness are not comprehensively verified. |
| Admin collusion or unauthorized decisions | Permission gates and high-risk approval records; migration 073 prevents requester self-decision and duplicate approver votes. | Only selected domain operations consume approvals. DB trigger behavior is unverified against PostgreSQL. |

## Required production behavior

Keep production payment unavailable until the selected provider's official merchant API, credential/key lifecycle, callback and server-side query authentication, amount/currency/order binding, replay controls, reconciliation, and end-to-end tests are completed. Keep user claims, provider evidence, finance review, payment order state, and entitlement state distinct. Never grant paid access from an internal reference or development simulator.

Sources: `backend/internal/payment/`, `backend/internal/service/payment_service.go`, payment verification services/handlers, migrations 073–076, and the [payment status report](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/PAYMENT_AND_OTP_PROMPT_B_IMPLEMENTATION_STATUS.md).
