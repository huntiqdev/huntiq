# Location Validation

**Document ID:** DOC-03-05-LOCATION-VALIDATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Sources:** `backend/internal/service/product_service.go`, `backend/internal/repository/location_hierarchy_repo.go`, `backend/internal/service/location_service.go`, `backend/internal/service/geocoding/geocoding.go`, location routes in `backend/cmd/api/routes.go`

## Listing location validation

- The canonical location field is a positive integer `location_hierarchy_id`, not a UUID. The repository requires the row to exist, be active, not deprecated, and have a supported offering type: `region`, `zone`, `city`, `subcity`, `woreda`, or `kebele`.
- Legacy clients can still provide legacy location fields/IDs resolved against the separate `locations` structure. Canonical and legacy identifiers are distinct and are not automatically reconciled.
- Product create requires a usable location from the canonical ID, legacy ID, or region value. Canonical hierarchy-only listings are supported in the current source.
- Latitude and longitude must be supplied together. Each value must be finite and within the global coordinate range: latitude -90..90, longitude -180..180. Product input validation does not enforce an Ethiopia-only bounding box or verify that coordinates fall inside the selected location.
- Migration 068 adds a `NOT VALID` coordinate-pair database constraint. The migration file exists; its application and validation state in any live database are unknown.

## Reverse geocoding

`POST /api/locations/reverse-geocode` requires latitude and longitude in valid global ranges. The service first tries matching the checked-in location hierarchy by stored coordinate/bounding-box data and may fall back to OpenStreetMap Nominatim when local confidence is low. Results depend on available location data and the external fallback; the endpoint does not guarantee a match or prove the supplied coordinates belong to a listing's selected city.

## Administrative location routes

The `locations` permission gates the legacy `/api/admin/locations` routes and the canonical `/api/admin/location-hierarchy` list/detail/create/update/delete/import routes. The hierarchy has a separate test-geocode route. Do not assume the older removed `admin_hierarchy`/`admin_regions` service is present or that a location permission implies city-level data scoping.

## Privacy and remaining gaps

Public product responses redact exact coordinates and precise locality fields according to the current privacy path. Coordinate-to-city plausibility checks, profile city, multi-city service coverage, location proposals/approval, and virtual city-based staff assignment are not established. See [city-first implementation status](CITY_FIRST_LOCATION_AUDIT_AND_IMPLEMENTATION.md) and the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
