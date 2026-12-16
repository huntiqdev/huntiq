# Location Management
> Source-verified. 2026-12-10.

---

## Scale and Source

| Metric | Value |
|--------|-------|
| Total location nodes | 417 |
| Source file | `ET.json` (133 KB, single nested tree) |
| DB table | `location_hierarchy` |
| Legacy flat table | `locations` |

---

## Location Hierarchy Types

| Type | Count | Has Bounding Box? |
|------|-------|------------------|
| country | 1 | ✅ |
| region | 12 | ✅ |
| zone | 90 | ❌ No GPS matching possible |
| city | 12 | ✅ |
| subcity | 13 | 11/13 ✅ |
| woreda | 289 | 122/289 ✅ |

> **Known gap:** 90 zones have no bounding boxes — GPS cannot match to zone level.

---

## ET.json Nested Format

```json
{
  "id": 1, "code": "ET", "slug": "ethiopia", "type": "country",
  "names": {"en": "Ethiopia", "am": "ኢትዮጵያ", "om": "Itoophiyaa", "ti": "ኢትዮጵያ"},
  "geo": {"lat": 8.00, "lng": 38.00, "bbox": [3.4, 14.9, 32.99, 47.98]},
  "children": [
    {
      "id": 2, "code": "AA", "slug": "addis-ababa",
      "type": "city",
      "names": {"en": "Addis Ababa", ...},
      "geo": {"lat": 9.03, "lng": 38.74, "bbox": [8.75, 9.17, 38.60, 38.95]},
      "children": [
        {"id": 16, "code": "AA-BO", "slug": "addis-ababa-bole", "type": "subcity", ...}
      ]
    }
  ]
}
```

The seed loader `flattenLocationTree()` derives `parent_id`, `path`, `level`, `is_leaf` from tree position.

---

## Location Hierarchy Fields

| Field | Type | Purpose |
|-------|------|---------|
| `id` | int | Primary key |
| `parent_id` | int | FK → self |
| `location_type` | varchar | country/region/zone/city/subcity/woreda |
| `name_en/am/om/ti` | varchar | 4-language names |
| `slug` | varchar | URL-safe (unique) |
| `admin_code` | varchar | Official administrative code |
| `level` | int | Depth (0=country) |
| `path` | varchar | `/1/2/16/` materialized |
| `latitude/longitude` | numeric | Centroid coordinates |
| `min_lat/max_lat/min_lng/max_lng` | numeric | Bounding box for GPS |
| `aliases` | text[] | Search aliases |
| `is_active/is_leaf/is_deprecated` | bool | Status flags |
| `replaced_by_id` | int | For deprecated → new mapping |

---

## GPS Reverse Geocoding

**File:** `internal/service/geocoding/geocoding.go`  
**Endpoint:** `POST /api/locations/reverse-geocode`

```json
Request:  {"latitude": 9.03, "longitude": 38.74, "language": "en"}
Response: {
  "matched_location": {
    "location_id": 300,
    "location_type": "woreda",
    "name": "Autobus Tera (Addis Ketema Woreda 05)",
    "region": "Addis Ababa",
    "city": "Addis Ababa",
    "subcity": "Addis Ketema",
    "woreda": "...",
    "confidence": 0.95,
    "breadcrumbs": [...],
    "provider": "local_db"
  }
}
```

**Algorithm:** `LocalDBProvider.MatchByCoordinates()` — matches GPS against bounding boxes, returns deepest matching level + confidence score.

> **Note:** Addis Ababa has type `city` but functions as a region. When filling `LocationValue`, the `city` field is mapped to `region` for consistency.

---

## Location Search Endpoints

| Endpoint | Use |
|----------|-----|
| `GET /api/locations/regions` | All 24 regions/cities |
| `GET /api/locations/zones` | Zones (optionally filtered by region) |
| `GET /api/locations/subcities` | Subcities |
| `GET /api/locations/woredas` | Woredas |
| `GET /api/locations/search?q=...` | Old flat search (returns region/subcity/woreda) |
| `GET /api/locations/search-hierarchy?q=...&lang=...` | **Recommended** — fuzzy, returns full node + breadcrumbs |
| `GET /api/locations/children?parent_id=...` | Children of a node |
| `GET /api/locations/tree?lang=...` | Full hierarchy tree |
| `POST /api/locations/reverse-geocode` | GPS → location |

---

## Frontend LocationSelector

**File:** `frontend/src/components/location/LocationSelector.tsx`

Three entry paths:
1. **GPS button** → `reverseGeocode()` → autofills all matched levels
2. **Text search** → `searchLocationHierarchy()` → fuzzy, any level, breadcrumb parsing
3. **Dropdown cascade** → region → zone → subcity → woreda

Result shape: `LocationValue { region, zone, subcity, woreda, kebele, specific_area, latitude, longitude, location_hierarchy_id }`

---

## Location Localization

Each node has `name_en`, `name_am`, `name_om`, `name_ti`.  
Frontend uses `locName(item, locale)` from `frontend/src/lib/location.ts`.  
Fallback: always `name_en`.

---

## Recursive DB Functions

Defined in migration `020_location_tables.sql`:

| Function | Purpose |
|----------|---------|
| `get_location_descendants(id)` | All descendants of a location |
| `get_location_ancestors(id)` | Ancestor breadcrumb path |

---

## Admin Location Management

| Endpoint | Permission |
|----------|-----------|
| `GET /admin/location-hierarchy` | locations |
| `POST /admin/location-hierarchy` | locations |
| `PUT /admin/location-hierarchy/:id` | locations |
| `DELETE /admin/location-hierarchy/:id` | locations |
| `POST /admin/location-hierarchy/import` | locations |
| `POST /admin/location-hierarchy/test-geocode` | locations |
