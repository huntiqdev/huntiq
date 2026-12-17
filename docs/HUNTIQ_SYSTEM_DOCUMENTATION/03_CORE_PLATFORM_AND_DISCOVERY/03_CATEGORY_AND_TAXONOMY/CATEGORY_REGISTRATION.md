# Category Registration

**Document ID:** 03/03/CATEGORY_REGISTRATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Who Can Add Categories

Only admin users with the **hierarchy sub-role** can add, edit, or deactivate categories. Category management is not self-service for marketplace users — this prevents category proliferation and maintains taxonomy integrity.

## Admin Category Creation

**Handler:** `backend/internal/handler/admin_hierarchy_handler.go`

Required inputs:
- `parent_id` — the parent category node
- `system_code` — inherited from parent (cannot be changed after creation)
- `name_en` — English name (required)
- `name_am` — Amharic name (required)
- `name_or` — Oromo name (optional but strongly recommended)
- `name_ti` — Tigrinya name (optional but strongly recommended)
- `slug` — URL-safe identifier (auto-generated from English name if not provided)
- `is_leaf` — whether this is a leaf node (default: true; can be false if the new node will have children)

Optional inputs:
- `synonyms` — alternative names/aliases for search
- `description` — brief description of what belongs in this category
- `icon` — icon identifier for UI rendering

## Validation on Creation

- Parent must exist and be active
- Slug must be unique within the system
- English and Amharic names are required
- If `is_leaf = false`, no listings can be created in this category until it has at least one leaf child

## Bulk Import

**Status:** PARTIAL — The initial 20,528 categories were imported in bulk via seed scripts (`backend/internal/database/seed.go`). There is no current admin UI for bulk taxonomy import. Future versions may add a CSV import tool for large-scale taxonomy updates.

## Category Addition Workflow

1. Admin identifies a gap in the taxonomy (e.g., a new type of product category needed).
2. Admin checks for existing categories that could serve (to avoid duplication).
3. Admin creates the new category under the appropriate parent.
4. Admin adds multilingual names.
5. Admin adds synonyms for search discoverability.
6. The category is immediately available to sellers for listing creation.
7. Cache is invalidated to reflect the new taxonomy state.

## Naming Standards

- Category names should be nouns or noun phrases
- Names should be specific enough to be useful but broad enough to aggregate related listings
- Avoid brand names as category names (e.g., "Sony TVs" should be "LED TVs" under Electronics/TVs)
- Amharic names should use standard Ethiopian/Amharic terminology

## Category ID Stability

Category IDs (UUIDs) are permanent. If a category is renamed or reorganized, its ID does not change. Listings retain their category assignment even after a rename. This ensures historical data integrity.
