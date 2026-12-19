# Product Definition and Scope

**Document ID:** DOC-01-02  
**Pillar:** 01 — Business and Product Architecture  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Sources:** `backend/internal/models/product.go`, product/category services, frontend listing forms, and the implementation status register

## Current product surface

HUNTIQ provides classified listings and discovery for items offered for sale or rent and for announcements such as services, jobs, and other opportunities. These listing types share the product/listing data model and feed shared discovery and enquiry paths.

| Listing type | Current value | Scope |
|---|---|---|
| Sale | `sale` | Listing creation, moderation, discovery, and buyer enquiry. Goods checkout, delivery, and seller settlement are not provided. |
| Rent | `rent` | Listing fields and discovery for rental offers, with a shared enquiry path. Lease execution, rent collection, and tenant workflows are not established. |
| Announce | `announce` | Shared listing/discovery path for service, employment, gig, health, tender, and other classification systems. Category data does not provide hiring or service fulfillment by itself. |

Classification and listing attributes are data-driven and continue to evolve. See [category and taxonomy](../03_CORE_PLATFORM_AND_DISCOVERY/03_CATEGORY_AND_TAXONOMY/TAXONOMY_ARCHITECTURE.md) for the current systems and families.

## Listing state

Listings are created pending moderation and can be approved or rejected by authorized administrators. The schema contains additional states such as `expired` and `sold`, but the seller agreement-report path does not transition a listing to sold. The complete allowed state transitions depend on the operation; do not infer a full sale lifecycle from the stored vocabulary.

Sale conditions include values such as `new`, `like_new`, `good`, `fair`, and `poor`. Rental price, duration, unit, availability, and related fields are listing details, not a lease record.

## Implemented and partial capabilities

- Listing creation, editing, moderation, public discovery, search, location filters, and category classification are present, with rollout and end-to-end gaps recorded in the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
- Membership tiers affect selected seller limits and route eligibility. Paid activation depends on verified payment or a documented authorized decision; provider status is described in [payment integrations](../05_FINANCIAL_AND_PAYMENT_SYSTEM/02_PAYMENT_PROCESSING/PAYMENT_PROVIDER_INTEGRATIONS.md).
- English, Amharic, Oromo, and Tigrinya localization infrastructure exists; complete translated coverage is not guaranteed for every page or data record.
- Seller/renter interest is recorded through shared order-request paths. Specialized rental, hiring, and service workflows are not established.

## Not established as current product capabilities

- Buyer checkout or escrow for goods.
- Delivery coordination and verified fulfillment.
- Lease signing, deposit collection, recurring rent, or move-in management.
- Job applications, hiring decisions, gig contracts, milestones, or service fulfillment.
- Live Telebirr or CBE payment processing, production settlement, or seller payout.
- General realtime user messaging.
- A complete automated listing-quality or fraud-scoring system.

See the [central broker business model](03_CENTRAL_BROKER_BUSINESS_MODEL.md), [business rules](05_BUSINESS_RULES_AND_CONSTRAINTS.md), and [sell/rent workflows](../03_CORE_PLATFORM_AND_DISCOVERY/02_SELL_RENT_AND_ANNOUNCEMENTS/SELL_WORKFLOWS.md).
