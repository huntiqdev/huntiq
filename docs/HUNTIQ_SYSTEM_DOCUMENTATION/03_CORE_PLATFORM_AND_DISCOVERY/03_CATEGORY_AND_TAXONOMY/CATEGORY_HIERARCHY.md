# Category Hierarchy

**Document ID:** 03/03/CATEGORY_HIERARCHY  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED in the current backend; live taxonomy contents remain UNVERIFIED.

## Hierarchy Design

category_hierarchy is a parent-child tree with integer IDs, level, and a materialized path such as /1/5/12/. The schema permits non-negative levels and does not impose the old six-level maximum. Category-tree API responses default to depth 4, which is a response default rather than a taxonomy depth rule.

The repository provides category lookup, breadcrumb, child, tree, and descendant operations. Category listing filters call the database descendant function; the materialized path is also used by eligibility and ancestry checks. The legacy categories structure remains available for compatibility and should not be confused with the canonical hierarchy.

## Listing Eligibility

New listings must reference an existing active, non-archived leaf category that is not marked for taxonomy review. Review state on an ancestor also prevents use of that subtree. A supplied classification-system code is checked against the chosen category.

## Deactivation and Deletion

Categories can be deactivated and archived. The repository also has a hard-delete operation, but it rejects deletion when the category has children or products referencing it; database relationships may impose additional restrictions. Deactivation is the recommended way to preserve referenced taxonomy history. A blanket guarantee that categories are never hard-deleted is incorrect.

## Category Tree Caching

The category-tree endpoint caches serialized responses for one hour through the configured cache abstraction. That abstraction uses Redis when configured and reachable, and otherwise falls back to process memory. The repository also keeps selected root/tree results in a process-level cache for up to 15 minutes. Category administration invalidates these caches through its write paths; behavior across multiple application instances depends on the configured shared cache.

## Source Anchors

- Schema and descendant functions: backend/internal/database/migrations/042_category_taxonomy_and_classification_engine.sql
- Repository: backend/internal/repository/category_hierarchy_repo.go
- Service: backend/internal/service/category_hierarchy_service.go
- Tree endpoint and response cache: backend/internal/handler/category_handler.go
- Cache backend selection: backend/internal/cache/cache.go
