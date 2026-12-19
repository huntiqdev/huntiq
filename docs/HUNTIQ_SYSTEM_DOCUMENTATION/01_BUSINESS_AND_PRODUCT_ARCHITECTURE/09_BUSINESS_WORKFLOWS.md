# Current Business Workflows

**Document ID:** DOC-01-09  
**Pillar:** 01 — Business and Product Architecture  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Sources:** `backend/internal/service/`, `backend/internal/handler/`, `backend/cmd/api/routes.go`; workflow details are linked below.

The following are current application workflows. A recorded status or administrator decision describes internal state; it does not prove that an external payment or an off-platform sale occurred.

## 1. Seller creates and submits a listing

1. The seller submits a sale, rent, or announcement listing through the listing flow.
2. The service validates required fields, category/classification, location, tier entitlements, and applicable listing limits. New listings start `pending`.
3. The service calculates listing-fee values. A seller can submit fee-reference information for review; that reference alone is not provider evidence.
4. An authorized administrator approves or rejects the listing. Approval changes it to `approved`, starts its listing period, and sets the internal `fee_paid` state. This transition does not prove an external fee was received; approval can also serve as an internal authorization/waiver.

See [listing workflows](../03_CORE_PLATFORM_AND_DISCOVERY/02_SELL_RENT_AND_ANNOUNCEMENTS/SELL_WORKFLOWS.md) and [payment verification](../05_FINANCIAL_AND_PAYMENT_SYSTEM/02_PAYMENT_PROCESSING/PAYMENT_VERIFICATION.md).

## 2. Buyer or renter expresses interest

1. The user discovers an approved listing through search or category/location browse.
2. `POST /api/orders` records an `order_requests` entry. Authenticated contact details are taken from the account; self-ordering and buyer-tier eligibility are checked.
3. The listing owner reviews the request and may update its workflow status through seller order routes.
4. A `completed` status is a party declaration. It does not mark a sale paid, sign a lease, confirm service delivery, or create seller proceeds.

If a seller submits an agreement report separately, `POST /api/transactions` creates a pending, unverified `reported_agreement` record. It does not update the listing to sold.

## 3. Membership upgrade

1. The user requests the next progressive tier; eligibility, authoritative plan price, identity requirements, and duration are checked.
2. The application creates membership-upgrade and payment-order records.
3. Eligible development test accounts can use the restricted simulator in an isolated development database. The simulator moves no money.
4. Telebirr and CBE production adapters currently fail closed pending official provider integration and verification. Manual payment-reference review is a separate evidence workflow; a user-entered number alone is not proof.
5. Entitlements are updated only through the relevant verified-payment/authorized fulfillment path. Legacy seller/buyer upgrade requests also allow admin decisions; document them separately from live provider payment.

See [membership and billing](../05_FINANCIAL_AND_PAYMENT_SYSTEM/03_SUBSCRIPTION_AND_MEMBERSHIP_BILLING.md) and the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).

## 4. Referral reward and withdrawal records

An eligible membership-upgrade approval may create a pending referral event for an eligible inviter. A background worker confirms pending events after their holding period. A user may request withdrawal; an administrator can approve/reject the request and record a paid status/reference. HUNTIQ does not execute or independently verify an external transfer through this workflow.

## 5. AI-assisted discovery

The frontend sends an AI request to the Go API, which passes it to the local Python service. The service applies local classification and listing-search rules and may call Gemini when configured. Provider availability and answer quality are not guaranteed; see the [AI status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md) and Pillar 07.

## 6. Administrator moderation and approvals

Administrators review listings and supported user/payment cases through permission-gated routes. The central high-risk approval service records requests and decisions; it executes only actions whose domain handlers explicitly consume the approval. A general task assignment, SLA, or automation engine is not implemented.
