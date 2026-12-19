# Category Aliases

**Source:** category handler/service/repository and migrations 054, 059–064

**Review date:** 2026-12-19  
**Status:** Alias storage, administration, and category resolution exist; search quality is not measured.

## Current Implementation

Category aliases are persisted in `category_aliases` and managed through `CategoryHandler` and `CategoryHierarchyService`. The service supports listing, adding, and deleting aliases with a language value. Admin add/delete routes are permission-gated by `categories`; the public category API exposes alias listing and category resolution.

Relevant sources include:

- `backend/internal/handler/category_handler.go`
- `backend/internal/service/category_hierarchy_service.go`
- `backend/internal/repository/category_repo.go`
- migrations 054 and 059–064, which normalize and enrich alias/taxonomy behavior

## Limits

- Alias existence does not prove complete coverage for Amharic, Oromo, Tigrinya, or English.
- The stored language codes and normalization behavior are defined by current migration/service code; use `om` where the current schema/API uses canonical Oromo codes rather than assuming `or`.
- No alias-usage analytics or AI-generated alias workflow is established by the current handlers.
- Search relevance and multilingual convergence have no measured acceptance result in this repository.

Review alias data and resolution behavior against the live database before making claims about production coverage. See [category registration](CATEGORY_REGISTRATION.md) and the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
