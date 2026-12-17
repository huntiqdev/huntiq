# Listing Creation

**Document ID:** 03/01/LISTING_CREATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Overview

Listing creation is the primary value-creation action on HUNTIQ. A seller submits a listing that describes their offering, and the platform validates, categorizes, and publishes it for discovery by buyers.

## Supported Listing Types

Listings are created under one of seven classification systems:
- **SYS_PROD** — Physical products (buy/sell)
- **SYS_SRV** — Services
- **SYS_EMP** — Job postings
- **SYS_GIG** — Freelance/gig work
- **SYS_MED** — Media/digital goods
- **SYS_OPP** — Opportunities and partnerships
- **SYS_PRM** — Promotional announcements

## Required Fields

All listings require:
- `title` — string, 5–255 characters
- `description` — string, 20–5,000 characters
- `category_id` — must be a valid leaf category from the 20,528-node taxonomy
- `location_id` — must be a valid node from the 417-location Ethiopia hierarchy
- `classification_system` — one of the 7 system codes
- `listing_type` — sell, rent, offer, announce, etc. (varies by system)

Conditional required fields:
- `price` — required for SYS_PROD and SYS_SRV; optional for SYS_EMP
- `attributes` — required fields vary by category (e.g., vehicle listings require make/model/year)

## Creation Endpoints

**Handler:** `backend/internal/handler/product_handler.go` (SYS_PROD)  
**Handler:** `backend/internal/handler/seller_handler.go` (general seller operations)  
**Auth required:** Yes (verified marketplace user)

The listing creation form is at `frontend/src/app/seller/product/new/page.tsx`.

## Quota Check

Before creating a listing, the backend checks:
1. Is the user's account in `ACTIVE` status?
2. Has the user verified their phone?
3. Is the user below their tier's active listing quota?

If quota is exceeded: `400 Bad Request` with `quota_exceeded` error. The user is directed to either deactivate existing listings or upgrade their membership.

## AI Classification Assistance

During creation, the platform invokes the AI classification engine (`backend/internal/handler/classification_engine_handler.go`) to suggest the most appropriate category based on the listing title and description.

The AI suggestion is non-binding — the seller can accept it or choose a different category from the taxonomy browser.

## Image Upload

Up to 10 images can be attached to a listing. Images are uploaded separately via `backend/internal/handler/upload_handler.go` and the resulting URLs are submitted with the listing creation payload.

## Draft vs. Direct Publish

A listing can be saved as a draft (not publicly visible) or submitted directly for publication. If the listing passes all validation and content checks, it is published immediately. If it triggers content policy flags, it enters the admin review queue.

## Post-Creation State

After successful creation, the listing enters one of:
- `ACTIVE` — immediately searchable
- `PENDING_REVIEW` — held for admin moderation due to content flag
- `DRAFT` — saved but not submitted
