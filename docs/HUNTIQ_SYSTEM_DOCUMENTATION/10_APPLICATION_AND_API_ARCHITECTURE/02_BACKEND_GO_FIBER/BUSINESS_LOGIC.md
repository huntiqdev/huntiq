# Business Logic Boundaries in the Backend

**Pillar:** 10 — Application and API Architecture  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Sources:** `backend/internal/service/`, `backend/internal/repository/`, `backend/cmd/api/routes.go`, migrations 022, 037, 060, and 073–077

This page summarizes current backend behavior. It does not replace the business rules and implementation status registers. A route, database record, status value, or provider adapter is not by itself evidence that an end-to-end business capability is complete.

## Listings and listing fees

- Seller-created listings start in `pending` and require an administrator review before becoming public.
- The service calculates listing-fee values from tier and platform settings. Sellers can submit payment-reference details for review; the stored reference is a claim, not provider evidence.
- Product approval currently sets `fee_paid=true`, clears the pending-fee flag, and starts the listing clock. That database transition is not proof that money was received or reconciled. A separate fee-reference review path also exists.
- Admin review can approve or reject pending/rejected listings. Rejection leaves the seller able to correct and resubmit.

See [listing workflows](../../03_CORE_PLATFORM_AND_DISCOVERY/02_SELL_RENT_AND_ANNOUNCEMENTS/SELL_WORKFLOWS.md) and [payment verification](../../05_FINANCIAL_AND_PAYMENT_SYSTEM/02_PAYMENT_PROCESSING/PAYMENT_VERIFICATION.md).

## Buyer and seller enquiries

- Buyer interest is stored as an `order_requests` record. Authenticated buyer contact data is taken from the account; self-ordering and listing tier requirements are checked.
- Sellers can update an enquiry through statuses such as `contacted`, `accepted`, `declined`, `completed`, `closed`, and `cancelled`.
- `completed` is a seller declaration. It does not prove a completed sale, rent, service delivery, payment, or broker fee. No 48-hour lead expiry is established by this flow.

## Agreement reports and transactions

`POST /api/transactions` creates a seller-submitted record in `transactions` with `tx_scope='reported_agreement'`, pending status, unverified agreement status, and zero broker fee and seller proceeds. An administrator can close or cancel it. The legacy admin input `completed` maps to `closed`; it does not mark a sale complete.

Migrations 037 and 060 retain a trigger that can create an internal `referral_events` record for completed `platform`-scope transactions. This migration-defined behavior is distinct from the reported-agreement path and from a fee charged by HUNTIQ on a marketplace sale. Deployment state is unverified.

## Membership and entitlements

- The progressive tier order is `normal → gold → premium → ultra`; skip transitions are rejected in the membership service.
- The current upgrade workflow creates an upgrade record and payment order using plan prices from the database. Entitlement activation depends on an authoritative verified-payment/fulfillment path.
- The development payment simulator is available only under explicit development flags, an allowlisted test account, and an isolated development database. It moves no money.
- Telebirr and CBE production adapters fail closed pending official provider integration and end-to-end verification. Payment references entered by users are claims; the investigation flow requires separate evidence and review.
- Legacy seller and buyer upgrade-request workflows also permit administrative decisions. Approval may update membership state and can create a pending internal referral reward; the reward is not a marketplace broker fee or evidence of an external payout.

See [membership and billing](../../05_FINANCIAL_AND_PAYMENT_SYSTEM/03_SUBSCRIPTION_AND_MEMBERSHIP_BILLING.md) and the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).

## Referral and withdrawal records

Eligible membership-upgrade approvals can create pending referral commission events. Referral eligibility checks include inviter state and buyer tier. A worker confirms eligible events after the holding period. Users can request withdrawal and administrators can review the request and record a paid status/reference. The paid marker is an internal record; this flow does not call or verify an external bank transfer.

## Ultra workspaces

`UltraService` contains workspace, domain, staff, API-key, webhook, CRM, payment-request, delivery-integration, and automation-rule record operations. These endpoints and records do not establish that custom domains are served, webhooks are delivered, payments are processed, deliveries are fulfilled, or automation rules are executed end to end. See the [Ultra status](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).

## Administration and approvals

The approval service stores high-risk approval requests and decisions with separation-of-duties checks. It does not automatically execute the requested domain action. Current domain handlers must separately consume an approval where that integration has been implemented; refund processing is one such path. A central task assignment, SLA, or notification engine is not implemented.

## Authoritative references

- [Business rules and constraints](../../01_BUSINESS_AND_PRODUCT_ARCHITECTURE/05_BUSINESS_RULES_AND_CONSTRAINTS.md)
- [Implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md)
- [Transaction lifecycle](../../05_FINANCIAL_AND_PAYMENT_SYSTEM/06_TRANSACTION_MANAGEMENT/TRANSACTION_LIFECYCLE.md)
- [Referral and commission rules](../../05_FINANCIAL_AND_PAYMENT_SYSTEM/05_BROKER_COMMISSION/COMMISSION_RULES.md)
