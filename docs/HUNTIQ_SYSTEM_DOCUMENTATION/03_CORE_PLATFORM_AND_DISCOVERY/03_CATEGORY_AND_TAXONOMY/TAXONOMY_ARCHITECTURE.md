# Taxonomy Architecture

**Document ID:** 03/03/TAXONOMY_ARCHITECTURE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Overview

HUNTIQ's taxonomy is a hierarchical classification system comprising 20,528 canonical categories organized under 7 top-level classification systems. It is the backbone of listing categorization, search relevance, and commission calculation.

## Taxonomy Structure

```
Root
├── SYS_PROD (Physical Products)
│   ├── Electronics
│   │   ├── Smartphones
│   │   │   ├── Android Phones
│   │   │   └── iPhones
│   │   ├── Laptops & Computers
│   │   └── ...
│   ├── Vehicles
│   │   ├── Cars
│   │   └── Motorcycles
│   └── ... (many more branches)
├── SYS_SRV (Services)
│   ├── Professional Services
│   │   ├── Legal
│   │   └── Accounting
│   └── ...
├── SYS_EMP (Employment)
│   ├── Technology & IT
│   ├── Healthcare
│   └── ...
├── SYS_GIG (Gig/Freelance)
│   ├── Design & Creative
│   ├── Writing & Translation
│   └── ...
├── SYS_MED (Media/Digital Goods)
│   ├── Educational Content
│   └── ...
├── SYS_OPP (Opportunities)
│   ├── Investment Opportunities
│   ├── Tenders & Bids
│   └── ...
└── SYS_PRM (Promotions/Announcements)
    ├── Community Notices
    └── ...
```

## Tree Properties

- **Maximum depth:** Typically 4–6 levels from system root to leaf node
- **Leaf categories:** Only leaf nodes can be assigned to listings (no listing in an intermediate category)
- **Branching factor:** Varies by system; SYS_PROD has the most sub-categories (physical goods diversity)
- **Total nodes:** 20,528 canonical categories (leaf + intermediate)
- **Multilingual labels:** Each node has labels in en, am, or, ti

## Data Storage

The taxonomy is stored in the `categories` table (or equivalent) with:
- `id` — UUID
- `parent_id` — references parent category (NULL for system root)
- `system_code` — which of the 7 systems this belongs to
- `slug` — URL-safe identifier
- `depth` — depth from root (integer)
- `is_leaf` — boolean; only leaf nodes can receive listings
- `name_en`, `name_am`, `name_or`, `name_ti` — multilingual names
- `path` — materialized path string for efficient ancestor queries (e.g., `SYS_PROD/Electronics/Smartphones`)
- `is_active` — can be deactivated without deletion

## Seed and Maintenance

The taxonomy is seeded from `backend/internal/database/seed.go` using data files in `backend/internal/database/loccatdata/`. Updates are managed by admin users with the hierarchy sub-role.

Handlers: `backend/internal/handler/category_handler.go`  
Service: `backend/internal/service/category_hierarchy_service.go`  
Repository: `backend/internal/repository/category_hierarchy_repo.go`  
Frontend component: `frontend/src/components/category/CategoryTreeSelector.tsx`  
Frontend breadcrumbs: `frontend/src/components/category/CategoryBreadcrumbs.tsx`

## Taxonomy Structure Diagram

```mermaid
flowchart TD
  ROOT["Taxonomy root<br/>(7 classification systems)"]
  ROOT --> SP["SYS_PROD — physical products<br/>(families: electronics, vehicles, agriculture, …)"]
  ROOT --> SS["SYS_SRV — services<br/>(families incl. professional services)"]
  ROOT --> SE["SYS_EMP — employment"]
  ROOT --> SG["SYS_GIG — gigs"]
  ROOT --> SM["SYS_MED — health/medical"]
  ROOT --> SO["SYS_OPP — opportunities/tenders"]
  ROOT --> SR["SYS_PRM — premium/announcements"]
  SP --> F1["family → nested category children<br/>(JSON family files under categories/classification-systems/SYS_*/families)"]
  F1 --> LEAF["leaf categories<br/>(single-word names; slugs unique)"]
  LEAF --> CE["canonical entity linkage<br/>(cross-category discovery, migration 055)"]
  LEAF --> AL["aliases + 4-language names<br/>(name_en/am/ti/or; category_aliases)"]
```

Storage anchors preserved: family files live under `backend/internal/database/loccatdata/categories/classification-systems/SYS_*/families/` with per-system `system.json` and a shared `manifest.json`; seed loading supports both the current `SYS_*` folder names and full-word fallback names (`backend/internal/database/seed.go`).
