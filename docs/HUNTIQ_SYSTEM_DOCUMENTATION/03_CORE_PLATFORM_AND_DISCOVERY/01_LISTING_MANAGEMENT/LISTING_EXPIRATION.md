# Listing Expiration

**Document ID:** 03/01/LISTING_EXPIRATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED

## Current behavior

On admin approval, the repository sets `products.expires_at` to the current time plus `listing_duration_days` when that duration is present. Product creation accepts a duration from `2, 7, 30, 180, 365` days; an invalid value is snapped to the nearest option, and a missing or non-positive value defaults to 30 days. These durations are not tier-based defaults.

The in-process expiry job runs immediately at startup and hourly. It changes approved listings with a non-null, elapsed `expires_at` to `expired` and creates an in-app notification for the seller. Public product queries also exclude listings whose `expires_at` has passed, even before the next job tick.

## Limits

- Records with `expires_at IS NULL` are not expired by the job and remain eligible under the expiry filter.
- No seller listing-renewal endpoint was found. The product create and seller update paths do not assign a new expiry date; admin approval is the observed path that sets it.
- No pre-expiry SMS or automatic renewal flow was found.
- The listing duration is independent of membership tier in the inspected creation code.

## Implementation references

- Expiry worker startup: `backend/cmd/api/main.go`
- Hourly status update and seller notification: `backend/internal/worker/expiry_job.go`
- Expiry assignment at approval: `backend/internal/repository/admin_repo.go`
- Search visibility predicate: `backend/internal/repository/product_repo.go`
- Allowed durations: `backend/pkg/constants/fees.go`
