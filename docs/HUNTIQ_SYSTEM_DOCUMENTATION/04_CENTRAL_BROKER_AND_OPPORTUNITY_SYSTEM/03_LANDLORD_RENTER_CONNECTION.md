# Landlord-Renter Enquiries

**Document ID:** DOC-04-03  
**Pillar:** 04 — Central Broker and Opportunity System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

Rental opportunities use the shared product/listing and order-request paths. The public `POST /api/orders` endpoint can record a renter's interest; the listing owner reviews requests through the seller order routes. Current source does not establish a separate landlord screening, application, lease-signing, deposit, rent-collection, or move-in workflow.

The following older claims are not current implementation facts and have been removed: rental-specific commission timing, higher rental lead limits, automatic listing state changes after a lease, and specialized employment/reference screening fields. Rental listing data and enquiry handling do not prove lease execution or payment.

See [buyer-seller enquiry](02_BUYER_SELLER_CONNECTION.md), [business requirements](../01_BUSINESS_AND_PRODUCT_ARCHITECTURE/04_BUSINESS_REQUIREMENTS.md), and the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
