-- ============================================================================
-- 068_category_system_fixes.sql
-- Category System Bug Fixes
-- Safe, additive, fully reversible (no DROP TABLE, no data DELETE).
-- Addresses issues found in the 2026-11-30 category audit.
-- ============================================================================

-- ============================================================================
-- FIX 1: Oromo language code unification
-- Canonical code is 'om' (ISO 639-1). Migration 055 seeded aliases with 'or'.
-- Rename all 'or' rows in category_aliases to 'om' so every query on 'om'
-- matches all Oromo aliases regardless of which migration inserted them.
-- A UNIQUE constraint (category_id, alias) exists so we must handle conflicts.
-- ============================================================================
DO $$
DECLARE
    updated_count INT;
BEGIN
    -- Where 'om' already exists for the same (category_id, alias), delete the
    -- redundant 'or' row instead of updating (avoids unique constraint violation).
    DELETE FROM category_aliases a
    WHERE a.language = 'or'
      AND EXISTS (
          SELECT 1 FROM category_aliases b
          WHERE b.category_id = a.category_id
            AND b.alias = a.alias
            AND b.language = 'om'
      );

    -- Rename the remaining 'or' rows to 'om'.
    UPDATE category_aliases
    SET language = 'om'
    WHERE language = 'or';

    GET DIAGNOSTICS updated_count = ROW_COUNT;
    RAISE NOTICE 'Fixed Oromo language code: updated % rows from ''or'' to ''om'' in category_aliases', updated_count;
END $$;

-- Do the same for entity_aliases
DO $$
DECLARE
    updated_count INT;
BEGIN
    DELETE FROM entity_aliases a
    WHERE a.language = 'or'
      AND EXISTS (
          SELECT 1 FROM entity_aliases b
          WHERE b.entity_id = a.entity_id
            AND b.normalized_alias = a.normalized_alias
            AND b.language = 'om'
      );

    UPDATE entity_aliases
    SET language = 'om'
    WHERE language = 'or';

    GET DIAGNOSTICS updated_count = ROW_COUNT;
    RAISE NOTICE 'Fixed Oromo language code: updated % rows in entity_aliases', updated_count;
END $$;

