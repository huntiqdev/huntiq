# Membership and Subscription Policies

**Document ID:** DOC-01-08  
**Pillar:** 01 — Business and Product Architecture  
**Status:** PARTIALLY_IMPLEMENTED; plans and entitlement records are configurable. Current database values and payment fulfillment are not verified in production.

## Plans and Default Values

The checked-in migrations seed monthly plan-price defaults and tier entitlement defaults. The values below are source defaults, not a claim about live configuration.

| Tier | Seller price default (ETB/month) | Buyer price default (ETB/month) | Listing image limit default | Seller listing-fee defaults |
|---|---:|---:|---:|---|
| Normal | 0 | 0 | 2 | 2.00% startup, 0.25% weekly |
| Gold | 500 | 200 | 7 | 1.50% startup, 0.15% weekly |
| Premium | 2,000 | 500 | 20 | 1.20% startup, 0.10% weekly |
| Ultra | 7,500 | 7,500 | 35 | 0.75% startup, 0.05% weekly |

Other limits and features, including active listings, additional phones, listing access, and workspace access, are stored as entitlements and may change independently from these defaults.

## Configuration and Authority

Membership plans are stored in membership_plans and feature limits/rates in membership_entitlements. Authorized admin routes can update plan and entitlement data. The entitlement service caches plan data briefly in process memory; an update need not be reflected in every process immediately.

## Upgrade and Fulfillment Boundary

The service calculates upgrade prices from database plan data and creates workflow/payment records. National-ID/OTP requirements are returned through upgrade-requirement logic and can depend on account state and target tier; this page does not assert one permanent rule for each tier transition.

Tier activation is a business-state change. A payment order, user-entered reference, adapter, or simulator record is not proof of money received. The development simulator is isolated and moves no money. Telebirr/CBE production settlement is not verified; legacy administrative upgrade approval paths also exist.

## Source Anchors

- Price defaults: migrations 046, 053, and 058
- Entitlement defaults: migration 053
- Plans and upgrade requirements: backend/internal/service/membership_service.go
- Entitlement storage/cache: backend/internal/service/entitlement_service.go and backend/internal/repository/entitlement_repo.go
- Admin plan routes: backend/cmd/api/routes.go
- Payment status: Pillar 05 payment lifecycle and implementation status register
