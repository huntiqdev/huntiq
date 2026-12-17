# Location Classification

**Document ID:** 03/05/LOCATION_CLASSIFICATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## How Listings Are Tagged with Locations

Every listing requires a `location_id` reference to a node in the 417-node Ethiopia location hierarchy. This enables location-based filtering and browse.

## Location Selection in Listing Creation

The listing creation form presents a hierarchical location selector:
1. User selects a Region (or City Administration)
2. Zone options appear for the selected region
3. Woreda options appear for the selected zone
4. Kebele options appear if available for the selected woreda

The user can stop at any level (not all listings need kebele-level precision). A seller in Addis Ababa might specify "Bole Sub-City" (zone level) rather than a specific kebele.

## GPS Coordinates (Optional)

In addition to the administrative location hierarchy, listings can optionally include GPS coordinates (`gps_lat`, `gps_lon`). These are used for:
- Precise map marker display on listing detail pages
- More accurate proximity filtering (actual coordinates rather than bounding box center)

GPS input uses the browser's geolocation API or manual entry.

## Reverse Geocoding

When a user provides GPS coordinates, the system can determine the administrative location using local reverse geocoding:

1. The GPS coordinates are tested against stored bounding boxes in the locations table
2. The smallest bounding box that contains the coordinates identifies the most precise location node
3. The administrative hierarchy (kebele → woreda → zone → region) is derived from the matched node

This reverse geocoding is entirely local — no external geocoding API is called. This keeps the feature functional even without internet access to external services.

**Handler:** `backend/internal/handler/location_handler.go`

## Location Display

When displaying a listing's location:
- The system shows the location path from the most specific level to region: "Bole Kebele 03, Bole Sub-City, Addis Ababa"
- The language is selected based on the user's preference
- For search results, only the zone/woreda level is shown to avoid cluttering the listing card

## Multiple Locations per Listing

**Status:** NOT_IMPLEMENTED — Listings have a single primary location. A service provider who operates across multiple zones cannot currently tag multiple locations without creating multiple listings.

Future enhancement: allow up to 3 location tags per listing for service providers with broad coverage areas.
