# Listing Editing

**Document ID:** 03/01/LISTING_EDITING  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Editability Rules

**Who can edit a listing:**
- The listing's owner (the user or entity who created it)
- An admin with the operations sub-role (limited fields for moderation purposes)

**When editing is allowed:**
- DRAFT status: all fields editable
- ACTIVE status: most fields editable; classification system cannot be changed
- PAUSED status: all fields editable
- PENDING_REVIEW: editing is restricted — the listing must be withdrawn from review first
- EXPIRED status: fields can be edited before renewal
- SUSPENDED status: cannot be edited by the user (admin can edit for moderation)

## Restricted Field Changes

When a listing is in ACTIVE status, the following restrictions apply:

**Classification system change:**  
Not allowed after first publication. A seller who needs to reclassify a listing from SYS_PROD to SYS_SRV must unpublish it, create a new listing, and delete or archive the original. This is enforced to prevent category gaming.

**Category change:**  
Allowed even on active listings. However, a category change triggers a re-evaluation by the AI content policy check. If the new category's policy context flags the listing, it is moved to PENDING_REVIEW.

**Price change:**  
Allowed at any time. Price changes do not trigger re-moderation.

**Images:**  
Sellers can add, replace, or remove images on active listings. New images are validated for format and size. If image content triggers policy flags, the listing moves to PENDING_REVIEW.

## Edit Workflow

**Endpoint:** `PUT /api/listings/:listing_id`  
**Auth required:** Yes  
**Ownership check:** Yes

1. User submits edited fields.
2. Backend validates ownership (user owns the listing or is an admin).
3. Backend validates the edited fields.
4. If category changed: re-run AI classification check.
5. If content policy flag triggered: set status to PENDING_REVIEW.
6. Otherwise: update the listing record and return success.

## Edit History

**Status:** NOT_IMPLEMENTED — The system does not currently maintain a revision history for listing edits. Only the current state is stored. For compliance purposes (especially for disputed transactions), it may be valuable to log significant field changes (price, category, description) with timestamps. This is a recommended future enhancement.

## Partial Edit vs. Full Replace

The edit endpoint accepts partial updates (PATCH semantics). Only the fields included in the request body are updated. This prevents accidental overwrites of fields the user did not intend to change.
