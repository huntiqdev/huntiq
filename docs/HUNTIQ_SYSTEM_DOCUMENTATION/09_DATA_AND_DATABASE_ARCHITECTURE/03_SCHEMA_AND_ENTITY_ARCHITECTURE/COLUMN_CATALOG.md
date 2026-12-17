# Column Catalog

**Source:** `backend/internal/database/migrations/027_products.sql`, `backend/internal/database/migrations/036_users.sql`

## Products Table (Core Columns)

The `products` table is HUNTIQ's most central table. Its key columns:

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL | PK |
| `seller_id` | INT | FK → users(id) |
| `category_id` | INT | FK → category_hierarchy(id) |
| `location_id` | INT | FK → location_hierarchy(id) |
| `title` | VARCHAR | Required; searchable via tsvector |
| `description` | TEXT | Optional; included in full-text index |
| `price` | NUMERIC | In ETB; CHECK >= 0 |
| `condition` | product_condition ENUM | new, like_new, good, fair, poor |
| `listing_type` | listing_type ENUM | sale or rent |
| `status` | product_status ENUM | pending, approved, rejected, expired, sold |
| `view_count` | INT | Incrementing view counter |
| `is_negotiable` | BOOLEAN | Price negotiable flag |
| `is_available` | BOOLEAN | Current availability |
| `rental_price` | NUMERIC | Price per rental unit (NULL for sale) |
| `rental_duration_unit` | rental_duration_unit ENUM | For rentals: hour, day, week, month, year |
| `canonical_entity_id` | INT | FK → canonical entity (migration 055) |
| `created_at` | TIMESTAMPTZ | Auto-set |
| `updated_at` | TIMESTAMPTZ | Auto-updated via trigger |

## Users Table (Core Columns)

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL | PK |
| `phone` | VARCHAR | Primary identifier; unique per role |
| `email` | VARCHAR | Optional; unique where set |
| `password_hash` | VARCHAR | bcrypt hash |
| `role` | VARCHAR | 'seller', 'buyer', 'admin' |
| `first_name` | VARCHAR | Optional |
| `last_name` | VARCHAR | Optional |
| `display_name` | VARCHAR | Customizable display name |
| `seller_tier` | seller_tier ENUM | normal, gold, premium |
| `buyer_tier` | buyer_tier ENUM | normal, gold, premium |
| `is_active` | BOOLEAN | Account active status |
| `is_verified` | BOOLEAN | Identity/KYC verification status |
| `national_id_verified` | BOOLEAN | Fayda eKYC verification status |
| `created_at` | TIMESTAMPTZ | Auto-set |
| `updated_at` | TIMESTAMPTZ | Auto-updated |

## Category Hierarchy Table (Core Columns)

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL | PK |
| `parent_id` | INT | FK → self (NULL = root) |
| `name_en` | VARCHAR | English name |
| `name_am` | VARCHAR | Amharic name |
| `name_ti` | VARCHAR | Tigrinya name |
| `name_or` | VARCHAR | Afaan Oromo name |
| `slug` | VARCHAR | URL-safe identifier; unique |
| `icon` | VARCHAR | Emoji or icon identifier |
| `level` | INT | Tree depth (0 = root) |
| `is_active` | BOOLEAN | Whether visible to users |
| `display_order` | INT | Sort order among siblings |
| `meta_keywords` | TEXT | SEO keywords |

## Location Hierarchy Table (Core Columns)

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL | PK |
| `parent_id` | INT | FK → self |
| `name` | VARCHAR | Location name |
| `slug` | VARCHAR | URL-safe identifier |
| `type` | VARCHAR | region, zone, woreda, subcity, kebele |
| `level` | INT | Hierarchy depth |
| `latitude` | NUMERIC | Optional GPS coordinate |
| `longitude` | NUMERIC | Optional GPS coordinate |
| `is_active` | BOOLEAN | Active status |
