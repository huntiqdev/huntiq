# Business Rule Register
**Pillar:** 12 — Quality, Testing and Documentation Governance  

**Review date:** 2026-12-19  
**Authority:** [Business Rules and Constraints](../../01_BUSINESS_AND_PRODUCT_ARCHITECTURE/05_BUSINESS_RULES_AND_CONSTRAINTS.md). That document owns full rule definitions; this is a traceability index.

| Rule | Summary | Implementation anchor | Current status |
|---|---|---|---|
| BR-01 | Enquiry/order request is not a completed or paid transaction. | `order_requests`, buyer/seller handlers, migration 022 | `PARTIALLY_IMPLEMENTED` |
| BR-02 | Sell/Rent/Announce classify discovery content; they do not execute fulfillment. | Product/classification handlers | `PARTIALLY_IMPLEMENTED` |
| BR-03 | Listing ownership, validation, visibility, fee, and moderation gates control publication. | Product/admin handlers and listing migrations | `PARTIALLY_IMPLEMENTED` |
| BR-04 | Entitlement follows authoritative tier/eligibility and verified payment or authorized action. | Membership, payment, identity services | `PARTIALLY_IMPLEMENTED` |
| BR-05 | Listing fees and membership charges are separate from goods payment. | Payment service and payment orders | `PARTIALLY_IMPLEMENTED` |
| BR-06 | User-entered reference is a claim, not payment proof. | Payment verification workflow, migration 076 | `PARTIALLY_IMPLEMENTED` |
| BR-07 | Development simulator is isolated and test-only; no funds move. | Demo adapter, dev routes, migration 074 | `IMPLEMENTED` within test boundary |
| BR-08 | Contact access follows owner privacy choice and audited approval. | Contact privacy service, migration 067 | `PARTIALLY_IMPLEMENTED` |
| BR-09 | City-first assignment uses normalized geographic data; coordinates must not be fabricated. | Location service, migrations 020/069/070 | `PARTIALLY_IMPLEMENTED` |
| BR-10 | Taxonomy supports classification; it does not certify a listing. | Classification service, migrations 042–064 | `PARTIALLY_IMPLEMENTED` |
| BR-11 | Referral credit depends on server-side qualifying attribution. | Referral services and migration 028 | `PARTIALLY_IMPLEMENTED` |
| BR-12 | Portal, role, permission, scope, task, and approval are distinct. | Admin governance services, migrations 044/066–073 | `PARTIALLY_IMPLEMENTED` |
| BR-13 | City assignments are virtual scope; one Addis Ababa central office is an assumption. | Business decision and admin location assignment | `UNVERIFIED` as current operational policy |
| BR-14 | Privileged decisions are attributable; approval does not bypass permission/scope. | Admin/audit services and migration 073 | `PARTIALLY_IMPLEMENTED` |
| BR-15 | Expiry state and notification delivery are separate. | Worker, notification, SMS services | `PARTIALLY_IMPLEMENTED` |
| BR-16 | Finance records do not imply escrow, settlement, or payout. | Payment/FPA repositories; provider adapters | `IMPLEMENTED` as a documentation constraint; escrow not implemented |
