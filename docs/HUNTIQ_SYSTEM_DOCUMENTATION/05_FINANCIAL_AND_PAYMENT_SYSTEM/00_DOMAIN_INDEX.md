# Pillar 05 — Financial and Payment System: Domain Index

**Document ID:** 05/00_DOMAIN_INDEX  
**Pillar:** 05 — Financial and Payment System  
**Status:** ACTIVE

## Purpose

This pillar documents HUNTIQ's financial infrastructure: payment processing, subscription billing, broker commission, transaction management, and refund handling.

## Documents in This Pillar

| File | Subject | Status |
|---|---|---|
| 01_FINANCIAL_ARCHITECTURE.md | Overview of financial system design | IMPLEMENTED |
| 02_PAYMENT_PROCESSING/ | Payment processing sub-documents | Mixed |
| 03_SUBSCRIPTION_AND_MEMBERSHIP_BILLING.md | Subscription billing flow | DEMO_MODE |
| 04_LISTING_FEES.md | Per-listing and featured placement fees | IMPLEMENTED |
| 05_BROKER_COMMISSION/ | Commission calculation and distribution | IMPLEMENTED |
| 06_TRANSACTION_MANAGEMENT/ | Transaction records and lifecycle | IMPLEMENTED |
| 07_REFUNDS_AND_DISPUTES/ | Refund policy and processing | IMPLEMENTED |
| 08_FINANCIAL_REPORTING.md | FP&A dashboards and financial reports | IMPLEMENTED |

## Payment Processing Sub-Documents

| File | Subject | Status |
|---|---|---|
| TELEBIRR_INTEGRATION.md | Telebirr mobile payment integration | DEMO_MODE |
| CBE_INTEGRATION_IF_IMPLEMENTED.md | CBE Birr integration gap | NOT_IMPLEMENTED |
| PAYMENT_LIFECYCLE.md | Payment state machine | IMPLEMENTED |
| PAYMENT_CALLBACKS.md | Callback handling and verification | IMPLEMENTED |
| PAYMENT_FAILURE_HANDLING.md | Failure recovery | IMPLEMENTED |
| PAYMENT_PROVIDER_INTEGRATIONS.md | Provider abstraction architecture | IMPLEMENTED |
| PAYMENT_VERIFICATION.md | Callback signature verification | IMPLEMENTED |

## Broker Commission Sub-Documents

| File | Subject | Status |
|---|---|---|
| COMMISSION_RULES.md | Commission rate rules | IMPLEMENTED |
| COMMISSION_CALCULATION.md | How commission is calculated | IMPLEMENTED |
| COMMISSION_RECONCILIATION.md | Reconciling commission records | IMPLEMENTED |
| SELLER_PAYOUT.md | How sellers receive payouts (future) | NOT_IMPLEMENTED |

## Transaction Management Sub-Documents

| File | Subject | Status |
|---|---|---|
| TRANSACTION_LIFECYCLE.md | Transaction state machine | IMPLEMENTED |
| TRANSACTION_STATUS.md | Status values and transitions | IMPLEMENTED |
| TRANSACTION_AUDIT.md | Audit trail for transactions | IMPLEMENTED |
| TRANSACTION_VALIDATION.md | Transaction data validation | IMPLEMENTED |
