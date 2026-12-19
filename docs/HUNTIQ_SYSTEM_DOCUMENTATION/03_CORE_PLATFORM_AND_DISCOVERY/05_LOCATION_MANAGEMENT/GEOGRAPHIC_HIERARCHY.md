# Geographic Hierarchy

**Document ID:** DOC-03-05-GEOGRAPHIC-HIERARCHY  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Sources:** `backend/internal/models/masterdata.go`, `backend/internal/models/location_hierarchy.go`, `backend/internal/repository/location_hierarchy_repo.go`, and location migrations/seeds

## Canonical location tree

`location_hierarchy` is the canonical multilingual tree used by hierarchy browsing, city search, canonical listing location IDs, and reverse-geocoding lookup. Its IDs are integers. Nodes include parent/path data, a `location_type`, localized names (English, Amharic, Oromo, Tigrinya), aliases, ordering, active/deprecated state, and optional coordinate/bounding-box data.

Supported location types in the current model include `country`, `region`, `zone`, `city`, `subcity`, `woreda`, and `kebele`. The tree does not require every branch to use an identical depth. Offering validation accepts active, non-deprecated region, zone, city, subcity, woreda, or kebele nodes.

## Legacy location structure

A separate legacy `locations` structure stores denormalized region/zone/subcity/woreda values and integer IDs. Some compatibility filters and older clients still use it. `location_id` and `location_hierarchy_id` point to different structures and are not interchangeable; reconciliation is not automatic.

## Seed and deployment boundary

Checked-in JSON under `backend/internal/database/loccatdata/` is import/seed source, not proof of production rows, coverage, or freshness. Counts and administrative names may vary as seed data changes. A live database and its migration ledger were not queried for this documentation audit.

## Consumers

- Location tree, direct-child, hierarchy-search, and city-search endpoints support the frontend selector.
- Product records can use a canonical hierarchy ID or a legacy location ID.
- Product discovery filters by a selected hierarchy node and its descendants when a canonical ID is supplied.
- Reverse geocoding matches coordinates against local hierarchy data first and can fall back to Nominatim.

See [location search](LOCATION_SEARCH.md), [location validation](LOCATION_VALIDATION.md), and [city-first implementation status](CITY_FIRST_LOCATION_AUDIT_AND_IMPLEMENTATION.md).