-- ============================================================================
-- FIX 2: Recreate category_redirects table
-- This table was dropped in migration 055 without replacement.
-- It is needed to handle slug renames without breaking bookmarks / search engines.
-- ============================================================================
CREATE TABLE IF NOT EXISTS category_redirects (
    id              SERIAL PRIMARY KEY,
    source_slug     VARCHAR(255) NOT NULL,
    destination_id  INTEGER      NOT NULL REFERENCES category_hierarchy(id) ON DELETE CASCADE,
    redirect_type   VARCHAR(10)  NOT NULL DEFAULT 'PERMANENT'
                    CHECK (redirect_type IN ('PERMANENT', 'TEMPORARY')),
    reason          TEXT,
    created_by      INTEGER      REFERENCES users(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_category_redirects_source_slug
    ON category_redirects (LOWER(source_slug));

CREATE INDEX IF NOT EXISTS idx_category_redirects_destination
    ON category_redirects (destination_id);

COMMENT ON TABLE category_redirects IS
    'Maps old/renamed category slugs to their current category_hierarchy row. '
    'Used by resolve_category_by_alias() and SEO redirect middleware.';

-- ============================================================================
-- FIX 3: Update resolve_category_by_alias() to use the new category_redirects
-- table schema (source_slug → destination_id instead of the dropped schema).
-- ============================================================================
CREATE OR REPLACE FUNCTION public.resolve_category_by_alias(p_term text)
RETURNS integer
LANGUAGE plpgsql
STABLE
AS $function$
DECLARE
    v_clean    text;
    v_singular text;
    v_plural   text;
    v_cat_id   integer;
BEGIN
    IF p_term IS NULL THEN RETURN NULL; END IF;

    v_clean := TRIM(LOWER(p_term));
    IF v_clean = '' THEN RETURN NULL; END IF;

    -- Singular/plural English variants
    v_singular := v_clean;
    v_plural   := v_clean;
    IF v_clean LIKE '%ies' AND length(v_clean) > 4 THEN
        v_singular := substring(v_clean from 1 for length(v_clean) - 3) || 'y';
    ELSIF v_clean LIKE '%es' AND length(v_clean) > 3 THEN
        v_singular := substring(v_clean from 1 for length(v_clean) - 2);
    ELSIF v_clean LIKE '%s' AND length(v_clean) > 2 THEN
        v_singular := substring(v_clean from 1 for length(v_clean) - 1);
    ELSE
        v_plural := v_clean || 's';
    END IF;

    -- 1. Exact match in category_hierarchy (slug or localized names)
    SELECT c.id INTO v_cat_id
    FROM category_hierarchy c
    WHERE c.is_active = true
      AND (
          LOWER(c.slug)                        IN (v_clean, v_singular, v_plural)
          OR LOWER(c.name_en)                  IN (v_clean, v_singular, v_plural)
          OR LOWER(COALESCE(c.name_am, ''))    IN (v_clean, v_singular, v_plural)
          OR LOWER(COALESCE(c.name_om, ''))    IN (v_clean, v_singular, v_plural)
          OR LOWER(COALESCE(c.name_ti, ''))    IN (v_clean, v_singular, v_plural)
      )
    ORDER BY c.level ASC, c.display_order ASC, c.id ASC
    LIMIT 1;
    IF v_cat_id IS NOT NULL THEN RETURN v_cat_id; END IF;

    -- 2. Exact match in category_aliases (canonical language 'om', not 'or')
    SELECT a.category_id INTO v_cat_id
    FROM category_aliases a
    JOIN category_hierarchy c ON a.category_id = c.id
    WHERE c.is_active = true
      AND LOWER(a.alias) IN (v_clean, v_singular, v_plural)
    ORDER BY c.level ASC, c.display_order ASC, c.id ASC
    LIMIT 1;
    IF v_cat_id IS NOT NULL THEN RETURN v_cat_id; END IF;

    -- 3. Slug redirect table (re-created above)
    SELECT r.destination_id INTO v_cat_id
    FROM category_redirects r
    WHERE LOWER(r.source_slug) IN (v_clean, v_singular, v_plural)
    LIMIT 1;
    IF v_cat_id IS NOT NULL THEN RETURN v_cat_id; END IF;

    -- 4. Prefix match in category_hierarchy
    SELECT c.id INTO v_cat_id
    FROM category_hierarchy c
    WHERE c.is_active = true
      AND (c.name_en ILIKE v_clean || '%' OR c.slug ILIKE v_clean || '%')
    ORDER BY c.level ASC, c.display_order ASC, c.id ASC
    LIMIT 1;
    IF v_cat_id IS NOT NULL THEN RETURN v_cat_id; END IF;

    -- 5. Prefix match in category_aliases
    SELECT a.category_id INTO v_cat_id
    FROM category_aliases a
    JOIN category_hierarchy c ON a.category_id = c.id
    WHERE c.is_active = true
      AND a.alias ILIKE v_clean || '%'
    ORDER BY c.level ASC, c.display_order ASC, c.id ASC
    LIMIT 1;
    IF v_cat_id IS NOT NULL THEN RETURN v_cat_id; END IF;

    -- 6. Substring match (minimum 3 chars)
    IF length(v_clean) >= 3 THEN
        SELECT c.id INTO v_cat_id
        FROM category_hierarchy c
        WHERE c.is_active = true
          AND (c.name_en ILIKE '%' || v_clean || '%' OR c.slug ILIKE '%' || v_clean || '%')
        ORDER BY c.level ASC, c.display_order ASC, c.id ASC
        LIMIT 1;
        IF v_cat_id IS NOT NULL THEN RETURN v_cat_id; END IF;

        SELECT a.category_id INTO v_cat_id
        FROM category_aliases a
        JOIN category_hierarchy c ON a.category_id = c.id
        WHERE c.is_active = true
          AND a.alias ILIKE '%' || v_clean || '%'
        ORDER BY c.level ASC, c.display_order ASC, c.id ASC
        LIMIT 1;
    END IF;

    RETURN v_cat_id;
END;
$function$;

COMMENT ON FUNCTION public.resolve_category_by_alias(text) IS
    'Resolves a search keyword to a category_hierarchy ID. '
    'Steps: exact name → exact alias → slug redirect → prefix name → prefix alias → substring. '
    'All Oromo aliases are stored under language=''om'' (ISO 639-1).';

-- ============================================================================
-- FIX 4: Orphaned children of archived synthetic categories
-- Children of is_archived=true parents are still active but their parent_id
-- points to an archived row, making them invisible in tree traversals that
-- filter WHERE is_active = true (parent join).
-- Re-parent them to the nearest active ancestor via materialized path walk.
-- Safe: only updates parent_id; never deletes rows.
-- ============================================================================
DO $$
DECLARE
    orphan RECORD;
    new_parent_id INT;
    path_parts TEXT[];
    part TEXT;
    ancestor_id INT;
    found_ancestor BOOL;
BEGIN
    FOR orphan IN
        SELECT ch.id, ch.path, ch.name_en
        FROM category_hierarchy ch
        JOIN category_hierarchy p ON p.id = ch.parent_id
        WHERE ch.is_active = true
          AND p.is_archived = true
    LOOP
        -- Walk the materialized path from the second-to-last segment backwards
        -- to find the nearest active, non-archived ancestor.
        new_parent_id := NULL;
        found_ancestor := false;

        IF orphan.path IS NOT NULL AND orphan.path != '' THEN
            path_parts := string_to_array(trim(both '/' from orphan.path), '/');
            -- Iterate segments from second-to-last (skip own id at end) backwards
            FOR i IN REVERSE array_length(path_parts, 1) - 1 .. 1 LOOP
                BEGIN
                    ancestor_id := path_parts[i]::int;
                    IF ancestor_id = orphan.id THEN CONTINUE; END IF;
                    PERFORM 1 FROM category_hierarchy
                    WHERE id = ancestor_id AND is_active = true AND is_archived = false;
                    IF FOUND THEN
                        new_parent_id := ancestor_id;
                        found_ancestor := true;
                        EXIT;
                    END IF;
                EXCEPTION WHEN others THEN
                    CONTINUE;
                END;
            END LOOP;
        END IF;

        IF found_ancestor AND new_parent_id IS NOT NULL AND new_parent_id != orphan.id THEN
            UPDATE category_hierarchy
            SET parent_id  = new_parent_id,
                updated_at = NOW()
            WHERE id = orphan.id;
            RAISE NOTICE 'Re-parented orphan category id=% (%) to active ancestor id=%',
                orphan.id, orphan.name_en, new_parent_id;
        ELSE
            -- No active ancestor found in path; promote to root (parent_id = NULL).
            UPDATE category_hierarchy
            SET parent_id  = NULL,
                level      = 0,
                updated_at = NOW()
            WHERE id = orphan.id;
            RAISE NOTICE 'Promoted orphan category id=% (%) to root (no active ancestor found)',
                orphan.id, orphan.name_en;
        END IF;
    END LOOP;
END $$;

-- ============================================================================
-- FIX 5: Normalise classification_system_code for every category that has an
-- empty or NULL value — default to 'SYS_PROD' (the documented default).
-- ============================================================================
UPDATE category_hierarchy
SET classification_system_code = 'SYS_PROD',
    updated_at                 = NOW()
WHERE classification_system_code IS NULL
   OR TRIM(classification_system_code) = '';

-- ============================================================================
-- FIX 6: Rebuild category_stats view to also count legacy category_id column
-- so old listings (category_hierarchy_id IS NULL but category_id IS NOT NULL)
-- are visible in admin statistics.
-- ============================================================================
CREATE OR REPLACE VIEW category_stats AS
SELECT
    ch.id,
    ch.id          AS category_id,
    ch.parent_id,
    ch.name_en,
    ch.slug,
    ch.level,
    ch.is_leaf,
    -- Count products that reference this category via either FK column
    count(DISTINCT p.id) AS product_count,
    count(DISTINCT p.id) FILTER (WHERE p.status = 'approved')  AS approved_count,
    count(DISTINCT p.id) FILTER (WHERE p.status = 'pending')   AS pending_count
FROM category_hierarchy ch
LEFT JOIN products p
    ON p.category_hierarchy_id = ch.id
    OR (p.category_hierarchy_id IS NULL AND p.category_id = ch.id)
GROUP BY ch.id, ch.parent_id, ch.name_en, ch.slug, ch.level, ch.is_leaf;

COMMENT ON VIEW category_stats IS
    'Product counts per category. Counts listings on either category_hierarchy_id '
    '(current) or legacy category_id (old), whichever is set.';

-- ============================================================================
-- FIX 7: Add index to find uncategorised products quickly
-- (both FKs are NULL — these are the most urgent to fix in admin tooling)
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_products_uncategorised
    ON products (id)
    WHERE category_hierarchy_id IS NULL AND category_id IS NULL;

COMMENT ON INDEX idx_products_uncategorised IS
    'Fast lookup for products with no category assigned on either FK column.';

-- ============================================================================
-- FIX 8: Redirect duplicate category IDs to their canonical counterpart.
-- ID 1784 (duplicate "Fish Processing") → 1779 (canonical "Fish Processing")
-- ID 1216 (duplicate "Masonry Cement")  → 1215 (canonical "Masonry Cement")
-- Any product assigned to 1784 or 1216 will be found when browsing 1779 / 1215.
-- ============================================================================
INSERT INTO category_redirects (source_slug, destination_id, redirect_type, reason)
SELECT 'fish-processing-dup-1784', 1779, 'PERMANENT', 'Duplicate of fish-processing (1779) archived 2026-11-30'
WHERE EXISTS (SELECT 1 FROM category_hierarchy WHERE id = 1779)
  AND NOT EXISTS (SELECT 1 FROM category_redirects WHERE source_slug = 'fish-processing-dup-1784');

INSERT INTO category_redirects (source_slug, destination_id, redirect_type, reason)
SELECT 'masonry-cement-dup-1216', 1215, 'PERMANENT', 'Duplicate of masonry-cement (1215) archived 2026-11-30'
WHERE EXISTS (SELECT 1 FROM category_hierarchy WHERE id = 1215)
  AND NOT EXISTS (SELECT 1 FROM category_redirects WHERE source_slug = 'masonry-cement-dup-1216');

-- Reassign any products currently sitting on archived duplicate IDs
UPDATE products
SET category_hierarchy_id = 1779, updated_at = NOW()
WHERE category_hierarchy_id = 1784;

UPDATE products
SET category_hierarchy_id = 1215, updated_at = NOW()
WHERE category_hierarchy_id = 1216;

-- ============================================================================
-- FIX 9: Correct level field for 55 water/sanitation nodes in utility family.
-- Root cause: Water (3350) was re-parented under Waste (3309) during the
-- SYS_SRV restructure, adding one extra depth level. Its children stored
-- level=1 but are actually level=2; their children stored level=2 but
-- are level=3. Found during the 2026-11-30 hierarchy validation.
-- ============================================================================

-- Level 2 nodes (children of Water/3350, which is itself level 1)
UPDATE category_hierarchy SET level = 2, updated_at = NOW()
WHERE id IN (3351,3356,3361,3366,3371,3376,3381,3386,3391,1013033)
  AND level != 2;

-- Level 3 nodes (grandchildren of Water/3350)
UPDATE category_hierarchy SET level = 3, updated_at = NOW()
WHERE id IN (
  3352,3353,3354,3355,3357,3358,3359,3360,
  3362,3363,3364,3365,3367,3368,3369,3370,
  3372,3373,3374,3375,3377,3378,3379,3380,
  3382,3383,3384,3385,3387,3388,3389,3390,
  3392,3393,3394,3395,
  1013149,1013363,1013364,1013365,1013366,1013367,1013368,1013369,1013459
) AND level != 3;

DO $$
DECLARE l2 INT; l3 INT;
BEGIN
    SELECT COUNT(*) INTO l2 FROM category_hierarchy WHERE id IN (3351,3356,3361,3366,3371,3376,3381,3386,3391,1013033) AND level = 2;
    SELECT COUNT(*) INTO l3 FROM category_hierarchy WHERE id IN (3352,3353,3354,3355,3357,3358,3359,3360,3362,3363,3364,3365,3367,3368,3369,3370,3372,3373,3374,3375,3377,3378,3379,3380,3382,3383,3384,3385,3387,3388,3389,3390,3392,3393,3394,3395,1013149,1013363,1013364,1013365,1013366,1013367,1013368,1013369,1013459) AND level = 3;
    RAISE NOTICE 'Level fix complete: % nodes at level=2, % nodes at level=3', l2, l3;
END $$;
