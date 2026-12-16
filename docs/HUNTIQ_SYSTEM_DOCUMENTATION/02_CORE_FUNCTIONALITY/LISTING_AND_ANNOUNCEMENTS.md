# Listing and Announcement Management
> Complete listing lifecycle. Source-verified. 2026-12-10.

---

## Listing Types

| Type | Use Case | Classification Systems |
|------|---------|----------------------|
| `sale` | Physical or digital goods for sale | SYS_PROD |
| `rent` | Properties, vehicles, equipment for rent | SYS_PRM |
| `announce` | Services, jobs, gigs, tenders, health | SYS_SRV, SYS_EMP, SYS_GIG, SYS_MED, SYS_OPP |

All 3 types use the same `products` table.

---

## Product Lifecycle

```
DRAFT (not in DB)
  ↓ POST /api/seller/products/new
PENDING     ← awaiting admin review
  ↓ PUT /admin/products/:id/review (approve | reject)
APPROVED    ← visible to buyers
  ↓ listing_duration_days passes
EXPIRED     ← expiry_job runs hourly
  ↓ user pays reupload fee
APPROVED (again)
```

Also: `sold` (admin or seller marks sold), `rejected` (admin rejects with notes)

---

## Product Status Enum

`pending` | `approved` | `rejected` | `expired` | `sold`

---

## Product Condition Enum

`new` | `like_new` | `good` | `fair` | `poor`  
Only applicable to sale listings (announce/services don't use condition).

---

## Product Creation Requirements

**File:** `internal/service/product_service.go` → `CreateForSeller()`

| Requirement | Rule | Source |
|-------------|------|--------|
| Title | Required, max 200 chars | `DefaultMaxTitleLength` |
| Description | Required, max 5000 chars | `DefaultMaxDescriptionLength` |
| Price | > 0 for sale/rent | validation |
| Images | Min 2, max by tier | `maxImagesForTier()` |
| Location | Region required (or location_hierarchy_id) | business rule |
| Category | Required (category_hierarchy_id) | business rule |
| Listing type | sale / rent / announce | enum |
| Fee payment | Required before approval | fee_paid flag |
| Prohibited content | Scanned before saving | `checkProhibitedContent()` |

---

## Rental-Specific Fields

| Field | Purpose |
|-------|---------|
| `rental_price` | Price per unit |
| `rental_duration_value` + `rental_duration_unit` | Pricing period (hour/day/week/month/year) |
| `deposit_amount` | Required deposit |
| `available_from` / `available_until` | Availability window |
| `is_currently_rented` | Occupancy flag |
| `current_tenant_id` | FK to renting user |
| `rented_until` | Rental end date |
| `rental_min_duration_months` / `rental_max_duration_months` | Duration constraints |
| `rental_terms` | Free-text rental conditions |

---

## Multi-Category Assignment

**Table:** `product_secondary_categories`  
A listing can appear in its primary category AND additional secondary categories.

---

## Product Attributes

**Tables:** `attribute_definitions`, `product_attributes`, `category_attributes`

Each category can define required or optional attributes (e.g. Vehicle Year, Engine Size, Bedroom Count).  
Values stored as `products.attributes` JSONB and in `product_attributes` table.

---

## Image Management

| Tier | Max Images |
|------|-----------|
| normal | 2 |
| gold | 7 |
| premium | 20 |
| ultra | 35 |
| Minimum | 2 |
| Max file size | 20 MB (config) |

Images stored in: `product_images` table (order preserved) + `UPLOAD_DIR` filesystem.

Access tier: If `products.access_tier` = "gold", only gold+ buyers see images.

---

## Access Tier (Image Blur)

```
products.access_tier = "normal" | "gold" | "premium"
buyers.buyer_tier    compared to access_tier
If buyer_tier < access_tier → images blurred in frontend
```

**Fee service:** `TierAllowed(buyerTier, requiredTier)` checks tier rank.

---

## Product Variants

**Table:** `product_variants`  
**Field:** `products.variant_id` (UUID)  
Tracks variant relationships across listings.

---

## Canonical Entity Cross-Discovery

**Table:** `canonical_entities`, `entity_relationships`  
When a product has `canonical_entity_id`, users can discover it across all categories it appears in.

Example: A "drill" appears in Construction, Electronics, and Industrial categories — same canonical entity.

---

## Publisher Role Field

`products.publisher_role` — identifies whether posted by seller, landlord, service_provider, or advertiser.

---

## Brokerage Disclosure

`products.brokerage_disclosure_agreed` = bool  
Sellers must agree to broker commission disclosure before listing is finalized.

---

## Listing Deletion and Reupload

When a listing is force-deleted (non-payment):
- `users.deleted_listings_count++`
- `users.reupload_payment_required = true`
- Seller must pay `listing_fee_etb` (50 ETB) to re-publish
- Credits tracked via `users.paid_upload_credits`

---

## Admin Listing Management

| Endpoint | Permission | Action |
|----------|-----------|--------|
| `GET /admin/products/pending` | pending | Review queue |
| `PUT /admin/products/:id/review` | pending | Approve/reject with notes |
| `DELETE /admin/products/:id` | products | Delete listing |
| `GET /admin/products` | products | All listings |

---

## Background Worker: Expiry

`internal/worker/expiry_job.go` — runs every 1 hour  
Sets `status = expired` where `expires_at < NOW()` and `status IN (pending, approved)`
