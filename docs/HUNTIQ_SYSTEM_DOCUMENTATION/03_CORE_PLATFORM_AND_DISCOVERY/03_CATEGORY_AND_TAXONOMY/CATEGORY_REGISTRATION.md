# Category Registration and Management

**Source:** `backend/internal/handler/category_handler.go`, `backend/internal/service/category_hierarchy_service.go`, migrations 054 and 059–064

**Review date:** 2026-12-19  
**Status:** Administrative category CRUD exists; data quality and deployed state are unverified.

## Current Implementation

Category administration uses `CategoryHandler` and `CategoryHierarchyService`. Routes are registered under `/api/admin/category-hierarchy` and protected by the `categories` permission in `backend/cmd/api/routes.go`. Create, update, status, reorder, and delete operations call the service/repository layer and invalidate category caches where implemented.

`CreateCategory` accepts the `CategoryHierarchy` model. The service requires an English name and a supported classification-system code, generates or validates the slug, checks slug uniqueness, and validates parent existence, leaf status, review state, and matching classification system. The exact model and checks in source remain authoritative as they evolve.

## Related Routes and Data

- Admin hierarchy: `GET/POST /api/admin/category-hierarchy`, plus item update/status/reorder/delete routes.
- Alias management: `POST/DELETE /api/admin/categories/:id/aliases`; public alias listing and category resolution are separate routes.
- Classification schemes, placements, concepts, relationships, attribute rules, and audit logs use `ClassificationHandler`, not an assumed single hierarchy handler.
- Category hierarchy and aliases are persisted in PostgreSQL and shaped by migrations, including migrations 054 and 059–064.

## Constraints

- Admin endpoints require the server-side `categories` permission.
- Source-level category support does not establish that seeded production taxonomy is complete or current.
- Bulk import/export endpoints exist in `MasterDataHandler`; import validation and production data quality require separate verification.
- Category CRUD does not guarantee cache behavior, localization completeness, or search relevance across every client.

See the [complete schema register](../../09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/COMPLETE_SCHEMA_REGISTER.md) and [classification implementation status](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
