-- Global taxonomy interoperability with an explicit Ethiopia deployment profile.
-- Internal category IDs stay canonical; external standard codes are many-to-many mappings.
BEGIN;

ALTER TABLE category_hierarchy
    ADD COLUMN IF NOT EXISTS needs_review boolean NOT NULL DEFAULT false;

-- The same written alias can legitimately exist in multiple languages.
ALTER TABLE category_aliases
    DROP CONSTRAINT IF EXISTS uq_category_aliases_cat_alias;
CREATE UNIQUE INDEX IF NOT EXISTS uq_category_aliases_category_alias_language
    ON category_aliases (category_id, alias, language);

-- Correct only aliases that exactly equal a distinct canonical translation;
-- ambiguous synonyms stay untagged instead of being guessed.
UPDATE category_aliases a
SET language = 'am'
FROM category_hierarchy c
WHERE c.id = a.category_id
  AND a.language IN ('en', 'und')
  AND c.name_am IS NOT NULL
  AND LOWER(TRIM(c.name_am)) <> LOWER(TRIM(c.name_en))
  AND LOWER(TRIM(a.alias)) = LOWER(TRIM(c.name_am));

UPDATE category_aliases a
SET language = 'om'
FROM category_hierarchy c
WHERE c.id = a.category_id
  AND a.language IN ('en', 'und')
  AND c.name_om IS NOT NULL
  AND LOWER(TRIM(c.name_om)) <> LOWER(TRIM(c.name_en))
  AND LOWER(TRIM(a.alias)) = LOWER(TRIM(c.name_om));

UPDATE category_aliases a
SET language = 'ti'
FROM category_hierarchy c
WHERE c.id = a.category_id
  AND a.language IN ('en', 'und')
  AND c.name_ti IS NOT NULL
  AND LOWER(TRIM(c.name_ti)) <> LOWER(TRIM(c.name_en))
  AND LOWER(TRIM(a.alias)) = LOWER(TRIM(c.name_ti));

CREATE TABLE IF NOT EXISTS category_classification_mappings (
    id bigserial PRIMARY KEY,
    category_id integer NOT NULL REFERENCES category_hierarchy(id) ON DELETE RESTRICT,
    standard_code varchar(80) NOT NULL,
    standard_version varchar(80) NOT NULL,
    external_code varchar(160) NOT NULL,
    external_label text,
    mapping_relation varchar(20) NOT NULL DEFAULT 'related'
        CHECK (mapping_relation IN ('exact', 'close', 'broader', 'narrower', 'related')),
    mapping_status varchar(20) NOT NULL DEFAULT 'draft'
        CHECK (mapping_status IN ('draft', 'review', 'verified', 'rejected')),
    source_uri text,
    notes text,
    verified_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_category_classification_mapping
        UNIQUE (category_id, standard_code, standard_version, external_code)
);

CREATE INDEX IF NOT EXISTS idx_category_classification_mappings_external
    ON category_classification_mappings (standard_code, standard_version, external_code);
CREATE INDEX IF NOT EXISTS idx_category_classification_mappings_category
    ON category_classification_mappings (category_id, mapping_status);

COMMENT ON TABLE category_classification_mappings IS
    'Versioned crosswalks from stable marketplace categories to external classification standards; only verified mappings should be used for interoperability.';
COMMENT ON TABLE category_hierarchy IS
    'Stable internal marketplace categories localized for the active Ethiopia market and crosswalkable to versioned international standards.';
COMMENT ON COLUMN category_hierarchy.needs_review IS
    'Marks category data that requires editorial or language review before it is treated as verified.';

