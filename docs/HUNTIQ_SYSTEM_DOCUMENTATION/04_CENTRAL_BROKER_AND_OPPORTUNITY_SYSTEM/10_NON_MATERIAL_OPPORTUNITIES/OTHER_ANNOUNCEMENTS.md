# Announcements

**Document ID:** 04/10/OTHER_ANNOUNCEMENTS  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** PARTIALLY_IMPLEMENTED

## Current state

Announcements use the shared product model with listing_type = announce and the configured classification/category data. They use common listing creation, review, search, media, and seller-management paths, with announcement-specific validation such as different image requirements and external-link behavior.

Where a listing is eligible, users can submit an enquiry through the standard /api/orders route. Contact visibility is controlled by the current contact-privacy behavior; an announcement does not automatically expose a poster's phone number publicly.

## Limits

The older SYS_PRM specification is not the source of the current listing type. The inspected code does not establish a dedicated lost-and-found, community-event, memorial, or safety-alert product workflow, a guaranteed public-contact mode, or a universal zero-commission rule. Classification labels and examples should not be treated as separately implemented workflows.

Announcements are subject to the shared review and deterministic prohibited-content checks described in the core listing documentation. No AI auto-moderation or category-specific public misinformation verification was found.

## Implementation references

- Announcement listing type and shared product flow: backend/internal/service/product_service.go
- Seller form and announcement-specific inputs: frontend/src/components/seller/ProductForm.tsx
- Search eligibility and contact privacy: backend/internal/repository/product_repo.go, Pillar 02 contact-privacy documentation
