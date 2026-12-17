# Browse Experience

**Document ID:** 03/07/BROWSE_EXPERIENCE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Browse Entry Points

HUNTIQ provides multiple browse entry points on the frontend:

- **Home page:** Featured categories, recently published listings, prominent classification system selection
- **Find page** (`frontend/src/app/find/page.tsx`): General discovery with text search and location filter
- **List page** (`frontend/src/app/list/page.tsx`): Listings grid with filtering sidebar
- **Rent page** (`frontend/src/app/rent/page.tsx`): Rental-specific browse with property filters
- **Category browse:** Category selection via tree component (`frontend/src/components/category/CategoryTreeSelector.tsx`)

## Listing Card Display

Each listing is displayed as a card in grid or list view with:
- Primary image (first image in the listing's image set)
- Title
- Price (or "Negotiable" if applicable)
- Location (zone/woreda level)
- Published date (relative: "2 days ago")
- Membership tier badge (gold/premium/ultra indicators)
- Category name

Clicking a card opens the listing detail page with full information.

## Browse Navigation

**Category breadcrumbs** (`frontend/src/components/category/CategoryBreadcrumbs.tsx`) show the current category path and allow navigating up to parent categories.

**Pagination:** Browse results are paginated (20 listings per page default). Page navigation is at the bottom of the results.

**Infinite scroll vs. pagination:** Currently uses traditional pagination. Infinite scroll is a potential UX enhancement for mobile.

## Browse Filters (Sidebar)

The listing list page shows a filter sidebar:
- Classification system selector (SYS_PROD, SYS_SRV, etc.)
- Category tree selector
- Location hierarchy selector
- Price range (min/max)
- Listing type (sell, rent, announce, etc.)
- Condition (new/used/refurbished — SYS_PROD only)
- Seller tier filter

Filters are applied in real time (or on "Apply Filters" button click on mobile).

## Featured Placements

Listings with active featured/banner placements are shown above organic results with a "Featured" label. These are managed through the banner handler (`backend/internal/handler/banner_handler.go`).

## Mobile Browse

The browse experience is designed mobile-first. The filter sidebar collapses to a "Filter" button on mobile, expanding to a bottom sheet or modal when tapped.

## Browse Performance

Category and location trees are served from cache for fast filter UI rendering. The listing grid query is paginated and uses indexed columns for performance. See `SEARCH_PERFORMANCE.md`.
