# DOC-05-06-01 | Transaction Lifecycle
**Pillar:** 05 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Critical Distinction
A HUNTIQ transaction is a **seller-declared** completion — NOT a verified payment.
Financial settlements happen directly between parties outside HUNTIQ.
Only membership and listing fees go through Telebirr.

## Flow
OrderRequest(pending) → accepted → offline deal → seller declares → Transaction recorded → DB trigger creates pending commission → holding period → commission confirmed

## Fields
Amount, FeeAmount, BrokerFee, SellerGets, TransactionType(sale/rent/service/brokerage), TxScope(normal/reported_agreement), Status, PaymentMethod(cash/telebirr/bank_transfer/other), PaymentReference