-- Search aliases are language-tagged. Keep the same spelling in two languages
-- when the taxonomy editors identify it as valid in both.
DROP FUNCTION IF EXISTS public.resolve_category_intent_multisource(text, integer);
CREATE FUNCTION public.resolve_category_intent_multisource(p_term text, p_limit integer DEFAULT 8)
RETURNS TABLE (
    out_category_id integer,
    out_name_en character varying,
    out_name_am character varying,
    out_name_om character varying,
    out_name_ti character varying,
    out_slug character varying,
    out_level integer,
    out_path text,
    out_score double precision,
    out_match_source text
)
LANGUAGE plpgsql
STABLE
AS $function$
DECLARE
    v_clean text;
    v_singular text;
    v_plural text;
    v_like text;
BEGIN
    v_clean := LOWER(TRIM(REGEXP_REPLACE(COALESCE(p_term, ''), '\s+', ' ', 'g')));
    IF v_clean = '' THEN
        RETURN;
    END IF;
    IF p_limit <= 0 OR p_limit > 20 THEN
        p_limit := 8;
    END IF;

    v_singular := v_clean;
    v_plural := v_clean;
    IF v_clean LIKE '%ies' AND char_length(v_clean) > 4 THEN
        v_singular := substring(v_clean from 1 for char_length(v_clean) - 3) || 'y';
    ELSIF v_clean LIKE '%es' AND char_length(v_clean) > 3 THEN
        v_singular := substring(v_clean from 1 for char_length(v_clean) - 2);
    ELSIF v_clean LIKE '%s' AND char_length(v_clean) > 2 THEN
        v_singular := substring(v_clean from 1 for char_length(v_clean) - 1);
    ELSE
        v_plural := v_clean || 's';
    END IF;
    v_like := '%' || v_clean || '%';

    RETURN QUERY
    WITH candidate_matches AS (
        SELECT c.id, c.name_en, c.name_am, c.name_om, c.name_ti, c.slug, c.level, c.path,
               CASE
                   WHEN c.needs_review AND (
                       LOWER(COALESCE(c.name_am, '')) = v_clean
                       OR LOWER(COALESCE(c.name_om, '')) = v_clean
                       OR LOWER(COALESCE(c.name_ti, '')) = v_clean
                   )
                   AND LOWER(c.name_en) NOT IN (v_clean, v_singular, v_plural)
                   AND LOWER(c.slug) NOT IN (v_clean, v_singular, v_plural)
                   THEN 82.0::double precision
                   ELSE 100.0::double precision
               END AS score,
               'exact_category_name'::text AS match_source
        FROM category_hierarchy c
        WHERE c.is_active = true AND c.is_archived = false
          AND (
              LOWER(c.name_en) IN (v_clean, v_singular, v_plural)
              OR LOWER(COALESCE(c.name_am, '')) = v_clean
              OR LOWER(COALESCE(c.name_om, '')) = v_clean
              OR LOWER(COALESCE(c.name_ti, '')) = v_clean
              OR LOWER(c.slug) IN (v_clean, v_singular, v_plural)
          )

        UNION ALL

        SELECT c.id, c.name_en, c.name_am, c.name_om, c.name_ti, c.slug, c.level, c.path,
               90.0::double precision AS score, 'exact_alias'::text AS match_source
        FROM category_aliases a
        JOIN category_hierarchy c ON c.id = a.category_id
        WHERE c.is_active = true AND c.is_archived = false
          AND LOWER(TRIM(a.alias)) IN (v_clean, v_singular, v_plural)

        UNION ALL

        SELECT c.id, c.name_en, c.name_am, c.name_om, c.name_ti, c.slug, c.level, c.path,
               72.0::double precision AS score, 'prefix_match'::text AS match_source
        FROM category_hierarchy c
        WHERE char_length(v_clean) >= 3
          AND c.is_active = true AND c.is_archived = false
          AND (
              c.name_en ILIKE v_clean || '%'
              OR COALESCE(c.name_am, '') LIKE v_clean || '%'
              OR COALESCE(c.name_om, '') ILIKE v_clean || '%'
              OR COALESCE(c.name_ti, '') LIKE v_clean || '%'
              OR c.slug ILIKE v_clean || '%'
          )

        UNION ALL

        SELECT c.id, c.name_en, c.name_am, c.name_om, c.name_ti, c.slug, c.level, c.path,
               48.0::double precision AS score, 'substring_match'::text AS match_source
        FROM category_hierarchy c
        WHERE char_length(v_clean) >= 4
          AND POSITION(' ' IN v_clean) > 0
          AND c.is_active = true AND c.is_archived = false
          AND (
              c.name_en ILIKE v_like
              OR COALESCE(c.name_am, '') LIKE v_like
              OR COALESCE(c.name_om, '') ILIKE v_like
              OR COALESCE(c.name_ti, '') LIKE v_like
              OR EXISTS (
                  SELECT 1 FROM category_aliases a
                  WHERE a.category_id = c.id AND a.alias ILIKE v_like
              )
          )
    ),
    deduped AS (
        SELECT cm.id, cm.name_en, cm.name_am, cm.name_om, cm.name_ti, cm.slug, cm.level, cm.path,
               (ARRAY_AGG(cm.match_source ORDER BY cm.score DESC, cm.match_source))[1] AS match_source,
               MAX(cm.score) - (cm.level * 2.0) AS effective_score
        FROM candidate_matches cm
        GROUP BY cm.id, cm.name_en, cm.name_am, cm.name_om, cm.name_ti, cm.slug, cm.level, cm.path
    )
    SELECT d.id, d.name_en, d.name_am, d.name_om, d.name_ti, d.slug, d.level, d.path::text,
           d.effective_score, d.match_source
    FROM deduped d
    ORDER BY d.effective_score DESC, d.level ASC, d.id ASC
    LIMIT p_limit;
