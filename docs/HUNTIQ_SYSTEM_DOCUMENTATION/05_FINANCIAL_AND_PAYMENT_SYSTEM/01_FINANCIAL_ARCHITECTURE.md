# Financial Architecture
**Pillar:** 05 — Financial and Payment System  
**Source:** payment/FPA services, migrations, and provider adapters.  

**Review date:** 2026-12-18  
**Implementation status:** `PARTIALLY_IMPLEMENTED`

## Current scope

HUNTIQ stores membership/listing-fee payment orders, referral and wallet records, marketplace transaction declarations, refund cases, and financial planning records. These are separate workflows and do not collectively establish a full ledger, escrow, checkout, settlement, or seller payout service.

| Domain | Current state |
|---|---|
| Membership/listing charges | Server-side order and pricing code exists. Development simulator is test-only; Telebirr/CBE production adapters fail closed. |
| Marketplace transactions | Enquiry/order and seller-declared completion records do not independently verify buyer payment. |
| Referral/wallet | Internal records and workflows exist; production payout and settlement are not verified. |
| Refunds | Admin review/approval records exist; updating a refund record does not prove provider money movement. |
| Financial planning | FPA records and projections are separate from settled cash. Forecasts must be labeled as forecasts. |
| Audit | Several finance/admin records retain actors, reasons, and decisions; coverage is not uniform across every financial mutation. |

## Trust boundary

A payment order is HUNTIQ's request record. A submitted transaction reference is a claim. Provider evidence and a server-authorized decision are needed before paid entitlements may be activated. No production provider credentials or successful settlement were verified in this audit.

See [payment lifecycle](02_PAYMENT_PROCESSING/PAYMENT_LIFECYCLE.md), [payment verification](02_PAYMENT_PROCESSING/PAYMENT_VERIFICATION.md), and the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
