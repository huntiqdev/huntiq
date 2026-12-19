-- ============================================================================
-- 048b_three_pillars_enum_usage.sql
-- PostgreSQL forbids using a newly added enum value inside the transaction
-- that added it, so every statement that references listing_type='announce'
-- runs here in its own migration transaction after 048 added the value.
-- ============================================================================

ALTER TABLE products DROP CONSTRAINT IF EXISTS check_rental_fields;
ALTER TABLE products ADD CONSTRAINT check_rental_fields CHECK (
    (listing_type = 'sale'::listing_type AND rental_price IS NULL AND rental_duration_value IS NULL) OR
    (listing_type = 'rent'::listing_type AND rental_price IS NOT NULL AND rental_duration_value IS NOT NULL) OR
    (listing_type = 'announce'::listing_type)
);

-- Announcements are non-monetary public notices: price must be nullable.
ALTER TABLE products ALTER COLUMN price DROP NOT NULL;
ALTER TABLE products DROP CONSTRAINT IF EXISTS products_price_check;
ALTER TABLE products ADD CONSTRAINT products_price_check CHECK (
    price IS NULL OR (price > 0 AND price <= 999999999.99)
);

CREATE INDEX IF NOT EXISTS idx_products_listing_type_announce ON products (listing_type) WHERE listing_type = 'announce';
