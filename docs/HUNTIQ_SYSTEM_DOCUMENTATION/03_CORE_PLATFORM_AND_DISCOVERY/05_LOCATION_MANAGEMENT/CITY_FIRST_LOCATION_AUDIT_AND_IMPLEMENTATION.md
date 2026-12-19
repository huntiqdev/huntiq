# City-First Location Audit and Implementation Status

**Source:** backend/frontend repository source, migrations, checked-in master data, and existing tests; no production PostgreSQL access.  
**Review date:** 2026-12-17  
**Scope:** Repository source, migrations, checked-in master data, frontend location workflows and listing create/search path. No production PostgreSQL was queried; checked-in seed content is not proof of deployed data.  
**Status:** Historical implementation snapshot; current source state is summarized below. Deployment, migration, and runtime verification remain unverified.

> **Current-state addendum — 2026-12-19:** This report records a 2026-12-17 source review and is not a current deployment checklist. The city-search endpoint, localized city-first selector, canonical location validation, hierarchy-only listing support, and coordinate-pair validation remain present in the current source. The repository contains migrations through 077, but no live migration ledger was inspected; statements below that say migration 068 "has not been applied" are therefore historical and do not establish current database state. Current source contains no `admin_hierarchy` handler, service, repository, model, or registered route. Virtual city-based staff assignment is not implemented. The [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md) and [final audit](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/FINAL_COMPLETENESS_REPORT.md) govern current status.

## Existing architecture found

- `location_hierarchy` is the canonical multilingual tree: stable integer IDs, parent/path, English/Amharic/Afan Oromo/Tigrinya names, aliases, activation/deprecation fields, centroids and optional bounding boxes. It has trigram name indexes, a recursive descendant function and a canonical master-data seed. The code uses it for hierarchy search/tree/reverse-geocoding.
- A separate legacy `locations` table stores denormalized region/zone/subcity/woreda text. Legacy dropdown and location ID resolution still depend on this table. It is not automatically reconciled with `location_hierarchy`.
- Products already have nullable `location_hierarchy_id` and `location_id` fields. The IDs are independently nullable; the hierarchy FK points to the canonical hierarchy while the legacy FK points to `locations`.
- Search already filters hierarchy-selected nodes and descendants using `location_hierarchy_id`. Public product responses redact exact coordinates and precise locality fields.
- The current `LocationSelector` existed across discovery, filters and product listing, but led with legacy region/cascade fields; its hierarchy search mapped city names into the `region` field. Product create still required legacy region/location resolution even when a hierarchy ID was supplied.

## Implemented in source

1. Added `GET /api/locations/cities?q=&lang=&limit=`. It searches only active, non-deprecated canonical `city` nodes, across all four display languages, aliases and fuzzy matching; empty query returns a bounded set from the database, not a hardcoded list.
2. Added `LocationService.SearchCities` and `LocationHierarchyRepo.SearchCities`; no second city table or frontend city catalogue was created.
3. Updated the reusable `LocationSelector` with a city-first, localized, debounced autocomplete and database-backed suggested cities. Selecting a city emits its canonical `location_hierarchy_id`. Neighborhood/locality text and coordinates remain optional. Existing legacy fields remain as optional compatibility detail.
4. Product create accepts a canonical hierarchy ID as a location without needing the legacy `locations` row. It validates that the node exists, is active/not deprecated and is a supported administrative location. Legacy clients still use the existing resolver.
5. Product update validates changed hierarchy IDs. Product detail/list query now derives the city name from canonical ancestors when the legacy join is absent, so hierarchy-only listings retain a useful public city label.
6. Backend product validation requires latitude and longitude together and range-checks both. Migration `068_location_coordinate_integrity.sql` adds the corresponding `NOT VALID` constraint to protect future writes while leaving legacy data unvalidated pending inventory and repair.
7. Added a unit test for coordinate-pair and range validation.
8. The city labels/search/empty/suggestion/locality strings were added to all four UI locales.

## Not implemented or not verified

