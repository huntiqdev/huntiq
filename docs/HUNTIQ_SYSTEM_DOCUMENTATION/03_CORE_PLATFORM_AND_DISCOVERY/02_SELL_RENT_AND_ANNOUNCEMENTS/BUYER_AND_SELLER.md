# Buyer and Seller Workflows

**Document ID:** DOC-03-02-BUYER-SELLER  
**Pillar:** 03 — Core Platform and Discovery  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Current user paths

- Buyers can browse product listings and submit an order request through `POST /api/orders`. The route supports optional authentication; authenticated buyer identity is read from the account profile.
- Sellers manage listings through the seller product routes and `frontend/src/app/seller/products/`. A new listing is entered through `frontend/src/app/seller/product/new/` and the shared `ProductForm`.
- Sellers with the route's required tier can review/update incoming requests through `/api/seller/orders`.
- Owner-controlled phone visibility and contact-access requests are separate from order requests. See [contact and connection rules](../../04_CENTRAL_BROKER_AND_OPPORTUNITY_SYSTEM/07_CONTACT_AND_CONNECTION_RULES.md).

The implementation is partial across listing, enquiry, moderation, payment, and privacy behavior. See the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md) for evidence and limits.

## Business expectations

Accurate listing details, respectful enquiries, and policy compliance are business expectations. They should not be confused with an automated quality score or a fully implemented anti-abuse system. A seller's `completed` order status or agreement report does not verify that a sale, delivery, lease, or payment occurred.

## Source anchors

- `frontend/src/app/products/`
- `frontend/src/app/seller/products/`
- `frontend/src/components/seller/ProductForm.tsx`
- `backend/cmd/api/routes.go`
- `backend/internal/service/seller_service.go`
- `backend/internal/service/transaction_service.go`
