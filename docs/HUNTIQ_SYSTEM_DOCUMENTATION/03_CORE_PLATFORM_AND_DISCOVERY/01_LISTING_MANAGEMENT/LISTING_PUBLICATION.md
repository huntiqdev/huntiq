# Listing Publication

**Document ID:** 03/01/LISTING_PUBLICATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Publication Flow

A listing is "published" when it transitions from DRAFT or PENDING_REVIEW to ACTIVE status and becomes visible in search and browse results.

## Automatic Publication (Clean Path)

For listings that pass all automated checks:

1. Seller submits the listing creation or updates a draft.
2. Backend validates all required fields.
3. Backend runs the AI content policy check via `backend/internal/ai/service.go` (using policy in `backend/ai/policy.json`).
4. If the policy check passes: listing status is set to `ACTIVE`, `published_at` is recorded, `expires_at` is set.
5. Listing is indexed in the search layer.
6. Seller receives confirmation.

**Time from submission to publication:** Near-instant (under 2 seconds for a clean listing).

## Moderation-Held Path

For listings that trigger content policy flags:

1. Same steps 1–3.
2. The AI policy check returns a flag (prohibited category, suspicious content, etc.).
3. Listing status is set to `PENDING_REVIEW`.
4. Listing is not visible publicly.
5. The listing enters the admin moderation queue.
6. An operations sub-role admin reviews the listing.
7. If approved: status → ACTIVE, published normally.
8. If rejected: status → REJECTED, seller notified with reason.

**Time from submission to publication:** Depends on admin queue turnaround. Target: 24 hours.

## Content Policy Triggers

Listings may be held for review if they:
- Are in a category associated with regulated goods (weapons, pharmaceuticals, etc.)
- Contain keywords on the prohibited terms list
- Have description patterns matching known fraud templates
- Include images that fail safe-image checks
- Are from a user account with elevated fraud risk score

## Admin Moderation

Handler: `backend/internal/handler/admin_operations_handler.go`

The admin moderation interface shows:
- Listing title, description, images, category, price
- The specific policy flag that triggered the hold
- The seller's account history and trust score
- Quick action buttons: Approve / Reject / Request Changes

## Publication Audit

Publication events are logged:
- Auto-published: logged with timestamp and AI policy check result
- Admin-approved: logged with admin ID, review notes, timestamp
- Admin-rejected: logged with admin ID, rejection reason, timestamp

Sellers can view the publication status of their listings in their seller dashboard.
