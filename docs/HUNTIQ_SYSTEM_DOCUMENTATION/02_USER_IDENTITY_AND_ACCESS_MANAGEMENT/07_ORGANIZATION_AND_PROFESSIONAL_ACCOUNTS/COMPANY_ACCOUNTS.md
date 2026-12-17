# Company Accounts

**Document ID:** 02/07/COMPANY_ACCOUNTS  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Overview

HUNTIQ supports business entity profiles that allow users to operate as a company rather than an individual. Listings and leads can be associated with an entity, giving the platform a business-to-consumer (B2C) dimension alongside its consumer-to-consumer (C2C) layer.

## Entity Model

A business entity is a separate record from the user account. One user can create and own multiple entities. The entity has its own public profile.

**Fields:**
- `entity_id` (UUID)
- `owner_user_id` — the user who created and controls the entity
- `entity_name` — business name
- `entity_type` — sole trader, PLC, NGO, cooperative, etc.
- `tin_number` — Tax Identification Number (optional; entered if the business is formally registered)
- `registration_number` — business registration number (optional)
- `description` — business description
- `logo` — uploaded image URL
- `address` — physical address (tied to location hierarchy)
- `phone` — business contact phone (may differ from owner's personal phone)
- `email` — business email (optional)
- `website` — business website URL (optional)
- `is_verified` — whether the entity has passed business verification (future Fayda/document check)
- `status` — active/suspended/deleted
- `created_at`

## Entity Creation

**Endpoint:** `POST /api/entities`  
**Auth required:** Yes (verified marketplace user)  
**Handler:** `backend/internal/handler/entity_handler.go`

A user can create multiple entities. There is no hard cap in Phase 1, but admin monitoring can flag unusually high entity counts per user.

## Listings Under an Entity

When creating a listing, the seller can choose to associate it with one of their entities instead of their personal profile. The listing then shows the entity name and logo rather than the individual's name.

This is important for:
- Professional credibility (businesses look more trustworthy than unnamed individuals)
- Brand building
- Future multi-user entity management (employees posting under a business account)

## Entity Verification

**Status:** PARTIAL — Entity TIN and registration numbers can be entered but are not currently verified against any Ethiopian business registry. The `is_verified` flag is set manually by an admin with the hierarchy sub-role after reviewing submitted documentation.

Future: integrate with Ethiopian business registration databases for automated entity verification.

## Entity Suspension

An admin can suspend an entity independently of the owner's personal account. When an entity is suspended:
- All entity-associated listings are paused
- The entity profile is hidden from public view
- The owner's personal account remains active unless separately suspended

## Multi-User Entity Management

**Status:** NOT_IMPLEMENTED — Currently, only the entity owner can manage the entity and its listings. Future feature: allow the owner to invite other HUNTIQ users as managers or staff with limited permissions within the entity.
