# Location Search

**Document ID:** DOC-03-05-LOCATION-SEARCH  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Sources:** `backend/internal/handler/location_handler.go`, `backend/internal/handler/product_handler.go`, `backend/internal/repository/location_hierarchy_repo.go`, `backend/internal/repository/product_repo.go`

## Listing filters

- `location_hierarchy_id` filters listings tagged with the selected canonical node or a descendant, using `get_location_descendants`.
- `location_id` and legacy text filters remain for compatibility with the old location structure.
- Proximity filtering accepts `lat`, `lng`, and `max_distance`. It uses listing coordinates only; listings without coordinates are not given a hierarchy-centroid fallback for this filter.
- Distance uses a spherical-distance calculation in SQL. No spatial database extension is required by this path.

Search and result ordering are implemented through the product repository; exact relevance and performance have not been measured against production data.

## Location name lookup

The API exposes multiple lookup paths:

| Endpoint | Data path | Behavior |
|---|---|---|
| `GET /api/locations/search?q=...` | Legacy locations repository | Compatibility text search. |
| `GET /api/locations/search-hierarchy?q=...&lang=...` | Canonical `location_hierarchy` | Fuzzy search across localized names and aliases. |
| `GET /api/locations/cities?q=...&lang=...&limit=...` | Canonical `location_hierarchy` | Bounded search/suggestions for active, non-deprecated city nodes. |
| `GET /api/locations/tree?lang=...` and `/api/locations/children` | Canonical `location_hierarchy` | Tree and direct-child browsing. |

The city-first selector uses canonical city search. Suggested results depend on active city rows in the deployed database; checked-in seed files are not production data evidence.

## GPS and reverse geocoding

Product proximity filters require listing coordinates and a positive `max_distance`; there is no universal default radius specified by the repository. `POST /api/locations/reverse-geocode` tries local stored bounds/centroids and can fall back to OpenStreetMap Nominatim. That reverse-geocoding path does not imply that every GPS listing is automatically assigned a location.

See [geographic hierarchy](GEOGRAPHIC_HIERARCHY.md) and [location validation](LOCATION_VALIDATION.md).