END;
$function$;

COMMENT ON FUNCTION public.resolve_category_intent_multisource(text, integer) IS
    'Multilingual exact and alias resolution with guarded fuzzy suggestions; substring matches never select a primary category by themselves.';

-- This scalar resolver has no confidence/candidate output, so it is exact-only.
CREATE OR REPLACE FUNCTION public.resolve_category_by_alias(p_term text)
RETURNS integer
LANGUAGE plpgsql
STABLE
AS $function$
DECLARE
    v_clean text;
    v_cat_id integer;
BEGIN
    v_clean := LOWER(TRIM(REGEXP_REPLACE(COALESCE(p_term, ''), '\s+', ' ', 'g')));
    IF v_clean = '' THEN
        RETURN NULL;
    END IF;

    SELECT MIN(a.category_id) INTO v_cat_id
    FROM category_aliases a
    JOIN category_hierarchy c ON c.id = a.category_id
    WHERE c.is_active = true AND c.is_archived = false
      AND LOWER(TRIM(a.alias)) = v_clean
    HAVING COUNT(DISTINCT a.category_id) = 1;
    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    SELECT MIN(c.id) INTO v_cat_id
    FROM category_hierarchy c
    WHERE c.is_active = true AND c.is_archived = false
      AND (
          LOWER(c.slug) = v_clean
          OR LOWER(c.name_en) = v_clean
          OR LOWER(COALESCE(c.name_am, '')) = v_clean
          OR LOWER(COALESCE(c.name_om, '')) = v_clean
          OR LOWER(COALESCE(c.name_ti, '')) = v_clean
      )
    HAVING COUNT(DISTINCT c.id) = 1;
    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    SELECT MIN(destination_id) INTO v_cat_id
    FROM category_redirects
    WHERE LOWER(source_slug) = v_clean
    HAVING COUNT(DISTINCT destination_id) = 1;

    RETURN v_cat_id;
END;
$function$;

COMMENT ON FUNCTION public.resolve_category_by_alias(text) IS
    'Exact-only scalar alias resolver. Ambiguous aliases return NULL; fuzzy matches use the candidate-producing intent resolver.';

INSERT INTO schema_migrations (version) VALUES ('077') ON CONFLICT DO NOTHING;

COMMIT;
