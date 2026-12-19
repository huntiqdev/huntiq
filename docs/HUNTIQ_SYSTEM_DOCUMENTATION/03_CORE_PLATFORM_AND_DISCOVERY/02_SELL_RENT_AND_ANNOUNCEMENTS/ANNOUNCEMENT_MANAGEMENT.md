# Announcement Listings

**Document ID:** 03/02/ANNOUNCEMENT_MANAGEMENT  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED; `announce` is a supported listing type with seller creation, classification fields, review, and discovery filters.

## Current Behavior

Announcements use the shared `products` table with `listing_type = 'announce'`. The seller form supports an announcement subtype and can use the classification endpoint to suggest a subtype. The backend stores announcement classification data with the listing; it does not establish a separate announcement publication service.

Announcement creation validates the shared listing fields, applies the deterministic prohibited-content check, and stores the product in `pending` status for administrator review. Migration 077 allows an announcement to have no positive price; a supplied price cannot be negative. The product listing API accepts `listing_type=announce` as a filter.

## Limits of the Contract

The source does not establish announcement-specific tier expiry windows, commission rates, automatic approval, AI content moderation, a public-contact bypass flag, or a distinct tender/government publication flow. Phone disclosure is governed by current contact/privacy behavior; do not infer public disclosure from announcement type.

## Source Anchors

- Seller form: `frontend/src/components/seller/ProductForm.tsx`
- Classification response: `backend/internal/models/classification.go`, announcement classifier service
- Create and prohibited-content validation: `backend/internal/service/product_service.go`
- Product storage and listing filter: `backend/internal/repository/product_repo.go`, `backend/internal/handler/product_handler.go`
- Price constraint migration: `backend/internal/database/migrations/077_three_pillars_enum_usage.sql`
