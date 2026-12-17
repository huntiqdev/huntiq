# Location Search

**Document ID:** 03/05/LOCATION_SEARCH  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Location-Based Search Modes

HUNTIQ supports two location-based search approaches:

### Mode 1: Administrative Hierarchy Filter
The user selects a location from the administrative hierarchy (region/zone/woreda/kebele). The search returns all listings tagged with the selected node or any of its descendants.

Example: User selects "Kirkos Sub-City" → returns listings tagged with Kirkos and all kebeles within Kirkos.

This is implemented using materialized path prefix matching on the locations table, similar to the category hierarchy search.

### Mode 2: GPS Proximity Search
The user shares their GPS location (or the browser detects it). The search returns listings within a configurable radius in km.

This mode uses the listing's `gps_lat`/`gps_lon` columns (when available) or falls back to the centroid of the listing's administrative location node.

Distance calculation:
```sql
-- Haversine formula approximation
SELECT *,
  (6371 * acos(
    cos(radians(:user_lat)) * cos(radians(gps_lat)) 
    * cos(radians(gps_lon) - radians(:user_lon)) 
    + sin(radians(:user_lat)) * sin(radians(gps_lat))
  )) AS distance_km
FROM listings
WHERE status = 'active'
HAVING distance_km < :radius_km
ORDER BY distance_km ASC;
```

The radius default is 10km, configurable per search request (5, 10, 25, 50km options).

## Location Search in Browse Interface

The browse pages (`frontend/src/app/find/page.tsx`, `frontend/src/app/list/page.tsx`) present:
- A location hierarchy selector dropdown
- A "Near me" button that uses the browser's geolocation API
- A search box for location name text search

## Location Name Search

Users can type a location name in the search interface and get autocomplete suggestions from the 417-node hierarchy. The autocomplete matches against all language versions of location names (English and Amharic).

**Endpoint:** `GET /api/locations/search?q=:query`  
**Handler:** `backend/internal/handler/location_handler.go`

## Location Validation on Listing

When a seller submits a listing, the `location_id` is validated against the locations table. Invalid or inactive location IDs are rejected with a descriptive error.
