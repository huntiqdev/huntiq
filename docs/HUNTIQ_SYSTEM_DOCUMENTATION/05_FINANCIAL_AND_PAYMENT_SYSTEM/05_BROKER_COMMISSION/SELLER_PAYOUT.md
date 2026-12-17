# DOC-05-05-03 | Seller Payout
**Document ID:** DOC-05-05-03 | **Pillar:** 05 | **Status:** PARTIALLY_IMPLEMENTED | **Reviewed:** 2026-12-10

## Current State
Seller payout is calculated and stored in `transactions.seller_gets` but NOT automatically transferred.
HUNTIQ is a broker — goods payment happens directly between buyer and seller offline.

## Referral Payout (Implemented)
Referral commissions DO have an actual ETB payout mechanism:
1. Commission credited to `wallet_accounts.available_balance`
2. Seller requests: `POST /api/seller/referral/withdraw`
3. Admin approves: `PUT /api/admin/referral/withdrawals/:id/approve`
4. Funds disbursed via Telebirr to `payer_phone`
5. Min: 500 ETB, Max: 100,000 ETB per withdrawal

## Future Escrow (PROPOSED, P3)
Full escrow would require buyer to pay into HUNTIQ escrow, goods verified, then release to seller.
Significant architectural change — HUNTIQ is not currently an escrow provider.