- **Live data:** no database was queried. The checked-in location JSON and docs describe seed content, not current production records. City suggestion results depend on active city nodes being present in deployed `location_hierarchy`.
- **Migration:** `068_location_coordinate_integrity.sql` is present in the repository. Its target-database application state is unverified. Existing coordinate-pair violations were not measured; constraint validation/backfill remains unverified.
- **Multiple-city coverage, nationwide, remote/hybrid, service-area rules:** the product model still represents one primary hierarchy location. A normalized many-city/coverage model and type-specific policy are not implemented.
- **Profile city and organization headquarters/branches:** no account-level city selector was integrated; profile and offering locations remain distinct in product design but a user-profile location field was not added.
- **Geographic coordinates:** current manual/GPS coordinate UI remains; city-bounds plausibility, map marker interaction and offering-specific exact-coordinate privacy policies were not added. No PostGIS dependency/extension was introduced.
- **Administrative city scope:** existing admin mechanisms include department permissions and legacy national/region scopes, but no virtual city assignment is applied in moderation/operations queries. No inactive/temporary city assignment or city-based dashboard metrics were implemented. Adding a city-scope table without enforcing it in every relevant data query would be unsafe, so it is deferred to a separate authorization design and migration stage.
- **Location proposals/approval:** city editing remains behind existing `locations` permission; no proposal/approval workflow or localization change history was added.
- **Broader administration:** this stage did not rewrite role or permission systems, tasks, approvals, notifications or dashboards. Existing code mixes enterprise roles/permissions with an older UUID-based region hierarchy; no claim is made that the legacy hierarchy enforces resource-level geographic access.
- **External services:** LinkedIn profile URLs/social links exist; an authentication OAuth integration was not established in this audit. No map/geocoding provider or PostGIS infrastructure was added.

## Admin architecture evidence and concerns

- `/api/admin` is gated by `RequireAuth` plus admin role; most resources then have permission middleware. Location hierarchy writes require the `locations` permission.
- Admin roles and per-user permission rows exist; current admin scope uses the supported user scope/permission paths. The older UUID-based `admin_hierarchy` / `admin_regions` implementation described in the 2026-12-17 review has been removed from the current source tree, while historical migration artifacts may remain.
- Current route inspection found no admin-hierarchy API endpoints. Permission checks do not imply city-level resource scoping, and no virtual city assignment is applied across moderation/operations queries.
- Migration 044 contains historical workstation facility seed strings naming locations outside Addis Ababa. They are static metadata, not evidence that HUNTIQ operates physical offices there; the stated operating decision for this product remains one central physical office in Addis Ababa.

## Safe staged next steps

1. Inspect the target database migration ledger before rollout. Apply the reviewed migration sequence in staging, including 067/068 where not already applied. Inventory hierarchy city rows and existing partial-coordinate products; repair or quarantine bad data before validating the pair constraint.
2. Run Go tests and frontend typecheck/lint; perform PostgreSQL integration tests for active-city validation, hierarchy-only product create/update, city search, city/descendant filtering, inactive/deprecated node rejection, legacy fallback and public location redaction.
3. Browser-test the shared selector in home discovery, product filters and all sale/rent/announcement form branches in EN/AM/OR/TI, including low-bandwidth/error/keyboard/mobile behavior.
4. Decide and model separate offering location policies for multi-city services, national/online opportunities and physical asset listings. Do not overload one city ID or expose coordinates to represent service coverage.
5. Design virtual city assignments with department permission + scope checks in backend query services. Identify every moderation, verification, support and analytics query first; write denial tests before UI.
6. Add city proposal and location correction approval/audit only after assigning authoritative owners and supporting safe historical references.
7. Record database query latency and workload with representative scale before adding spatial indexes/extensions. Do not add PostGIS until true radius/bounds workload warrants it.

## Verification declaration

Source changes and tests were added in this workspace; no test command or migration was executed during this audit. UI/API/database integration, production readiness, national-data completeness, admin city-scope enforcement, performance and deployment are **not verified**.
