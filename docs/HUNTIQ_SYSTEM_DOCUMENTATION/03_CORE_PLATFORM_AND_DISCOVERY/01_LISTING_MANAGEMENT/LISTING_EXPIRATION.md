# Listing Expiration

**Document ID:** 03/01/LISTING_EXPIRATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Purpose

Listing expiration keeps the marketplace fresh by removing stale listings that are no longer relevant. It also creates a natural renewal cycle that generates engagement touchpoints with sellers.

## Expiration Windows by Tier

| Membership Tier | Default Expiry Window |
|---|---|
| Normal | 30 days from publication |
| Gold | 60 days from publication |
| Premium | 90 days from publication |
| Ultra | 180 days from publication |

Exact values are configurable via admin settings and may vary by classification system (e.g., job listings might expire faster than product listings).

## Expiration Process

1. A background job runs daily to check listing expiry.
2. Listings where `expires_at < current_time` and `status == 'active'` are found.
3. Their status is changed to `expired`.
4. They are removed from search indexing (not deleted from the database).
5. The seller is notified via SMS X days before expiry (configurable, default: 5 days).
6. A second SMS is sent on the expiry day.

Background job: see `10_APPLICATION_AND_API_ARCHITECTURE/02_BACKEND_GO_FIBER/BACKGROUND_PROCESSES.md`

## Expiry vs. Renewal

After expiry, the seller can renew the listing. Renewal:
- Resets the `expires_at` to now + tier expiry window
- Reactivates the listing in search
- May require an admin review if the listing has been inactive for a long time (configurable)

**Endpoint:** `POST /api/listings/:listing_id/renew`  
**Auth required:** Yes (listing owner)

## Automatic Renewal

**Status:** NOT_IMPLEMENTED — Automatic renewal (renewing without seller action) is not currently implemented. This would be a useful feature for active sellers but requires a payment integration for paid renewals.

## Impact of Tier Change on Existing Listings

When a user upgrades their tier:
- Existing active listings are NOT retroactively extended to the new expiry window
- New listings created after the upgrade use the new tier's expiry window
- The extended window takes effect at the next renewal of each listing

When a user's subscription expires and they revert to normal tier:
- Active listings are allowed to run out their current expiry window (not shortened)
- On next renewal, the normal tier window applies

## Deletion vs. Expiration

Expired listings are **not deleted** — they remain in the database with `status = 'expired'`. The seller can renew them. They are excluded from public search results. After a configurable dormancy period (e.g., 180 days), expired listings may be archived or soft-deleted by a cleanup job.
