# Geographic Hierarchy

**Document ID:** 03/05/GEOGRAPHIC_HIERARCHY  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Overview

HUNTIQ uses a 4-level geographic hierarchy based on Ethiopia's administrative divisions. The hierarchy has 417 nodes covering the entire country. Each node has GPS bounding box coordinates that enable reverse geocoding without an external API.

## Hierarchy Levels

```
Level 1: Region (or City Administration)
  └── Level 2: Zone
        └── Level 3: Woreda
              └── Level 4: Kebele
```

**Ethiopia has:**
- 11 Regions + 2 City Administrations (Addis Ababa, Dire Dawa) = 13 Level 1 nodes
- Multiple zones per region
- Multiple woredas per zone
- Multiple kebeles per woreda

The 417 nodes represent a curated subset that covers the administratively and economically significant divisions. Not every kebele in Ethiopia has a node — the coverage focuses on urban and semi-urban areas.

## Node Data Structure

Each location node has:
- `id` — UUID
- `parent_id` — references parent node (NULL for regions)
- `name_en` — English name
- `name_am` — Amharic name
- `name_or` — Oromo name (where applicable)
- `name_ti` — Tigrinya name (where applicable)
- `level` — integer (1=region, 2=zone, 3=woreda, 4=kebele)
- `type` — region, zone, woreda, kebele, city_admin
- `bbox_min_lat`, `bbox_min_lon`, `bbox_max_lat`, `bbox_max_lon` — bounding box coordinates
- `centroid_lat`, `centroid_lon` — approximate center point
- `is_active` — boolean

## Data Source

Location data is seeded from files in `backend/internal/database/loccatdata/` and loaded via `backend/internal/database/seed.go`. The bounding boxes were sourced from Ethiopian administrative boundary datasets.

## Addis Ababa Specifics

Addis Ababa is a city administration (not a region) with sub-city zones and woreda-level subdivisions. It has the highest concentration of location nodes due to its economic significance.

## Usage

Listings and user profiles reference a `location_id` from this hierarchy. The location can be at any level (region for general listings, kebele for precise location listings).

The location is displayed using the user's language preference (Amharic or English).
