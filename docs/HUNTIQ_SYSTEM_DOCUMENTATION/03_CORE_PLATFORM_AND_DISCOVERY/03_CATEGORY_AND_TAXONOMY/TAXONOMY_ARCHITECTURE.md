# Taxonomy Architecture

**Document ID:** 03/03/TAXONOMY_ARCHITECTURE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED for the canonical category hierarchy and listing validation; deployed data and counts are UNVERIFIED.

## Canonical Model

The operational category tree is stored in category_hierarchy. Its primary keys are integer IDs, with parent_id, classification_system_code, localized names, slug, level, materialized path, active/leaf/archive state, and taxonomy-review fields. Product listings carry category_hierarchy_id as the canonical category reference; category_id remains for compatibility with the older category structure.

The category families and classification-system metadata are maintained as seed/master-data files under backend/internal/database/loccatdata/categories/classification-systems/. The repository does not establish a live or production node count, so this document makes no fixed count claim.

## Classification Engine

Migration 042 defines seven baseline schemes: SYS_PROD, SYS_SRV, SYS_EMP, SYS_GIG, SYS_MED, SYS_OPP, and SYS_PRM. It also defines relationship vocabulary and classification metadata. In this schema, classification_concepts and classification_placements are compatibility views over category_hierarchy nodes; they are not separate authoritative category trees. Scheme assignments and related classification tables provide additional mapping and rule structures.

The listing service checks that a selected canonical category exists, is active, is not archived, is a selectable leaf, and is not awaiting review either directly or through a reviewed ancestor. If the request supplies a classification-system code, it must match the category.

## Listing and Discovery Use

Listings use the selected leaf category for taxonomy assignment. Search and product filtering query category descendants through database functions and may also use canonical entity relationships. The source reviewed here does not implement category-based commission calculation; listing fee logic is separately driven by seller tier, duration, price, and fee settings.

The classification tables, views, and category JSON seeds describe the checked-in architecture. They do not prove that a migration has run or that production contains all seeded nodes.

## Names, Aliases, and External Crosswalks

Category records support English, Amharic, Afaan Oromo, and Tigrinya names plus a dynamic i18n map. The schema retains legacy category_aliases and adds classification_aliases. Reviewed external classification mappings are stored separately and runtime reads expose only verified mappings. These structures should not be collapsed into a claim that every node has complete translations or external-standard coverage.

## Maintenance and Source Anchors

Category administration is implemented through CategoryHandler, CategoryHierarchyService, and CategoryHierarchyRepo. The canonical schema and compatibility views are defined by backend/internal/database/migrations/042_category_taxonomy_and_classification_engine.sql; the canonical restructuring and seed data are documented in migration 059 and the loccatdata tree. Seed files are inputs, not evidence of deployed database contents.
