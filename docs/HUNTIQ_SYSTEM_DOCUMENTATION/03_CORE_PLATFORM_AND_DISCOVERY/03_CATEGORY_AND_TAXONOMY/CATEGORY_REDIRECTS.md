# Category Redirect Resolution

**Document ID:** 03/03/CATEGORY_REDIRECTS  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED

## Current behavior

The `category_redirects` table maps a legacy `source_slug` to a `destination_id`, with a redirect type and reason. The database function `resolve_category_by_alias()` checks this mapping after direct category and alias matches. The API's category resolve path can therefore return the destination category for a matching legacy slug.

The repository also contains seed migrations for specific historical slug consolidations. This is identifier resolution, not evidence that every taxonomy edit has a redirect record.

## What is not implemented by this path

- Redirect records map slugs to category IDs; they are not an old-ID to new-ID mapping table.
- `GET /api/categories/slug/:slug` performs a direct slug lookup and returns not found when absent. It does not issue an HTTP 301/308 redirect.
- No automatic rewrite of existing product category assignments was found in the redirect resolver.
- No verified admin workflow for creating category redirects was found in the inspected routes.

## Implementation references

- Schema and resolver function: `backend/internal/database/migrations/054_category_system_fixes.sql`
- Seeded legacy mappings: migrations `059_canonical_taxonomy_restructure_and_i18n.sql`, `062_tourism_taxonomy_alignment.sql`, and `064_scoped_leaf_classification.sql`
- Alias resolution: `backend/internal/repository/category_hierarchy_repo.go`
- Direct slug endpoint: `backend/internal/handler/category_handler.go`

The presence of a redirect table or migration does not establish deployed database state; migration files are the source evidence used here.
