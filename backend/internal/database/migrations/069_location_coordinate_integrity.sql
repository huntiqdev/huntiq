-- Enforce complete coordinate pairs for new/updated listing rows.
-- NOT VALID preserves legacy rows pending an approved data audit; PostgreSQL still
-- enforces the check for inserts and updates after this migration is applied.
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'products_coordinate_pair_check'
          AND conrelid = 'products'::regclass
    ) THEN
        ALTER TABLE products
            ADD CONSTRAINT products_coordinate_pair_check
            CHECK ((latitude IS NULL) = (longitude IS NULL)) NOT VALID;
    END IF;
END $$;
