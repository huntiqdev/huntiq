-- Migration 061: Support Three Pillars (Sell, Rent, Announce) and Flexible Pricing
-- Huntiq Enterprise Architecture Upgrade

DO $$
BEGIN
    -- 1. Ensure 'announce' value is present in listing_type enum
    BEGIN
        ALTER TYPE listing_type ADD VALUE IF NOT EXISTS 'announce';
    EXCEPTION WHEN duplicate_object THEN
        NULL;
    END;
END $$;

-- 2. Update check_rental_fields to accommodate announcements
ALTER TABLE products DROP CONSTRAINT IF EXISTS check_rental_fields;
ALTER TABLE products ADD CONSTRAINT check_rental_fields CHECK (
    (listing_type = 'sale'::listing_type AND rental_price IS NULL AND rental_duration_value IS NULL) OR
    (listing_type = 'rent'::listing_type AND rental_price IS NOT NULL AND rental_duration_value IS NOT NULL) OR
    (listing_type = 'announce'::listing_type)
);

-- 3. Make price nullable for announcements / non-monetary public notices
ALTER TABLE products ALTER COLUMN price DROP NOT NULL;
ALTER TABLE products DROP CONSTRAINT IF EXISTS products_price_check;
ALTER TABLE products ADD CONSTRAINT products_price_check CHECK (
    price IS NULL OR (price > 0 AND price <= 999999999.99)
);

-- 4. Create index on listing_type for fast 3-pillar filtering
CREATE INDEX IF NOT EXISTS idx_products_listing_type_announce ON products (listing_type) WHERE listing_type = 'announce';
