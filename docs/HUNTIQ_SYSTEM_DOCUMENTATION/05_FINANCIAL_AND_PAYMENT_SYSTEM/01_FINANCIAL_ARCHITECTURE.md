# Financial Architecture

**Document ID:** 05/01_FINANCIAL_ARCHITECTURE  
**Pillar:** 05 — Financial and Payment System  
**Status:** IMPLEMENTED

## Overview

HUNTIQ's financial system manages three money flows:
1. **Inward:** Users paying HUNTIQ (subscriptions, listing fees)
2. **Internal:** Commission accounting (what HUNTIQ earns from leads)
3. **Outward:** Payouts to sellers (future feature; not currently implemented)

Currently, all inward payments go through Telebirr in demo mode. Real money movement is not active in the current deployment.

## Financial Components

### Payment Handler
`backend/internal/handler/payment_handler.go` — coordinates payment initiation requests.

### Telebirr Handler
`backend/internal/handler/telebirr_handler.go` — specific Telebirr integration: initiates payments and processes callbacks.

### Transaction Handler
`backend/internal/handler/transaction_handler.go` — creates and manages transaction records.

### Wallet Handler
`backend/internal/handler/wallet_handler.go` — manages internal user wallet balances.

### FP&A Engine
`backend/internal/fpa/` — financial planning and analysis. Not a payment processor; a reporting and forecasting layer.

### Admin Financial Handler
`backend/internal/handler/admin_financial_handler.go` — financial management actions available to admin users.

### Admin Finance Handler
`backend/internal/handler/admin_finance_handler.go` — finance portal operations (transaction queries, refund management).

## Currency

All transactions are in **Ethiopian Birr (ETB)**. No multi-currency support. This simplifies payment processing and aligns with the Ethiopian market focus.

## Financial Data Storage

Key financial tables:
- `transactions` — all payment events
- `commissions` or commission columns on lead records — commission attribution
- `memberships` or `subscriptions` — subscription records
- `wallets` or `wallet_balances` — internal credit accounts
- `refunds` — refund records

## Separation of Financial Concerns

The financial system is intentionally separated from the marketplace (listing/lead) system:
- A transaction record is created when payment is initiated
- The transaction is confirmed when the payment provider callback arrives
- The business action (membership upgrade, listing publication) is triggered only after confirmed payment
- This prevents features from being activated without payment

## Audit Trail

All financial events (payment initiated, confirmed, failed, refunded, commission applied) are logged with:
- Timestamps
- Actor identity (user, admin, or system)
- Amount and currency
- Transaction reference IDs
- Payment provider reference

This audit trail is immutable and queryable by admin finance and governance sub-roles.
