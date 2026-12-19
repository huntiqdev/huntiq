# Product Listing and Sell Enquiry Workflow

**Document ID:** DOC-03-02-SELL  
**Pillar:** 03 — Core Platform and Discovery  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Create a listing

The seller page at `frontend/src/app/seller/product/new/page.tsx` uses the shared `ProductForm`. It supports `sale`, `rent`, and `announce` listing types. The product service validates category and location inputs, listing type, image limits, seller entitlements, and rental-specific fields; it calculates and stores listing-fee values. A created product starts with `status='pending'` and may require moderation or other workflow before public availability.

The form can request classification through the classification API. Suggested classifications are a UI aid; users can select a category, and taxonomy validation remains server-side. See `frontend/src/components/seller/ProductForm.tsx` and `backend/internal/service/product_service.go`.

## Buyer enquiry

Interested users can submit `POST /api/orders`. The listing owner reviews requests through seller order routes. This records an enquiry and response status. A seller may separately submit an agreement report through `POST /api/transactions`; the report is stored as pending and unverified.

## Completion boundary

An order-request status of `completed` or a seller agreement report does not verify a sale, delivery, or payment. The report flow does not set the listing to sold, calculate broker fees or seller proceeds, or create a referral commission. HUNTIQ does not provide goods checkout, escrow, or a seller settlement flow.

See [buyer and seller workflows](BUYER_AND_SELLER.md), [broker business rules](../../04_CENTRAL_BROKER_AND_OPPORTUNITY_SYSTEM/13_BROKER_BUSINESS_RULES.md), and the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
