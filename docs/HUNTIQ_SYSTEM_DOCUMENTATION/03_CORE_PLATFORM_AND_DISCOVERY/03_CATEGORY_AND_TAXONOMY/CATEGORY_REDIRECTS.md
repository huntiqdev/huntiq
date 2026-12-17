# Category Redirects

**Document ID:** 03/03/CATEGORY_REDIRECTS  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIAL

## Purpose

Category redirects handle situations where a category has been merged, moved, split, or renamed, and existing links or SEO paths pointing to the old category need to be redirected to the new one.

## When Redirects Are Needed

1. **Category merge:** Two overlapping categories are combined into one. Old category ID → new category ID.
2. **Category split:** A broad category is divided into more specific sub-categories. Old category → one of the new sub-categories (best match redirect).
3. **Category move:** A category is moved to a different parent. The slug/path changes, so existing URLs need to redirect.
4. **Category rename:** The URL slug changes. Old slug → new slug redirect.

## Redirect Types

### ID-based Redirect
Maps an old `category_id` to a current `category_id`. Used internally for listings that were assigned to a category that no longer exists or has been merged.

**When encountered:** If the system finds a listing with a `category_id` that is deactivated, it looks up the redirect table to find the canonical replacement category.

### Slug-based Redirect
Maps an old URL path (e.g., `/categories/mobile-phones`) to a new path (e.g., `/categories/smartphones`). Used for SEO and bookmarked URLs.

Implemented as 301 redirects in the Next.js routing layer.

## Redirect Table

A `category_redirects` table (or equivalent) stores:
- `old_category_id` — the deprecated category
- `new_category_id` — the replacement
- `redirect_type` — merge, split, rename, move
- `created_at`
- `created_by` — admin who created the redirect

## Current Implementation Status

**PARTIAL** — The data model for redirects is designed. The admin UI for creating redirects is accessible. However:
- Not all historical category reorganizations have redirect records
- The slug-based URL redirect handling in Next.js may require additional configuration for edge cases
- Automated listing migration (updating `category_id` on existing listings to point to the new category after a merge) is not fully implemented

## Listing Migration After Category Merge

When two categories are merged, existing listings in the deprecated category ideally should have their `category_id` updated to the new canonical category. This ensures:
- Accurate listing counts per category
- Correct attribute validation (new category may require different attributes)
- Consistent search behavior

This migration can be performed by an admin via a bulk update operation or by a background migration script. The migration should be logged in the audit trail.
