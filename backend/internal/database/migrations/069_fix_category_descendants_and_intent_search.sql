-- ============================================================================
-- 069_category_intelligence_and_intent_search.sql
-- Unified Hierarchical Intent Search, Category Descendant Resolution & Alias Engine
-- Consolidates get_category_descendants_by_term(), resolve_category_by_alias(),
-- and multi-source intent disambiguation with full Ge'ez / Latin synonym mapping.
-- ============================================================================

-- Function 1: get_category_descendants_by_term
-- Recursively finds all descendant category IDs and slugs matching a search term across all 4 languages.
CREATE OR REPLACE FUNCTION public.get_category_descendants_by_term(p_term text)
RETURNS TABLE(id integer, name_en character varying, slug character varying, level integer)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_clean_term text;
BEGIN
    v_clean_term := TRIM(COALESCE(p_term, ''));
    IF v_clean_term = '' THEN
        RETURN;
    END IF;

    RETURN QUERY
    WITH RECURSIVE matched_roots AS (
        SELECT ch.id, ch.parent_id, ch.name_en, ch.slug, ch.level
        FROM category_hierarchy ch
        WHERE ch.is_active = true
          AND (
              ch.name_en ILIKE '%' || v_clean_term || '%'
              OR ch.name_am ILIKE '%' || v_clean_term || '%'
              OR ch.name_om ILIKE '%' || v_clean_term || '%'
              OR ch.name_ti ILIKE '%' || v_clean_term || '%'
              OR ch.slug ILIKE '%' || v_clean_term || '%'
              OR ch.id IN (
                  SELECT ca.category_id
                  FROM category_aliases ca
                  WHERE ca.alias ILIKE '%' || v_clean_term || '%'
                     OR v_clean_term ILIKE '%' || ca.alias || '%'
              )
          )
    ),
    descendants AS (
        SELECT m.id, m.parent_id, m.name_en, m.slug, m.level
        FROM matched_roots m

        UNION

        SELECT ch.id, ch.parent_id, ch.name_en, ch.slug, ch.level
        FROM category_hierarchy ch
        JOIN descendants d ON ch.parent_id = d.id
        WHERE ch.is_active = true
    )
    SELECT DISTINCT d.id, d.name_en, d.slug, d.level
    FROM descendants d
    ORDER BY d.level;
END;
$function$;

COMMENT ON FUNCTION public.get_category_descendants_by_term(text) IS 
'Hierarchical category resolver: returns matching category tree and all active descendant branches across English, Amharic, Oromo, and Tigrinya.';

-- Function 2: resolve_category_by_alias
-- Matches user search keywords or URLs against category taxonomy with English stemming and hierarchy weighting.
CREATE OR REPLACE FUNCTION public.resolve_category_by_alias(p_term text)
RETURNS integer
LANGUAGE plpgsql
STABLE
AS $function$
DECLARE
    v_clean text;
    v_singular text;
    v_plural text;
    v_cat_id integer;
BEGIN
    IF p_term IS NULL THEN
        RETURN NULL;
    END IF;

    v_clean := TRIM(LOWER(p_term));
    IF v_clean = '' THEN
        RETURN NULL;
    END IF;

    -- Compute singular/plural variants for English words
    v_singular := v_clean;
    v_plural := v_clean;
    IF v_clean LIKE '%ies' AND length(v_clean) > 4 THEN
        v_singular := substring(v_clean from 1 for length(v_clean) - 3) || 'y';
    ELSIF v_clean LIKE '%es' AND length(v_clean) > 3 THEN
        v_singular := substring(v_clean from 1 for length(v_clean) - 2);
    ELSIF v_clean LIKE '%s' AND length(v_clean) > 2 THEN
        v_singular := substring(v_clean from 1 for length(v_clean) - 1);
    ELSE
        v_plural := v_clean || 's';
    END IF;

    -- 1. Exact match in category_hierarchy (slug or localized names), prioritizing top-level categories
    SELECT c.id INTO v_cat_id
    FROM category_hierarchy c
    WHERE c.is_active = true
      AND (
          LOWER(c.slug) IN (v_clean, v_singular, v_plural)
          OR LOWER(c.name_en) IN (v_clean, v_singular, v_plural)
          OR LOWER(COALESCE(c.name_am, '')) IN (v_clean, v_singular, v_plural)
          OR LOWER(COALESCE(c.name_om, '')) IN (v_clean, v_singular, v_plural)
          OR LOWER(COALESCE(c.name_ti, '')) IN (v_clean, v_singular, v_plural)
      )
    ORDER BY c.level ASC, c.display_order ASC
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 2. Exact match in category_aliases joined with category_hierarchy, prioritizing lower level
    SELECT a.category_id INTO v_cat_id
    FROM category_aliases a
    JOIN category_hierarchy c ON a.category_id = c.id
    WHERE c.is_active = true
      AND (
          LOWER(a.alias) IN (v_clean, v_singular, v_plural)
          OR v_clean = LOWER(a.alias)
      )
    ORDER BY c.level DESC, c.display_order ASC
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 3. Whole-word match in category_hierarchy name
    SELECT c.id INTO v_cat_id
    FROM category_hierarchy c
    WHERE c.is_active = true
      AND (
          LOWER(c.name_en) ~ ('(^|[^a-z0-9])' || v_clean || '([^a-z0-9]|$)')
          OR LOWER(COALESCE(c.name_am, '')) ~ ('(^|[^a-z0-9])' || v_clean || '([^a-z0-9]|$)')
      )
    ORDER BY c.level DESC, c.display_order ASC
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 4. Prefix match in category_aliases
    SELECT a.category_id INTO v_cat_id
    FROM category_aliases a
    JOIN category_hierarchy c ON a.category_id = c.id
    WHERE c.is_active = true
      AND (
          LOWER(a.alias) LIKE v_clean || '%'
          OR v_clean LIKE LOWER(a.alias) || '%'
      )
    ORDER BY length(a.alias) ASC, c.level DESC
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 5. Substring match in category_hierarchy name_en (min 3 chars)
    IF length(v_clean) >= 3 THEN
        SELECT c.id INTO v_cat_id
        FROM category_hierarchy c
        WHERE c.is_active = true
          AND (
              LOWER(c.name_en) LIKE '%' || v_clean || '%'
              OR LOWER(c.slug) LIKE '%' || v_clean || '%'
          )
        ORDER BY c.level DESC, c.display_order ASC
        LIMIT 1;

        IF v_cat_id IS NOT NULL THEN
            RETURN v_cat_id;
        END IF;
    END IF;

    -- 6. Substring match in category_aliases (min 3 chars)
    IF length(v_clean) >= 3 THEN
        SELECT a.category_id INTO v_cat_id
        FROM category_aliases a
        JOIN category_hierarchy c ON a.category_id = c.id
        WHERE c.is_active = true
          AND (
              LOWER(a.alias) LIKE '%' || v_clean || '%'
              OR v_clean LIKE '%' || LOWER(a.alias) || '%'
          )
        ORDER BY length(a.alias) ASC, c.level DESC
        LIMIT 1;

        IF v_cat_id IS NOT NULL THEN
            RETURN v_cat_id;
        END IF;
    END IF;

    RETURN NULL;
END;
$function$;

COMMENT ON FUNCTION public.resolve_category_by_alias(text) IS
'Disambiguation resolver: converts any search keyword or localized alias into its best-matching category ID with stemming and priority sorting.';
