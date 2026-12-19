# Transaction Status

**Document ID:** DOC-05-06-03  
**Pillar:** 05 — Financial and Payment System  
**Status:** IMPLEMENTED; TRANSACTION SCOPE MATTERS  
**Reviewed:** 2026-12-19

## Seller-reported agreement records

POST /api/transactions creates a seller-reported agreement for one of the seller's approved, non-expired listings. The record is stored with tx_scope = reported_agreement, status = pending, and agreement_verification_status = unverified. The code sets broker_fee and seller_gets to zero. It does not prove a sale, collect payment, change listing availability, or issue a payout.

The admin status endpoint can close or cancel a pending reported agreement. The status update does not verify that the parties completed a transaction.

## Platform payment transactions

Other transaction rows are scoped to platform operations such as payment, membership upgrade, or ledger activity. These records use their own status behavior and are excluded from the seller-reported agreement listing described above. Do not interpret every row in transactions as a completed marketplace purchase.

## Implementation references

- Seller report route: backend/internal/handler/transaction_handler.go
- Scope, unverified status, zero-fee insert and admin update: backend/internal/repository/transaction_repo.go
- Scope schema and legacy conversion: migrations 060_solid_polymorphic_schema_consolidation.sql and 065_broker_identity_availability_financial_integrity.sql
- Payment status flow: backend/internal/service/payment_service.go

Live database state and external transfer evidence were not inspected.
