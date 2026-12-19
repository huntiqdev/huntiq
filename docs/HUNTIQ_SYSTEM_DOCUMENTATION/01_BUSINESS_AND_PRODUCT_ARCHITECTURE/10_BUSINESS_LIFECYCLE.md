# Business Lifecycle

**Pillar:** 01 — Business and Product Architecture  
**Status:** PARTIALLY_IMPLEMENTED — the platform has listing, enquiry, membership, and moderation workflows; they do not form an end-to-end checkout marketplace.  
**Sources:** Pillar 02 identity and membership docs; Pillar 03 listing lifecycle; Pillars 04–05 enquiry and payment docs; `backend/internal/worker/`

## Account and membership

Normal account registration and OTP verification use the authentication service. Admin accounts have separate passkey/session requirements. Membership entitlements and tier expiry are documented in the membership domain pages; membership tier changes should not be interpreted as a verified payment unless a payment workflow confirms it.

No complete self-service account-erasure workflow was found in the reviewed routes/services. See the retention and deletion document for data-specific cleanup behavior.

## Listing lifecycle

A seller submission begins `pending`; authorized review moves it to `approved` or `rejected`. Seller edits of eligible pending/rejected listings return them to review. Availability is separate from listing status. Approved listings can transition to `expired` through the hourly expiry job or be marked `sold` through seller workflow. The public query also applies availability, seller-active, and expiry conditions.

A fee reference submitted by a seller is a claim for admin review, not proof of provider payment. No `fee_paid` listing status or general re-upload fee workflow was verified.

## Enquiry, transaction, and payment

Buyer order requests are enquiries stored separately from `transactions` and platform payment records. A seller-reported transaction is pending reported agreement; it is not a verified sale, checkout, escrow, settlement, or payout. See Pillars 04 and 05 for the current state boundaries.

## Scheduled work

The worker package starts listing/tier expiry and referral commission confirmation immediately and hourly; unverified-user cleanup starts after 5 minutes and repeats every 6 hours; OTP/audit cleanup starts after 10 minutes and repeats every 24 hours. Job definitions and data retention effects are described in Pillar 10 backend and Pillar 09 data lifecycle pages. Production execution is unverified.
