# Category and Entity Relationships

**Document ID:** 03/03/SEMANTIC_RELATIONSHIPS  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED

## Current relationship data

HUNTIQ supports more than the parent-child taxonomy tree:

- `classification_relationships` stores active relationships between category concepts. `GET /api/categories/:id/related` returns the related categories for discovery UI.
- `entity_relationships` connects canonical entities to entities or target categories. Product search can use active entity-to-category relationships to include matching listings while browsing a category.
- Classification crosswalks separately map internal categories to external standards using relation values such as `exact`, `close`, `broader`, `narrower`, and `related`.
- Category aliases and canonical entity aliases support term resolution; these are not the same as relationship edges.

These are database-backed mappings and rules. The inspected code does not generate or refresh them through Gemini or automatically learn them from listing co-occurrence.

## Boundaries

Related-category discovery is implemented; a related-category endpoint does not imply a related-listings carousel. Cross-category product visibility is supported in search for configured active entity relationships, but the scope and quality depend on those mappings. See [Related Listings](../07_DISCOVERY_EXPERIENCE/RELATED_LISTINGS.md) for the separate product recommendation status.

## Implementation references

- Relationship tables: migrations `043_universal_entity_intelligence_engine.sql` and `063_global_classification_crosswalks.sql`
- Related category query and endpoint: `backend/internal/repository/category_hierarchy_repo.go`, `backend/internal/handler/category_handler.go`
- Search use of entity relationships: `backend/internal/repository/product_repo.go`
- Crosswalk relation validation: `backend/internal/service/masterdata_service.go`
