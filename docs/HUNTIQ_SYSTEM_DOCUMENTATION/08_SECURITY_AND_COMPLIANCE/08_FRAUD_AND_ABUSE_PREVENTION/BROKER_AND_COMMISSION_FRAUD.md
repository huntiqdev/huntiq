# Broker and Commission Fraud

**Source:** `backend/cmd/api/routes.go`, `backend/internal/database/migrations/065_broker_identity_availability_financial_integrity.sql`

## Broker Model Overview

HUNTIQ operates as a central broker marketplace. Sellers and buyers transact through HUNTIQ's broker system, with HUNTIQ earning a commission on completed transactions. This creates financial incentives for commission evasion.

## Commission Evasion Risk

The primary fraud risk in HUNTIQ's broker model is off-platform transaction completion:
- Seller and buyer connect through HUNTIQ
- They complete the transaction directly (cash, bank transfer) to avoid HUNTIQ's commission
- HUNTIQ earns zero revenue despite facilitating the connection

**Current mitigation:** This is primarily mitigated by the platform's value proposition and trust infrastructure. There are no technical controls that can prevent entirely off-platform transactions. The referral system and listing fee structure create partial deterrents.

## Referral Commission Fraud

The referral system (`/api/seller/referral`, `/api/buyer/referral`) is protected by:
- Rate limiting: 3 acceptance attempts/min/user
- Server-side validation of referral codes
- Commission balances tracked in the wallet ledger

The `referral_tables` migration tracks:
- Referral code ownership
- Click tracking (IP-based)
- Commission calculations
- Withdrawal requests

## Migration 065: Financial Integrity

`065_broker_identity_availability_financial_integrity.sql` adds constraints to:
- Ensure broker commission records have valid references
- Prevent double-counting of broker fees
- Enforce financial integrity constraints on the broker accounting tables

## Fake Opportunity Fraud

Business opportunity listings (tenders, partnerships) in the broker system require:
- Seller verification documents
- Listing fee payment
- Admin moderation

This creates multiple barriers against fake opportunity postings that collect contact information or upfront fees from interested parties.

## Transaction Dispute Resolution

Sellers can create refund requests (`POST /api/seller/refunds`) and buyers can create refund requests (`POST /api/buyer/refunds`). These create a formal dispute trail managed by admin staff. There is no automated dispute resolution engine.
