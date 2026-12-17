# Category Hierarchy

**Document ID:** 03/03/CATEGORY_HIERARCHY  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Hierarchy Design

The category hierarchy uses a tree structure with parent-child relationships. Each node knows its parent, making it straightforward to traverse up (ancestors) or down (children). A materialized path column (`path`) allows efficient querying of full lineage without recursive CTE queries.

## Traversal Operations

**Get children of a node:**  
`SELECT * FROM categories WHERE parent_id = :id AND is_active = true`

**Get ancestors (breadcrumb path):**  
Using the materialized path: `SELECT * FROM categories WHERE path LIKE ':prefix/%'` or by parsing the path string.

**Get all descendants:**  
Using the materialized path prefix matching or a recursive CTE.

**Get leaf categories for a system:**  
`SELECT * FROM categories WHERE system_code = :sys AND is_leaf = true AND is_active = true`

These queries are encapsulated in `backend/internal/repository/category_hierarchy_repo.go` and exposed through `backend/internal/service/category_hierarchy_service.go`.

## Depth Rules

- **Depth 0:** System root (SYS_PROD, SYS_SRV, etc.)
- **Depth 1:** Top-level categories (Electronics, Vehicles, etc.)
- **Depth 2–5:** Intermediate categories
- **Leaf nodes:** Can be at depth 2 (simple categories) or depth 5–6 (highly specific categories)

The taxonomy does not enforce a strict maximum depth, but the initial seed data was designed to stay within 6 levels for usability.

## Orphan Prevention

A category cannot be created without a valid parent. The parent must be a non-leaf node or a system root. Creating an orphan category (parent_id = NULL but not a system root) is rejected by the service layer.

## Deactivation vs. Deletion

Categories are never hard-deleted. Instead, they are deactivated (`is_active = false`). Deactivation:
- Hides the category from new listing creation
- Does not affect existing listings that use the category (they retain their category assignment)
- Can be reversed if the deactivation was an error

Before deactivating a category, the admin should:
1. Check if any active listings use it
2. If yes: either wait for them to expire or use a category redirect to migrate listings to an alternative category

## Category Caching

The full category tree is a large dataset (20,528 nodes) that changes infrequently. It is cached in the platform's cache layer (`backend/internal/cache/cache.go`) with a configurable TTL. API responses for category tree requests are served from cache on most calls.

Cache invalidation is triggered when an admin creates, updates, or deactivates a category.
