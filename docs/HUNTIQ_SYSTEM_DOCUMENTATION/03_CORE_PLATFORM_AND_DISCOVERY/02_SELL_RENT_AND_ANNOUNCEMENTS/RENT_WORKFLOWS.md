# Rental Listing and Enquiry Workflow

**Document ID:** DOC-03-02-RENT  
**Pillar:** 03 — Core Platform and Discovery  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Listing support

Rental listings use the shared product model with `listing_type='rent'`. The seller UI uses the shared `ProductForm`; public rental discovery is available at `frontend/src/app/rent/page.tsx`.

The current product model includes `rental_price`, `rental_duration_value`, `rental_duration_unit`, `deposit_amount`, `available_from`, `available_until`, and rented-state fields. `ProductService` requires a positive rental price, positive duration, a supported duration unit (`hour`, `day`, `week`, `month`, or `year`), and `available_from` when creating a rental listing. See `backend/internal/models/product.go` and `backend/internal/service/product_service.go` for exact validation and update behavior.

## Enquiry path

Interested renters use the shared `POST /api/orders` endpoint. Sellers review and update requests through the shared seller order routes. The rental category does not establish a lease application, tenant screening, signed contract, deposit collection, recurring rent payment, move-in confirmation, or rental dispute workflow.

## Status and evidence boundary

Listing and enquiry support is partial. A completed order status or seller agreement report is not proof of a signed lease or rent payment. No rental commission trigger or automatic rented/paused transition is established by the current source. See [landlord-renter enquiries](../../04_CENTRAL_BROKER_AND_OPPORTUNITY_SYSTEM/03_LANDLORD_RENTER_CONNECTION.md) and the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
