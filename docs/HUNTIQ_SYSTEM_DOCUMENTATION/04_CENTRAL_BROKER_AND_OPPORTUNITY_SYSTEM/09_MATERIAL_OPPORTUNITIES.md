# Product and Rental Opportunities

**Document ID:** DOC-04-09  
**Pillar:** 04 — Central Broker and Opportunity System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

Product and rental opportunities use the shared listing and classification system. The frontend has product and rental discovery routes, and interested users can submit an order request through the shared `/api/orders` route.

The shared listing/enquiry implementation does not establish goods checkout, delivery, lease signing, rent collection, escrow, completed-sale verification, or a commission charged on a completed sale. Product attributes, rental filters, and category coverage should be described from the current frontend and taxonomy data rather than inferred from an opportunity label.

Seller-reported agreement records remain pending and unverified and store zero broker fee and seller proceeds. See [sell and rent workflows](../03_CORE_PLATFORM_AND_DISCOVERY/02_SELL_RENT_AND_ANNOUNCEMENTS/SELL_WORKFLOWS.md), [rental enquiry boundaries](../03_CORE_PLATFORM_AND_DISCOVERY/02_SELL_RENT_AND_ANNOUNCEMENTS/RENT_WORKFLOWS.md), and the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
