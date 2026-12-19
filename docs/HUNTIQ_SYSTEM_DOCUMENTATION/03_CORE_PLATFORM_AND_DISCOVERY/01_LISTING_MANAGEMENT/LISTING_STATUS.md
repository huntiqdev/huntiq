# Listing Status

**Document ID:** 03/01/LISTING_STATUS  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED; STATUS TRANSITIONS VARY BY PATH

## Status values used by the application

| Status | Observed meaning |
|---|---|
| `pending` | Seller-created listing awaiting review; seller edits also return to this status. |
| `approved` | Reviewed listing eligible for public discovery if it is available and unexpired. |
| `rejected` | Listing declined by review; seller may edit and resubmit. |
| `expired` | Approved listing whose non-null expiry date elapsed; set by the hourly expiry worker. |
| `sold` | Present in the product status vocabulary and admin list filter; a general seller transition to this value was not found in the inspected routes. |

`availability_status` is a separate field. For an approved listing, the seller endpoint accepts `available`, `temporarily_unavailable`, `withdrawn`, or `owner_confirmed_unavailable`. These values do not replace the moderation status.

## Verified transitions

- Listing creation writes `pending`.
- Admin review accepts pending or rejected listings and sets them to `approved` or `rejected`. Approval also initializes expiry from `listing_duration_days` when present.
- Seller edits are restricted to their own pending or rejected listings. The update query resets the status to `pending` and clears admin notes.
- The hourly worker changes approved listings to `expired` after a non-null `expires_at` passes.
- Seller availability updates apply only to approved listings.

Public listing queries require `approved`, `availability_status = 'available'`, an active seller, and a non-expired date; rental listings also respect `available_until` when set. The application does not use the draft/active/paused/suspended/deleted matrix described in the earlier version of this page. Product deletion uses a delete operation rather than a `deleted` status transition.

## Implementation references

- Creation and seller update: `backend/internal/repository/product_repo.go`
- Review: `backend/internal/repository/admin_repo.go`
- Availability: `backend/internal/service/product_service.go`
- Expiry: `backend/internal/worker/expiry_job.go`
- Public search conditions: `backend/internal/repository/product_repo.go`
