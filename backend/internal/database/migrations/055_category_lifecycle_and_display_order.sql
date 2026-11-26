-- ============================================================================
-- 099_deactivate_synthetic_specialized_categories.sql
-- PURPOSE: Deactivate all "Specialized & Custom" and "Specialty" synthetic
--          categories that were auto-generated and pollute the category tree.
--          These categories show as long, confusing names in the UI.
--
-- SAFE: Only deactivates (is_active = false). Does NOT delete any rows.
--       Existing listing references are preserved.
--       Reversible: set is_active = true to restore any category.
-- ============================================================================

BEGIN;

-- 1. Deactivate all "Specialized & Custom" synthetic categories
UPDATE category_hierarchy
SET
    is_active = false,
    is_archived = true,
    updated_at = NOW()
WHERE
    is_active = true
    AND (
        name_en ILIKE 'Specialized & Custom%'
        OR name_en ILIKE 'Specialized %'
        OR name_en ILIKE 'Specialty %'
        OR slug LIKE 'specialized-custom-%'
        OR slug LIKE 'specialized-%'
        OR slug = 'specialized-custom-miscellaneous'
    );

-- 2. Also deactivate categories with excessively long names (>60 chars) at root level (level=0)
--    These are old legacy synthetic roots from before the consolidation
UPDATE category_hierarchy
SET
    is_active = false,
    is_archived = true,
    updated_at = NOW()
WHERE
    is_active = true
    AND level = 0
    AND LENGTH(name_en) > 60;

-- 3. Report what was deactivated
DO $$
DECLARE
    deactivated_count INTEGER;
    remaining_active INTEGER;
    remaining_roots INTEGER;
BEGIN
    SELECT COUNT(*) INTO deactivated_count
    FROM category_hierarchy
    WHERE is_archived = true
      AND updated_at > NOW() - INTERVAL '10 seconds';

    SELECT COUNT(*) INTO remaining_active
    FROM category_hierarchy
    WHERE is_active = true;

    SELECT COUNT(*) INTO remaining_roots
    FROM category_hierarchy
    WHERE is_active = true AND level = 0;

    RAISE NOTICE 'Deactivated % synthetic categories', deactivated_count;
    RAISE NOTICE 'Remaining active categories: %', remaining_active;
    RAISE NOTICE 'Remaining active roots: %', remaining_roots;
END $$;

COMMIT;


-- 057_popular_root_categories_display_order.sql
-- Prioritize high-demand consumer and commercial marketplace categories first

UPDATE category_hierarchy SET display_order = 50 WHERE level = 0 AND slug IN (
    'aerospace-defence', 'banking-financial-services', 'freelance-gig-services', 
    'nonprofit-development-organizations', 'pharmaceuticals-drug-industry', 
    'telecommunications', 'tenders-business-opportunities', 'tobacco-regulated-substances'
);

UPDATE category_hierarchy SET display_order = 1 WHERE level = 0 AND slug IN ('electronics');
UPDATE category_hierarchy SET display_order = 2 WHERE level = 0 AND slug IN ('vehicles', 'transport-mobility');
UPDATE category_hierarchy SET display_order = 3 WHERE level = 0 AND slug IN ('property', 'property-real-estate');
UPDATE category_hierarchy SET display_order = 4 WHERE level = 0 AND slug IN ('business', 'construction-infrastructure');
UPDATE category_hierarchy SET display_order = 5 WHERE level = 0 AND slug IN ('agriculture');
UPDATE category_hierarchy SET display_order = 6 WHERE level = 0 AND slug IN ('clothing-apparel', 'fashion', 'footwear-leather');
UPDATE category_hierarchy SET display_order = 7 WHERE level = 0 AND slug IN ('home-appliances-kitchenware', 'furniture-furnishings', 'home');
UPDATE category_hierarchy SET display_order = 8 WHERE level = 0 AND slug IN ('computing-it');
UPDATE category_hierarchy SET display_order = 9 WHERE level = 0 AND slug IN ('food-beverage');
UPDATE category_hierarchy SET display_order = 10 WHERE level = 0 AND slug IN ('industrial-manufacturing');
