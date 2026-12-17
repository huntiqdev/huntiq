# Listing Status

**Document ID:** 03/01/LISTING_STATUS  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Status Values

| Status | Description | Visible in Search |
|---|---|---|
| `draft` | Saved but not submitted | No |
| `pending_review` | Submitted; held for admin moderation | No |
| `active` | Published and live | Yes |
| `paused` | Temporarily hidden by seller | No |
| `expired` | Past expiry window | No |
| `suspended` | Taken down by admin | No |
| `rejected` | Rejected by admin moderation | No |
| `sold` | Marked as sold by seller | No (or archived view) |
| `deleted` | Soft-deleted | No |

## Status Transition Matrix

| From | To | Trigger |
|---|---|---|
| draft | pending_review | Seller submits for publication |
| draft | active | Seller submits; passes AI check automatically |
| pending_review | active | Admin approves |
| pending_review | rejected | Admin rejects |
| active | paused | Seller action |
| active | expired | Expiry background job |
| active | suspended | Admin action |
| active | sold | Seller marks as sold |
| paused | active | Seller reactivates |
| paused | deleted | Seller deletes |
| expired | active | Seller renews |
| expired | deleted | Seller deletes or cleanup job |
| suspended | active | Admin lifts suspension after appeal |
| rejected | draft | Seller edits and resubmits |
| any | deleted | Seller/admin deletes (soft-delete) |

## Status Stored In Database

The `status` column on the listings table (or equivalent) stores the current status as an enum or string. The status is updated by:
- Handler logic on user actions
- Background job for expiry
- Admin operations handlers for moderation actions

## Impact on Quota

Only listings in `active` or `paused` status count toward the user's active listing quota. Listings in `draft`, `expired`, `rejected`, `suspended`, or `deleted` do not consume quota.

## Seller Visibility of Status

The seller's listing management dashboard shows all their listings with current status. For `pending_review` and `rejected` listings, the seller sees the reason (at a category level) and suggested action.
