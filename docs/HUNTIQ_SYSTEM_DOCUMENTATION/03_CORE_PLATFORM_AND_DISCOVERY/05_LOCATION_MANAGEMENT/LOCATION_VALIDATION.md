# Location Validation

**Document ID:** 03/05/LOCATION_VALIDATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Validation Rules

Location inputs are validated at the backend before acceptance.

### Location ID Validation
- Must be a valid UUID
- Must correspond to an existing record in the `locations` table
- The corresponding location node must have `is_active = true`
- The referenced node must be within Ethiopia (all nodes in the seed data are, but this prevents injection of custom IDs)

### GPS Coordinate Validation
When GPS coordinates are provided:
- `gps_lat` must be between -90 and 90
- `gps_lon` must be between -180 and 180
- Both must be provided together (lat without lon or vice versa is rejected)
- Coordinates must fall within Ethiopia's geographic bounding box (approximately: lat 3.4–15.0, lon 33.0–48.0)

If the GPS coordinates are provided but fall outside Ethiopia's bounding box, the backend:
1. Rejects the GPS coordinates with a warning
2. Accepts the `location_id` (administrative hierarchy choice) without the GPS coordinates

### Location Level Requirements
- Minimum precision for a listing: Zone level (Level 2)
- Region-only tags (Level 1) are allowed but not recommended and may be shown differently in search results (less prominent)
- Kebele-level precision is optional but appreciated for local marketplace items

## Admin Location Validation

When an admin modifies a location node (name change, bounding box update), the admin hierarchy UI validates:
- The new bounding box is a valid rectangle (min < max for both lat and lon)
- The bounding box roughly contains the named location (checked against known centroid)
- The name is not empty in English and Amharic

## GPS Coordinate Use in Reverse Geocoding Validation

The reverse geocoding endpoint (`POST /api/locations/reverse-geocode`) validates GPS coordinates and returns the matched location node. The response includes:
- Matched location ID and full path (kebele → woreda → zone → region)
- Confidence level (high if the point is well inside the bounding box, low if near a boundary)
- If no bounding box matches: returns null location (invalid/outside Ethiopia)
