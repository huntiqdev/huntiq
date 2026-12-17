# DOC-01-08 | Membership and Subscription Policies

**Document ID:** DOC-01-08 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/models/membership.go`, `backend/internal/service/entitlement_service.go`

## Seller Tiers

| Tier | Price (ETB) | Startup Fee | Weekly Fee | Max Images | Max Locations |
|------|------------|------------|-----------|-----------|--------------|
| Normal | Free | 2.0% | 0.25% | 2 | 1 |
| Gold | 500 | 1.5% | 0.15% | 7 | 3 |
| Premium | 2,000 | 1.2% | 0.10% | 20 | 10 |
| Ultra | 7,500 | 0.75% | 0.05% | 35 | unlimited |

## Buyer Tiers

| Tier | Price (ETB) | Access |
|------|-----------|--------|
| Normal | Free | Public listings only |
| Gold | 200 | Gold seller listings |
| Premium | 500 | All listings + specifications |
| Ultra | 7,500 | Full access + Ultra enterprise |

## Upgrade Requirements
- **Normal → Gold:** Payment + National ID OTP verification (`fida_otp_required_for_upgrade = true`)
- **Gold → Premium:** Payment + full KYC (identity_verified)
- **Any → Ultra:** Payment + full KYC

## Entitlement System
Feature limits and rates stored in `membership_entitlements` table:
- `bool_value` → feature flags (e.g. `gallery_full_view`)
- `int_value` → limits (e.g. `max_images = 7`)
- `numeric_value` → rate values (e.g. `startup_fee = 1.5`)

Admin can modify entitlements without code deployment via `/admin/membership/plans`.

## Tier Expiry
Both `tier_expires_at` and `buyer_tier_expires_at` fields exist. After expiry, user reverts to normal tier.

## Runtime Configurability
All pricing and fee rates configurable via `platform_settings` without deployment:
`seller_gold_price_etb`, `seller_premium_price_etb`, `buyer_gold_price_etb`, `buyer_premium_price_etb`, etc.
