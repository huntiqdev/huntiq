# Broker Fee Calculation Helpers

**Document ID:** DOC-05-05-02  
**Pillar:** 05 — Financial and Payment System  
**Review date:** 2026-12-19  
**Status:** `IMPLEMENTED` within calculation scope

## Current behavior

`backend/pkg/fees/calculator.go` and `backend/internal/service/fee_service.go` contain fee calculation helpers. For a non-negative amount, the broker fee helper applies a percentage rate and rounds the fee and seller remainder to two decimal places. A negative rate selects the configured fallback; a zero rate is a valid fee-free calculation.

These helpers are not evidence that a marketplace sale fee is currently charged. `TransactionService.Create` records a seller-reported agreement without calculating a fee, and `TransactionRepo.CreateReportedAgreement` stores `broker_fee=0` and `seller_gets=0` while marking the report unverified.

## Utility-only example

For an amount of ETB 10,000 and a supplied 2% rate, the helper returns a calculated fee of ETB 200 and remainder of ETB 9,800. This is a calculation example only. The current reported-agreement workflow does not apply it, deduct funds, or create a seller payout.

Listing-fee calculations are a separate path. See [listing fees](../04_LISTING_FEES.md) and the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
