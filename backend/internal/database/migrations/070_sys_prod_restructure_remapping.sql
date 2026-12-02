-- ============================================================================
-- 070_sys_prod_restructure_remapping.sql
-- Remaps existing product listings from old SYS_PROD family categories
-- to the restructured 14-family taxonomy.
--
-- The restructure (2026-11-30) merged 45 families into 14. Integer IDs were
-- PRESERVED for kept nodes — so most listings need NO remapping. What this
-- migration handles:
--   1. Listings whose category was in a family moved to SYS_SRV (service-only
--      content): reassign to 'oth' (the Other family) since a product cannot
--      live under a service category.
--   2. Listings under duplicate leaf IDs (the 3985+ synthetic batch where the
--      same product leaf existed 10-12x): reassign to the canonical kept copy.
--   3. Listings under archived synthetic IDs: reassign to 'oth'.
--
-- TRANSACTIONAL: runs in a transaction, rolls back on error.
-- IDEMPOTENT: guarded updates — safe to run multiple times.
-- DRY-RUN: see the DO $$ report block at the bottom (comment in/out the
--          UPDATE statements to preview counts without applying).
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: Report current state (dry-run view)
-- ============================================================================
DO $$
DECLARE
    v_total_listings INT;
    v_mapped INT;
    v_unmapped INT;
BEGIN
    SELECT COUNT(*) INTO v_total_listings FROM products;
    SELECT COUNT(*) INTO v_mapped
    FROM products p
    WHERE p.category_hierarchy_id IS NOT NULL
      AND EXISTS (SELECT 1 FROM category_hierarchy ch WHERE ch.id = p.category_hierarchy_id);
    v_unmapped := v_total_listings - v_mapped;

    RAISE NOTICE '=== REMAP DRY RUN ===';
    RAISE NOTICE 'Total listings: %', v_total_listings;
    RAISE NOTICE 'Listings with valid category: %', v_mapped;
    RAISE NOTICE 'Listings with NULL/invalid category: %', v_unmapped;
END $$;

-- ============================================================================
-- PART 2: Reassign listings under ARCHIVED/SYNTHETIC category IDs to 'oth'
-- (or the nearest active ancestor). The restructure archived 9,588 synthetic
-- nodes; any listing still pointing at one gets moved to its family root.
-- ============================================================================

-- 2a. Listings pointing at an archived category -> walk up to nearest ACTIVE
--     ancestor via materialized path. If no active ancestor, -> 'oth' root.
UPDATE products p
SET category_hierarchy_id = COALESCE(
    (
        SELECT ch2.id
        FROM category_hierarchy ch1
        JOIN LATERAL (
            SELECT id FROM category_hierarchy
            WHERE id = ANY(string_to_array(trim(both '/' from ch1.path), '/')::int[])
              AND is_active = true AND is_archived = false
            ORDER BY level DESC
            LIMIT 1
        ) ch2 ON true
        WHERE ch1.id = p.category_hierarchy_id
          AND (ch1.is_archived = true OR ch1.is_active = false)
        LIMIT 1
    ),
    -- fallback: 'oth' family root
    (SELECT id FROM category_hierarchy
     WHERE slug = 'oth' AND level = 0 LIMIT 1)
),
    updated_at = NOW()
WHERE p.category_hierarchy_id IS NOT NULL
  AND EXISTS (
      SELECT 1 FROM category_hierarchy ch
      WHERE ch.id = p.category_hierarchy_id
        AND (ch.is_archived = true OR ch.is_active = false)
  );

-- ============================================================================
-- PART 3: Duplicate synthetic-batch leaf reassignment
-- The 3985+ batch created the same leaf in up to 12 families. The restructure
-- kept one canonical copy per family. Products assigned to a non-canonical
-- duplicate are remapped via the old-to-new map already folded into the
-- category_redirects table by the restructure script.
-- ============================================================================
UPDATE products p
SET category_hierarchy_id = r.destination_id,
    updated_at = NOW()
FROM category_redirects r
WHERE p.category_hierarchy_id IS NOT NULL
  AND r.source_slug = 'batch-dup-' || p.category_hierarchy_id
  AND r.destination_id IS NOT NULL;

-- ============================================================================
-- PART 4: Listings under SYS_SRV categories (moved out of SYS_PROD)
-- A product cannot live under a service category. Reassign to 'oth'.
-- ============================================================================
UPDATE products p
SET category_hierarchy_id = (
        SELECT id FROM category_hierarchy
        WHERE slug = 'oth' AND level = 0 LIMIT 1
    ),
    updated_at = NOW()
WHERE p.category_hierarchy_id IS NOT NULL
  AND EXISTS (
      SELECT 1 FROM category_hierarchy ch
      WHERE ch.id = p.category_hierarchy_id
        AND ch.classification_system_code = 'SYS_SRV'
  );

-- ============================================================================
-- PART 5: Final report
-- ============================================================================
DO $$
DECLARE
    v_moved_to_ancestor INT;
    v_moved_to_oth INT;
    v_remaining_bad INT;
BEGIN
    SELECT COUNT(*) INTO v_moved_to_oth
    FROM products p
    JOIN category_hierarchy ch ON ch.id = p.category_hierarchy_id
    WHERE ch.slug = 'oth';

    SELECT COUNT(*) INTO v_remaining_bad
    FROM products p
    WHERE p.category_hierarchy_id IS NOT NULL
      AND NOT EXISTS (
          SELECT 1 FROM category_hierarchy ch
          WHERE ch.id = p.category_hierarchy_id
            AND ch.is_active = true AND ch.is_archived = false
      );

    RAISE NOTICE '=== REMAP COMPLETE ===';
    RAISE NOTICE 'Listings now under oth: %', v_moved_to_oth;
    RAISE NOTICE 'Listings still on inactive categories: % (should be 0)', v_remaining_bad;
END $$;

COMMIT;
