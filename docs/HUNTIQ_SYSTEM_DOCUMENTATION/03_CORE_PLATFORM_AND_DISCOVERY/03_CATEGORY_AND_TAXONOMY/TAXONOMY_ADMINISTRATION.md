# Taxonomy Administration

**Document ID:** 03/03/TAXONOMY_ADMINISTRATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Admin Access

Taxonomy administration requires the **hierarchy sub-role** in the admin portal. The admin frontend page at `frontend/src/app/admin/categories/page.tsx` provides the management UI.

## Available Admin Operations

| Operation | Description | Impact |
|---|---|---|
| Create category | Add a new node to the taxonomy | Immediate; cache invalidated |
| Edit category name | Update multilingual names | Immediate |
| Edit synonyms | Update search aliases | Search reindex triggered |
| Move category | Change parent node | May affect materialized paths |
| Deactivate category | Hide from listing creation | Does not affect existing listings |
| Reactivate category | Re-enable a deactivated category | Immediate |
| Create redirect | Map old category to new after a move | Immediate |

## Category Moving

Moving a category to a different parent is a sensitive operation:
1. Admin selects the category to move and the new parent.
2. The service recalculates the materialized path for the moved node and all its descendants.
3. If the new parent belongs to a different system_code: the move is rejected (cross-system moves are not allowed — a category cannot change its classification system).
4. Active listings in the moved category retain their `category_id` (which is stable), so they are unaffected.
5. Cache is invalidated.

## Audit Trail

All taxonomy changes are logged in the admin audit table:
- Admin ID who made the change
- Operation type (create/edit/move/deactivate)
- Before and after state (for edits)
- Timestamp

## Taxonomy Review Process

The taxonomy should be reviewed periodically (e.g., annually) by the admin team to:
- Identify categories with zero or very few listings (candidates for deactivation)
- Identify missing categories based on search queries that don't match existing categories
- Review multilingual name quality
- Align with any changes in Ethiopian economic classification standards

## Taxonomy Analytics

Admin analytics show:
- Listing count per category (top 100 and bottom 100)
- Search term frequencies that matched/didn't match categories (future feature)
- Category tree heatmap showing usage concentration

This data drives taxonomy improvement decisions.
