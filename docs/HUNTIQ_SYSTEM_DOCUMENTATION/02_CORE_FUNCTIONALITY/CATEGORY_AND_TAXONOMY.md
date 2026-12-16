# Category and Taxonomy Architecture
> Source-verified. 2026-12-10.

---

## Scale

| Metric | Value |
|--------|-------|
| Total canonical categories | 20,528 |
| Classification systems | 7 |
| Location nodes | 417 |
| DB table | `category_hierarchy` |
| Source JSON | `backend/internal/database/loccatdata/categories/classification-systems/` |

---

## 7 Classification Systems

**File:** `frontend/src/lib/classificationSystems.ts`

| Code | Icon | Description | Listing Type |
|------|------|-------------|-------------|
| `SYS_PROD` | 🛍 | Products & Merchandise | sale |
| `SYS_SRV` | 🛠 | Professional & Local Services | announce |
| `SYS_PRM` | 🏠 | Property & Real Estate | rent/sale |
| `SYS_EMP` | 💼 | Jobs & Workforce | announce |
| `SYS_GIG` | ⚡ | Freelance & Digital Gigs | announce |
| `SYS_MED` | 🏥 | Healthcare & Medical | announce |
| `SYS_OPP` | 📑 | Tenders & Business Opportunities | announce |

---

## SYS_PROD — 14 Product Families

Restructured from 45 families to 14 (migration 056):  
`veh` (vehicles) · `elc` (electronics) · `hom` (home) · `fsh` (fashion) · `bty` (beauty) · `fod` (food) · `agr` (agriculture) · `cns` (construction) · `mch` (machinery) · `mat` (materials) · `ofc` (office) · `spt` (sports) · `cul` (culture) · `oth` (other)

---

## Category Hierarchy Structure

**Table:** `category_hierarchy`

| Field | Purpose |
|-------|---------|
| `id` | Unique integer (stable across DB reseeds) |
| `parent_id` | FK → self (NULL for root) |
| `classification_system_code` | SYS_PROD etc. |
| `slug` | URL-safe identifier |
| `name_en/am/om/ti` | 4-language names |
| `level` | Depth from root (0 = root) |
| `path` | `/1/9/1425/` materialized path |
| `is_leaf` | No children |
| `is_active` | Visible to users |
| `is_archived` | Soft-deleted |
| `icon` | Lucide icon name or emoji |
| `display_order` | Sort order |
| `review_reasons` | text[] for content review |

---

## JSON File Format (Nested Tree)

```json
{
  "classification_system": "SYS_PROD",
  "categories": [
    {
      "id": 1,
      "slug": "electronics",
      "names": {"en": "Electronics", "am": "...", "om": "...", "ti": "..."},
      "children": [
        {
          "id": 9,
          "slug": "mobile-phones",
          "names": {"en": "Phones", ...},
          "children": [...]
        }
      ]
    }
  ]
}
```

The seed loader (`flattenCategoryDoc`) derives `parent_id`, `path`, `level`, `is_leaf`, and `classification_system_code` from tree position — not stored in JSON.

---

## Canonical Entities

**Table:** `canonical_entities`  
**Table:** `entity_relationships`  
**Table:** `entity_aliases`

A canonical entity is a real-world thing (e.g. "DeWalt Drill") that exists across multiple categories. Linking a product to a canonical entity enables cross-category discovery.

`entity_aliases` stores multilingual synonyms with language, alias_type, and confidence_score.

---

## Category Search

**Endpoint:** `GET /api/categories/search?q=...&lang=...&limit=...`

Returns: id, slug, name_en/am/om/ti, classification_system_code, hierarchy, breadcrumbs, is_leaf, score

Also: `GET /api/classification/search` — cross-system universal search

---

## Category Aliases

**Table:** `category_aliases`  
Per-category search aliases for fuzzy matching and multilingual search.

---

## Category Redirects

**Table:** `category_redirects`  
When categories are merged or renamed, old slugs redirect to new ones.

---

## Classification Schemes API

| Endpoint | Purpose |
|----------|---------|
| `GET /api/classification/schemes` | List all 7 systems |
| `GET /api/classification/schemes/:code/tree` | Full tree of one system |
| `GET /api/classification/classify` | Classify a text query into category |
| `GET /api/classification/concepts` | Canonical entities list |
| `GET /api/classification/concepts/:id/relationships` | Cross-category entity links |

---

## Frontend Category Bar

**File:** `frontend/src/lib/taxonomy.ts` → `PUBLIC_CATEGORY_SLUGS`

35 curated root slugs shown as chips on the browse page.  
Rules: consumer-relevant only, no duplicates, logical demand-based order.  
To add/remove a chip: edit this array — no other file needs to change.

---

## Admin Category Management

| Endpoint | Permission |
|----------|-----------|
| `GET /admin/categories` | categories |
| `POST /admin/categories` | categories |
| `PUT /admin/categories/:id` | categories |
| `DELETE /admin/categories/:id` | categories |
| `POST /admin/categories/:id/aliases` | categories |
| `GET /admin/categories/popularity` | category_trends |
| `GET /admin/classification/audit-logs` | categories |
| `GET /admin/classification/impact-analysis` | categories |
