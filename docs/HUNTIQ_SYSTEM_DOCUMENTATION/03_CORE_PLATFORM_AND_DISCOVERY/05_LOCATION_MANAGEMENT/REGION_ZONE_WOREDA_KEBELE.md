# Administrative Location Vocabulary

**Document ID:** DOC-03-05-ADMIN-LOCATION-VOCABULARY  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Sources:** `backend/internal/models/masterdata.go`, `backend/internal/models/location_hierarchy.go`, and `backend/internal/database/loccatdata/locations/`

This page describes the vocabulary used by HUNTIQ's location data. It is not an authoritative or complete statement of Ethiopia's current administrative divisions. Seed records and live database rows can differ.

## Location node types

The canonical hierarchy can contain `country`, `region`, `zone`, `city`, `subcity`, `woreda`, and `kebele` nodes. Parent-child depth is represented by each node's parent, level, and path; it is not fixed to a single four-level structure. Some cities are represented alongside region/zone structures, while other branches use different levels.

The model stores four localized labels (English, Amharic, Oromo, and Tigrinya), a slug, aliases, ordering, active/deprecated state, and optional point/bounding-box coordinates. The canonical IDs are integers.

## Seed and display limits

Seed files under `loccatdata/` provide import source and curated labels. They do not establish deployed coverage, the total number of current administrative units, or an official gazetteer. Use the deployed hierarchy API/database for current operational nodes and consult the relevant government source for an authoritative administrative reference.

Public listing display and search use canonical hierarchy breadcrumbs where available. Legacy `locations` text fields are maintained for compatibility and can be incomplete or out of sync with canonical nodes.

See [geographic hierarchy](GEOGRAPHIC_HIERARCHY.md), [location search](LOCATION_SEARCH.md), and [location validation](LOCATION_VALIDATION.md).
