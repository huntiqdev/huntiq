# Central Broker Business Model

**Document ID:** DOC-01-03  
**Pillar:** 01 — Business and Product Architecture  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Business role

HUNTIQ provides listings and connection workflows between people with an opportunity and people interested in it. A buyer or renter enquiry is not a purchase, lease, payment, or completed transaction. A seller-reported agreement remains unverified unless an independent verification process establishes more.

## Current lifecycle evidence

| Record or action | Meaning in the current system | Boundary |
|---|---|---|
| Listing | A published opportunity subject to the listing workflow | Publication is not a transaction. |
| Order request | A buyer/renter expression of interest | It is not a completed sale or lease. |
| Seller agreement report | A seller-submitted report stored as pending and unverified | Current path does not mark the listing sold or calculate fees/proceeds. |
| Admin close/cancel action | Closes or cancels a reported-agreement record | It does not verify settlement. |
| Referral reward | An internal reward record may follow an approved membership upgrade | It is distinct from a broker fee and does not itself prove cash settlement. |

## Revenue and fee boundaries

Listing-fee and membership-pricing code exists, but a genuine production payment provider and end-to-end paid activation have not been verified. The [payment architecture](../05_FINANCIAL_AND_PAYMENT_SYSTEM/01_FINANCIAL_ARCHITECTURE.md) and [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md) describe the current boundaries.

The repository contains a `broker_fee_rate` setting and calculation helpers, but the current seller agreement path stores zero broker fee and zero seller proceeds. A marketplace broker fee charged on a verified completed sale is therefore `NOT_IMPLEMENTED`. Finance columns, views, a configured rate, or a fee helper do not establish collected revenue.

Referral commission records are a separate, partially implemented membership-upgrade reward workflow. Withdrawals can be reviewed and marked paid with a reference, but that action does not transfer money through a provider.

## Not established as platform services

- Escrow or custody of buyer funds.
- Goods checkout, delivery, or seller settlement.
- Verified lease execution or rent collection.
- Automated seller payouts.
- Provider-backed broker commission collection.

## Source anchors

- `backend/internal/service/transaction_service.go`
- `backend/internal/repository/transaction_repo.go`
- `backend/internal/service/admin_service.go`
- `backend/internal/service/referral_service.go`
- `backend/internal/repository/referral_repo.go`
- `backend/internal/worker/commission_confirm_job.go`

See [business rules and constraints](05_BUSINESS_RULES_AND_CONSTRAINTS.md), [broker commission rules](../05_FINANCIAL_AND_PAYMENT_SYSTEM/05_BROKER_COMMISSION/COMMISSION_RULES.md), and the [payment verification](../05_FINANCIAL_AND_PAYMENT_SYSTEM/02_PAYMENT_PROCESSING/PAYMENT_VERIFICATION.md).
