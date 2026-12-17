# Region, Zone, Woreda, Kebele

**Document ID:** 03/05/REGION_ZONE_WOREDA_KEBELE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Ethiopia's Administrative Structure

Ethiopia uses a 4-level administrative hierarchy. HUNTIQ maps its location nodes to this structure.

## Level 1: Regions and City Administrations

Ethiopia has 11 regional states and 2 city administrations (which have equivalent status to regions):

**Regions:**
1. Tigray
2. Afar
3. Amhara
4. Oromia
5. Somali
6. Benishangul-Gumuz
7. SNNPR (Southern Nations, Nationalities, and Peoples' Region)
8. Gambella
9. Harari
10. Sidama (separated from SNNPR in 2020)
11. South West Ethiopia (separated from SNNPR in 2021)

**City Administrations:**
- Addis Ababa
- Dire Dawa

All 13 of these appear as Level 1 nodes in HUNTIQ's location database.

## Level 2: Zones

Zones are administrative subdivisions of regions. Major commercial zones include:
- **Addis Ababa:** Sub-cities (Kirkos, Bole, Yeka, etc.) treated as zones
- **Oromia:** East Hararghe, West Hararghe, Jimma, etc.
- **Amhara:** North Gondar, South Wollo, etc.

## Level 3: Woredas

Woredas are the primary unit of local government. Major woredas in urban areas are well-represented in the 417-node dataset. Rural woredas in less commercially active areas may be represented at the zone level only.

## Level 4: Kebeles

Kebeles are the smallest administrative units. HUNTIQ includes kebele-level nodes primarily for Addis Ababa sub-cities and other major urban centers, where location precision matters for local marketplace transactions.

## Naming Conventions

Location names are provided in:
- **English:** Romanized spellings (varying transliteration standards exist for Ethiopian placenames)
- **Amharic:** Ethiopic script names
- **Oromo:** Where the location is predominantly Oromo-speaking (Oromia region)
- **Tigrinya:** Where applicable (Tigray region)

The admin can update location names through the hierarchy sub-role interface.

## Bounding Box Coverage

Each node has a bounding box (`bbox_min_lat/lon`, `bbox_max_lat/lon`) that defines the geographic extent of that administrative unit. These bounding boxes are used for:
- Reverse geocoding (determining which node a GPS coordinate falls within)
- Location-based search (finding listings whose location falls within a geographic range)
- Map display (centering and zooming to a location)
