# Taxonomy Administration

**Document ID:** 03/03/TAXONOMY_ADMINISTRATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED; category administration routes exist, while workflow coverage and deployed taxonomy quality are unverified.

## Access and Operations

Category administration is registered under /api/admin/category-hierarchy and protected by the categories permission. Current handler operations include listing, category creation/update, status changes, display-order changes, deletion, statistics, and alias management. Exact route shapes and validation are defined in backend/cmd/api/routes.go and backend/internal/handler/category_handler.go.

The admin categories page is frontend/src/app/admin/categories/page.tsx. Page presence alone does not prove every control succeeds against a deployed database.

## Taxonomy Safety

New listings cannot use an inactive, archived, non-leaf, or taxonomy-review category. Deletion is allowed only when repository checks find no children or products referencing that category; referenced categories should generally be deactivated to preserve history. Schema constraints can impose further restrictions.

The source does not support the former claims of a special hierarchy sub-role, automatic search reindexing, a category-move workflow, or a guaranteed category redirect process. Alias and redirect capabilities have separate schema/API boundaries and should be documented against their own handlers.

## Audit and Cache

Category write paths invalidate category caches where the handlers/repository perform those writes. Handler logging is wired through an optional admin logger; this page does not claim an exhaustive before/after taxonomy audit trail for every operation.

## Operational Boundary

The source tree contains taxonomy seed files and migrations, but no live category count, localization-completeness report, or production data-quality result was inspected.

Source anchors: backend/cmd/api/routes.go, backend/internal/handler/category_handler.go, backend/internal/service/category_hierarchy_service.go, backend/internal/repository/category_hierarchy_repo.go, and frontend/src/app/admin/categories/page.tsx.
