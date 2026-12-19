# Location Assignment and Display

**Document ID:** DOC-03-05-LOCATION-CLASSIFICATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Sources:** Product/location services and repositories; migrations 068–070; frontend `LocationSelector`

## Assigning a location to a listing

Product records can carry a canonical `location_hierarchy_id` and/or a legacy `location_id`. These are separate references. The current listing selector is city-first and submits the canonical integer hierarchy ID; legacy region/zone/subcity/woreda values remain available for compatibility. Optional locality text and GPS coordinates are separate listing fields.

The backend validates canonical offering locations as active, non-deprecated supported hierarchy nodes. A supplied latitude and longitude must be paired and within global numeric ranges. The product path does not verify that coordinates are inside Ethiopia or inside the selected location boundary.

## Reverse geocoding

`POST /api/locations/reverse-geocode` first matches coordinates against the canonical hierarchy's stored bounding boxes/centroids and uses confidence thresholds. If the local match is absent or low-confidence, the service may request a reverse-geocode result from OpenStreetMap Nominatim. It may return a partial local match if the external fallback does not produce a result. Provider access and data coverage are not guaranteed.

This endpoint returns a suggestion; product create/update validates the selected hierarchy ID separately. Reverse geocoding does not automatically assign a listing location.

## Display and privacy

Product queries can derive city labels from the canonical hierarchy when the legacy location join is absent. Public product responses redact exact coordinates and precise locality fields under the current privacy path. Check current API response code before relying on older display examples.

## Remaining limits

Each product has one primary hierarchy location. Multi-city/service-area coverage, remote/national location policy, city-bounds coordinate checks, and account-profile city selection are not implemented. Live hierarchy data and migration application are unverified. See [location validation](LOCATION_VALIDATION.md), [location search](LOCATION_SEARCH.md), and [city-first audit](CITY_FIRST_LOCATION_AUDIT_AND_IMPLEMENTATION.md).
