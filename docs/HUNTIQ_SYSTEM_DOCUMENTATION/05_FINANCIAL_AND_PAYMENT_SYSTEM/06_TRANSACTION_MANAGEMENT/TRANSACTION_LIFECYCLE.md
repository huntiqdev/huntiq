# Transaction and Agreement Report Lifecycle

**Pillar:** 05 — Financial and Payment System  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Sources:** `backend/internal/service/transaction_service.go`, `backend/internal/repository/transaction_repo.go`, `backend/internal/service/payment_service.go`, migrations 037 and 060

## Current seller report flow

The current `POST /api/transactions` route lets an authenticated seller submit an agreement report for an active listing they own. The service validates buyer details, phone, amount, and self-contact. The repository stores `tx_scope='reported_agreement'`, `status='pending'`, `agreement_verification_status='unverified'`, `broker_fee=0`, and `seller_gets=0`.

An administrator may close or cancel a pending report through `PUT /api/admin/transactions/:id/status`. The legacy request value `completed` is mapped to `closed`; it does not complete or verify a sale. Neither seller submission nor admin status change marks the listing sold, settles payment, updates tier progress, calculates a marketplace broker fee, or pays the seller.

## Separate order-request flow

Buyer interest is stored in `order_requests`. Seller statuses such as `contacted`, `accepted`, and `completed` are workflow declarations. They do not establish a completed purchase, lease, service delivery, or payment. See [broker and opportunity lifecycle](../../04_CENTRAL_BROKER_AND_OPPORTUNITY_SYSTEM/08_OPPORTUNITY_LIFECYCLE.md).

## Migration-defined referral event behavior

Migrations 037 and 060 define a `transactions` trigger that can insert a `referral_events` commission event for a record with `status='completed'` and `tx_scope='platform'`. The later function writes an internal referral event; it does not charge a buyer, calculate seller proceeds, or move funds. The current seller report path uses `reported_agreement` and `pending`, so it does not meet that trigger condition. Whether the migration-defined trigger is present in a deployed database was not checked.

This compatibility behavior is separate from referral rewards recorded after eligible membership-upgrade approval. Neither path proves a broker fee collected on a marketplace sale or an external referral payout.

## Payment boundary

Membership/listing fee orders, payment-reference investigations, wallet/referral records, and agreement reports are separate data paths. Telebirr and CBE production adapters fail closed pending official integration and end-to-end verification. The development simulator is test-only. A payment order, user-entered reference, or internal transaction row is not payment proof by itself.

See the [transaction validation](TRANSACTION_VALIDATION.md), [payment verification](../02_PAYMENT_PROCESSING/PAYMENT_VERIFICATION.md), and [commission rules](../05_BROKER_COMMISSION/COMMISSION_RULES.md) documents.
