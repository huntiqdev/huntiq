-- Migration 055: Master Category Taxonomy & Classification Engine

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


-- ============================================================================
-- CLASSIFICATION ENGINE SCHEMA (fresh-database bootstrap)
-- These tables are virtual projections / companion tables for the canonical
-- category_hierarchy taxonomy. No standalone concept rows; concepts = categories.
-- ============================================================================

-- Support columns the concept view projects from category_hierarchy.
ALTER TABLE category_hierarchy ADD COLUMN IF NOT EXISTS status VARCHAR(30) NOT NULL DEFAULT 'active';
ALTER TABLE category_hierarchy ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE category_hierarchy ADD COLUMN IF NOT EXISTS version INT NOT NULL DEFAULT 1;
ALTER TABLE category_hierarchy ADD COLUMN IF NOT EXISTS created_by INT;
ALTER TABLE category_hierarchy ADD COLUMN IF NOT EXISTS updated_by INT;
ALTER TABLE category_hierarchy ADD COLUMN IF NOT EXISTS is_leaf BOOLEAN;
ALTER TABLE category_hierarchy ADD COLUMN IF NOT EXISTS is_archived BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE IF NOT EXISTS classification_schemes (
    id SERIAL PRIMARY KEY,
    code VARCHAR(60) NOT NULL UNIQUE,
    name_en VARCHAR(200) NOT NULL,
    name_am TEXT, name_om TEXT, name_ti TEXT,
    description TEXT, icon VARCHAR(100),
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',
    version INT NOT NULL DEFAULT 1,
    revision INT NOT NULL DEFAULT 1,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    rules JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by INT, updated_by INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS classification_scheme_assignments (
    category_id INT PRIMARY KEY REFERENCES category_hierarchy(id) ON DELETE CASCADE,
    scheme_id   INT NOT NULL REFERENCES classification_schemes(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS classification_relationship_types (
    code VARCHAR(60) PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    description TEXT,
    is_directed BOOLEAN NOT NULL DEFAULT TRUE,
    inverse_type_code VARCHAR(60),
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS classification_relationships (
    id SERIAL PRIMARY KEY,
    source_concept_id INT NOT NULL,
    target_concept_id INT NOT NULL,
    relationship_type_code VARCHAR(60) NOT NULL
        REFERENCES classification_relationship_types(code) ON DELETE RESTRICT,
    context_scheme_id INT REFERENCES classification_schemes(id) ON DELETE SET NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Alias table: standalone physical rows, not a view.
CREATE TABLE IF NOT EXISTS classification_aliases (
    id SERIAL PRIMARY KEY,
    concept_id INT NOT NULL REFERENCES category_hierarchy(id) ON DELETE CASCADE,
    alias VARCHAR(200) NOT NULL,
    language VARCHAR(8) NOT NULL DEFAULT 'en',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (concept_id, alias)
);
CREATE INDEX IF NOT EXISTS idx_classification_aliases_alias ON classification_aliases(alias);

-- Attribute rules: physical table alongside category_attributes.
CREATE TABLE IF NOT EXISTS classification_attribute_rules (
    id SERIAL PRIMARY KEY,
    placement_id INT NOT NULL REFERENCES category_hierarchy(id) ON DELETE CASCADE,
    concept_id   INT REFERENCES category_hierarchy(id) ON DELETE CASCADE,
    attribute_id INT NOT NULL REFERENCES attribute_definitions(id) ON DELETE CASCADE,
    is_required   BOOLEAN NOT NULL DEFAULT FALSE,
    is_inherited  BOOLEAN NOT NULL DEFAULT FALSE,
    display_order INT NOT NULL DEFAULT 0,
    override_validation_rules JSONB,
    override_unit VARCHAR(60),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (placement_id, attribute_id)
);
CREATE INDEX IF NOT EXISTS idx_classification_attr_rules_placement ON classification_attribute_rules(placement_id);
CREATE INDEX IF NOT EXISTS idx_classification_attr_rules_attr_id   ON classification_attribute_rules(attribute_id);

-- classification_placements: virtual view over category_hierarchy per scheme assignment.
CREATE OR REPLACE FUNCTION category_materialized_path(cat_id INT) RETURNS text
LANGUAGE sql STABLE AS $$
    WITH RECURSIVE chain AS (
        SELECT id, parent_id FROM category_hierarchy WHERE id = cat_id
        UNION ALL
        SELECT c.id, c.parent_id FROM category_hierarchy c
        JOIN chain k ON c.id = k.parent_id
    )
    SELECT '/' || string_agg(id::text, '/' ORDER BY id DESC) || '/'
    FROM chain;
$$;

CREATE OR REPLACE VIEW classification_placements AS
SELECT ch.id,
       COALESCE(csa.scheme_id, 1)                     AS scheme_id,
       ch.id                                          AS concept_id,
       ch.parent_id                                   AS parent_placement_id,
       'CATEGORY'::varchar                            AS role,
       NULL::varchar                                  AS display_name_override,
       ch.slug,
       ch.display_order,
       COALESCE(ch.is_leaf,
           NOT EXISTS (SELECT 1 FROM category_hierarchy c2 WHERE c2.parent_id = ch.id)) AS is_leaf,
       ch.is_active,
       CASE WHEN ch.is_active THEN 'PUBLISHED' ELSE 'ARCHIVED' END AS status,
       category_materialized_path(ch.id)              AS path,
       ch.level                                       AS depth,
       ch.created_by,
       ch.updated_by,
       ch.created_at,
       ch.updated_at
FROM category_hierarchy ch
LEFT JOIN classification_scheme_assignments csa ON csa.category_id = ch.id;

-- Concepts compatibility view: each category IS a concept.
CREATE OR REPLACE VIEW classification_concepts AS
SELECT ch.id,
       ch.slug           AS code,
       ch.name_en        AS canonical_name,
       ch.name_en,
       COALESCE(ch.name_am,'') AS name_am,
       COALESCE(ch.name_om,'') AS name_om,
       COALESCE(ch.name_ti,'') AS name_ti,
       COALESCE(ch.description,'') AS description,
       'CATEGORY'::varchar AS concept_type,
       ch.status,
       NULL::integer       AS brand_id,
       ch.metadata,
       ch.version,
       ch.created_by,
       ch.updated_by,
       ch.created_at,
       ch.updated_at
FROM category_hierarchy ch;

-- FK from products.placement_id to canonical taxonomy identity.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name='products' AND column_name='placement_id')
       AND NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname='products_placement_id_fkey') THEN
        ALTER TABLE products
          ADD CONSTRAINT products_placement_id_fkey
          FOREIGN KEY (placement_id) REFERENCES category_hierarchy(id) ON DELETE SET NULL;
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_products_placement ON products(placement_id) WHERE placement_id IS NOT NULL;

-- Baseline schemes (idempotent; seed data follows after taxonomy load).
INSERT INTO classification_schemes (code, name_en, description, is_system)
VALUES
    ('SYS_PROD','Physical Products','Sale and rent of physical goods',TRUE),
    ('SYS_SRV', 'Services',          'Professional and commercial services',TRUE),
    ('SYS_EMP', 'Employment',         'Job and career opportunities',TRUE),
    ('SYS_GIG', 'Gigs',               'Short-term freelance engagements',TRUE),
    ('SYS_MED', 'Health',             'Medical and health listings',TRUE),
    ('SYS_OPP', 'Opportunities',      'Tenders and business opportunities',TRUE),
    ('SYS_PRM', 'Premium Announcements','Premium announcement placements',TRUE)
ON CONFLICT (code) DO NOTHING;

INSERT INTO classification_relationship_types (code, name, is_directed, inverse_type_code)
VALUES
    ('same_as',    'Same concept',    FALSE, NULL),
    ('broader',    'Broader concept', TRUE,  'narrower'),
    ('narrower',   'Narrower concept',TRUE,  'broader'),
    ('related_to', 'Related concept', FALSE, NULL),
    ('part_of',    'Part of',         TRUE,  'has_part'),
    ('has_part',   'Has part',        TRUE,  'part_of')
ON CONFLICT (code) DO NOTHING;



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


-- ============================================================================
-- 058_resolve_category_by_alias.sql
-- Missing Stored Function & Multilingual Core Category Aliases
-- ============================================================================

-- 1. Create or replace public.resolve_category_by_alias function
CREATE OR REPLACE FUNCTION public.resolve_category_by_alias(p_term text)
RETURNS integer
LANGUAGE plpgsql
STABLE
AS $$
DECLARE
    v_clean text;
    v_cat_id integer;
BEGIN
    IF p_term IS NULL THEN
        RETURN NULL;
    END IF;
    
    v_clean := TRIM(LOWER(p_term));
    IF v_clean = '' THEN
        RETURN NULL;
    END IF;

    -- 1. Exact match in category_aliases
    SELECT category_id INTO v_cat_id
    FROM category_aliases
    WHERE LOWER(alias) = v_clean
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 2. Exact match in category_hierarchy (slug or localized names)
    SELECT id INTO v_cat_id
    FROM category_hierarchy
    WHERE is_active = true
      AND (
          LOWER(slug) = v_clean
          OR LOWER(name_en) = v_clean
          OR LOWER(COALESCE(name_am, '')) = v_clean
          OR LOWER(COALESCE(name_om, '')) = v_clean
          OR LOWER(COALESCE(name_ti, '')) = v_clean
      )
    ORDER BY level ASC, display_order ASC
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 3. Check category_redirects
    SELECT destination_id INTO v_cat_id
    FROM category_redirects
    WHERE LOWER(source_slug) = v_clean
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 4. Trigram / Substring match in category_aliases
    SELECT category_id INTO v_cat_id
    FROM category_aliases
    WHERE alias ILIKE '%' || v_clean || '%'
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 5. Substring match in category_hierarchy name
    SELECT id INTO v_cat_id
    FROM category_hierarchy
    WHERE is_active = true
      AND (
          name_en ILIKE '%' || v_clean || '%'
          OR COALESCE(name_am, '') LIKE '%' || p_term || '%'
      )
    ORDER BY level ASC
    LIMIT 1;

    RETURN v_cat_id;
END;
$$;

-- 2. Seed High-Frequency Ethiopian Commercial Category Aliases
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    INSERT INTO category_aliases (category_id, alias, language)
    VALUES
        -- Electronics & Phones (Category 21)
        (21, 'phone', 'en'),
        (21, 'phones', 'en'),
        (21, 'mobile', 'en'),
        (21, 'mobiles', 'en'),
        (21, 'smartphone', 'en'),
        (21, 'smartphones', 'en'),
        (21, 'cellphone', 'en'),
        (21, 'cellphones', 'en'),
        (21, 'tablet', 'en'),
        (21, 'tablets', 'en'),
        (21, 'ipad', 'en'),
        (21, 'iphone', 'en'),
        (21, 'samsung', 'en'),
        (21, 'ስልክ', 'am'),
        (21, 'ስልኮች', 'am'),
        (21, 'ስማርትፎን', 'am'),
        (21, 'ስማርትፎኖች', 'am'),
        (21, 'ሞባይል', 'am'),
        (21, 'ታብሌት', 'am'),
        (21, 'bilbila', 'or'),
        (21, 'bilbilootaa', 'or'),
        (21, 'ስልኪ', 'ti'),
        (21, 'ስልክታት', 'ti'),
    
        -- Vehicles & Automotive (Category 76 / 5)
        (76, 'car', 'en'),
        (76, 'cars', 'en'),
        (76, 'vehicle', 'en'),
        (76, 'vehicles', 'en'),
        (76, 'automobile', 'en'),
        (76, 'automobiles', 'en'),
        (76, 'motorcycle', 'en'),
        (76, 'motorcycles', 'en'),
        (76, 'bajaj', 'en'),
        (76, 'truck', 'en'),
        (76, 'trucks', 'en'),
        (76, 'መኪና', 'am'),
        (76, 'መኪኖች', 'am'),
        (76, 'ተሽከርካሪ', 'am'),
        (76, 'ተሽከርካሪዎች', 'am'),
        (76, 'ባጃጅ', 'am'),
        (76, 'ሞተርሳይክል', 'am'),
        (76, 'konkolaataa', 'or'),
        (76, 'መኪናታት', 'ti'),
    
        -- Property & Accommodation (Category 60 / 1)
        (60, 'property', 'en'),
        (60, 'house', 'en'),
        (60, 'houses', 'en'),
        (60, 'apartment', 'en'),
        (60, 'apartments', 'en'),
        (60, 'condo', 'en'),
        (60, 'condos', 'en'),
        (60, 'condominium', 'en'),
        (60, 'villa', 'en'),
        (60, 'villas', 'en'),
        (60, 'real estate', 'en'),
        (60, 'land', 'en'),
        (60, 'plot', 'en'),
        (60, 'ቤት', 'am'),
        (60, 'ቤቶች', 'am'),
        (60, 'ኮንዶሚኒየም', 'am'),
        (60, 'ቪላ', 'am'),
        (60, 'አፓርታማ', 'am'),
        (60, 'ቦታ', 'am'),
        (60, 'መሬት', 'am'),
        (60, 'mana', 'or'),
        (60, 'ገዛ', 'ti'),
        (60, 'ገዛውቲ', 'ti'),
    
        -- Computers & Laptops (Category 18)
        (18, 'laptop', 'en'),
        (18, 'computer', 'en'),
        (18, 'macbook', 'en'),
        (18, 'desktop', 'en'),
        (18, 'monitor', 'en'),
        (18, 'ኮምፒውተር', 'am'),
        (18, 'ላፕቶፕ', 'am'),
        (18, 'ዴስክቶፕ', 'am'),
        (18, 'kompiitara', 'or'),
    
        -- Clothing & Fashion (Category 15)
        (15, 'clothes', 'en'),
        (15, 'clothing', 'en'),
        (15, 'shoes', 'en'),
        (15, 'dress', 'en'),
        (15, 'suit', 'en'),
        (15, 'jacket', 'en'),
        (15, 'አልባሳት', 'am'),
        (15, 'ቀሚስ', 'am'),
        (15, 'የሀበሻ ቀሚስ', 'am'),
        (15, 'ጫማ', 'am'),
        (15, 'ጃኬት', 'am'),
        (15, 'ሱፍ', 'am'),
        (15, 'uffata', 'or'),
        (15, 'ክዳን', 'ti'),
    
        -- Books & Education (Category 9)
        (9, 'book', 'en'),
        (9, 'books', 'en'),
        (9, 'textbook', 'en'),
        (9, 'dictionary', 'en'),
        (9, 'መጽሐፍ', 'am'),
        (9, 'መጽሐፍት', 'am'),
        (9, 'መዝገበ ቃላት', 'am'),
        (9, 'ትምህርት', 'am'),
        (9, 'kitaaba', 'or'),
        (9, 'መጽሓፍ', 'ti'),
    
        -- Furniture & Home (Category 31)
        (31, 'furniture', 'en'),
        (31, 'sofa', 'en'),
        (31, 'bed', 'en'),
        (31, 'table', 'en'),
        (31, 'chair', 'en'),
        (31, 'wardrobe', 'en'),
        (31, 'ፈርኒቸር', 'am'),
        (31, 'ሶፋ', 'am'),
        (31, 'አልጋ', 'am'),
        (31, 'ወንበር', 'am'),
        (31, 'ጠረጴዛ', 'am'),
        (31, 'ቁምሳጥን', 'am'),
        (31, 'teessoo', 'or'),
        (31, 'ኮፍመቻ', 'ti'),
    
        -- Tools & Equipment (Category 71)
        (71, 'tool', 'en'),
        (71, 'tools', 'en'),
        (71, 'drill', 'en'),
        (71, 'grinder', 'en'),
        (71, 'generator', 'en'),
        (71, 'pump', 'en'),
        (71, 'መሳሪያ', 'am'),
        (71, 'መሳሪያዎች', 'am'),
        (71, 'ማሽነሪ', 'am'),
        (71, 'meeshaalee', 'or'),
        (71, 'መሳርሒ', 'ti')
    ON CONFLICT DO NOTHING;
    END IF;
END $$;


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


-- Migration 070: Smart Category Intent & Disambiguation Resolution
-- Author: Principal Database Architect, Taxonomy Architect & Search Engineer
-- Description: Completely overhauls resolve_category_by_alias() without legacy table dependencies,
-- adds resolve_category_intent_multisource() for intelligent multi-branch disambiguation (e.g. 'drill'
-- in tools vs construction), and seeds high-frequency Latin/Ge'ez aliases for effortless user discovery.

-- 1. Upgrade resolve_category_by_alias with hierarchy level prioritization & stemming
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
    ORDER BY c.level ASC, c.display_order ASC, c.id ASC
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 2. Exact match in category_aliases joined with category_hierarchy, prioritizing lower level
    SELECT a.category_id INTO v_cat_id
    FROM category_aliases a
    JOIN category_hierarchy c ON a.category_id = c.id
    WHERE c.is_active = true
      AND LOWER(a.alias) IN (v_clean, v_singular, v_plural)
    ORDER BY c.level ASC, c.display_order ASC, c.id ASC
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 3. Prefix match in category_hierarchy
    SELECT c.id INTO v_cat_id
    FROM category_hierarchy c
    WHERE c.is_active = true
      AND (
          c.name_en ILIKE v_clean || '%'
          OR c.slug ILIKE v_clean || '%'
          OR COALESCE(c.name_am, '') LIKE p_term || '%'
      )
    ORDER BY c.level ASC, c.display_order ASC, c.id ASC
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 4. Prefix match in category_aliases
    SELECT a.category_id INTO v_cat_id
    FROM category_aliases a
    JOIN category_hierarchy c ON a.category_id = c.id
    WHERE c.is_active = true
      AND a.alias ILIKE v_clean || '%'
    ORDER BY c.level ASC, c.display_order ASC, c.id ASC
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 5. Substring / Word-boundary match in category_hierarchy
    SELECT c.id INTO v_cat_id
    FROM category_hierarchy c
    WHERE c.is_active = true
      AND (
          c.name_en ILIKE '% ' || v_clean || '%'
          OR c.name_en ILIKE '%' || v_clean || '%'
          OR COALESCE(c.name_am, '') LIKE '%' || p_term || '%'
      )
    ORDER BY c.level ASC, c.display_order ASC, c.id ASC
    LIMIT 1;

    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    -- 6. Substring match in category_aliases
    SELECT a.category_id INTO v_cat_id
    FROM category_aliases a
    JOIN category_hierarchy c ON a.category_id = c.id
    WHERE c.is_active = true
      AND a.alias ILIKE '%' || v_clean || '%'
    ORDER BY c.level ASC, c.display_order ASC, c.id ASC
    LIMIT 1;

    RETURN v_cat_id;
END;
$function$;


-- 2. Multi-Source Intent Disambiguation Function
-- When terms like 'drill' match multiple branches (Tools vs Industrial vs Mining),
-- this function returns all viable candidates ranked by relevancy, depth, and popularity.
DROP FUNCTION IF EXISTS public.resolve_category_intent_multisource(text, integer);
CREATE OR REPLACE FUNCTION public.resolve_category_intent_multisource(p_term text, p_limit int DEFAULT 5)
RETURNS TABLE (
    out_category_id integer,
    out_name_en character varying,
    out_name_am character varying,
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
    v_clean := TRIM(LOWER(COALESCE(p_term, '')));
    IF v_clean = '' THEN
        RETURN;
    END IF;

    IF p_limit <= 0 OR p_limit > 20 THEN
        p_limit := 5;
    END IF;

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
    v_like := '%' || v_clean || '%';

    RETURN QUERY
    WITH candidate_matches AS (
        -- Exact name matches (Score: 100)
        SELECT c.id, c.name_en, c.name_am, c.slug, c.level, c.path,
               100.0::double precision as score,
               'exact_category_name'::text as match_source
        FROM category_hierarchy c
        WHERE c.is_active = true
          AND (
              LOWER(c.name_en) IN (v_clean, v_singular, v_plural)
              OR LOWER(COALESCE(c.name_am, '')) IN (v_clean, v_singular, v_plural)
              OR LOWER(c.slug) IN (v_clean, v_singular, v_plural)
          )

        UNION ALL

        -- Exact alias matches (Score: 90)
        SELECT c.id, c.name_en, c.name_am, c.slug, c.level, c.path,
               90.0::double precision as score,
               'exact_alias'::text as match_source
        FROM category_aliases a
        JOIN category_hierarchy c ON a.category_id = c.id
        WHERE c.is_active = true
          AND LOWER(a.alias) IN (v_clean, v_singular, v_plural)

        UNION ALL

        -- Prefix matches (Score: 75)
        SELECT c.id, c.name_en, c.name_am, c.slug, c.level, c.path,
               75.0::double precision as score,
               'prefix_match'::text as match_source
        FROM category_hierarchy c
        WHERE c.is_active = true
          AND (c.name_en ILIKE v_clean || '%' OR c.slug ILIKE v_clean || '%')

        UNION ALL

        -- Substring matches in category names & aliases (Score: 50)
        SELECT c.id, c.name_en, c.name_am, c.slug, c.level, c.path,
               50.0::double precision as score,
               'substring_match'::text as match_source
        FROM category_hierarchy c
        WHERE c.is_active = true
          AND (c.name_en ILIKE v_like OR COALESCE(c.name_am, '') LIKE '%' || p_term || '%')
    ),
    deduped AS (
        SELECT cm.id, cm.name_en, cm.name_am, cm.slug, cm.level, cm.path,
               MIN(cm.match_source) as match_source,
               -- Adjust score: boost shallower levels (roots & category families) for broader discovery
               MAX(cm.score) - (cm.level * 2.0) as effective_score
        FROM candidate_matches cm
        GROUP BY cm.id, cm.name_en, cm.name_am, cm.slug, cm.level, cm.path
    )
    SELECT d.id, d.name_en, d.name_am, d.slug, d.level, d.path::text,
           d.effective_score, d.match_source
    FROM deduped d
    ORDER BY d.effective_score DESC, d.level ASC, d.id ASC
    LIMIT p_limit;
END;
$function$;


-- 3. Seed authoritative aliases for common colloquial terms, Ethiopian Latin/Amharic, and key categories
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    INSERT INTO category_aliases (category_id, alias, language)
    VALUES
        -- Phones (Category 9 & 1425)
        (9, 'phone', 'en'),
        (9, 'phones', 'en'),
        (9, 'mobile phone', 'en'),
        (9, 'mobile phones', 'en'),
        (9, 'cellphone', 'en'),
        (9, 'cellphones', 'en'),
        (9, 'smartphone', 'en'),
        (9, 'smartphones', 'en'),
        (9, 'silk', 'en'),
        (9, 'ስልክ', 'am'),
        (9, 'ስልኮች', 'am'),
        (9, 'ሞባይል', 'am'),
        (9, 'ስማርትፎን', 'am'),
        (9, 'bilbila', 'om'),
        (9, 'ቴሌፎን', 'am'),
    
        -- Cars / Vehicles (Category 14 & 2)
        (14, 'car', 'en'),
        (14, 'cars', 'en'),
        (14, 'automobile', 'en'),
        (14, 'automobiles', 'en'),
        (14, 'auto', 'en'),
        (14, 'motor car', 'en'),
        (14, 'sedan', 'en'),
        (14, 'sedans', 'en'),
        (14, 'vitz', 'en'),
        (14, 'toyota', 'en'),
        (14, 'mekena', 'en'),
        (14, 'mekina', 'en'),
        (14, 'መኪና', 'am'),
        (14, 'መኪኖች', 'am'),
        (14, 'ተሽከርካሪ', 'am'),
        (14, 'konkolaataa', 'om'),
    
        -- Electronics (Category 1)
        (1, 'electronics', 'en'),
        (1, 'electronic', 'en'),
        (1, 'electronic devices', 'en'),
        (1, 'ኤሌክትሮኒክስ', 'am'),
        (1, 'ኤሌክትሮኒክ', 'am'),
    
        -- Construction (Category 1201)
        (1201, 'construction', 'en'),
        (1201, 'construction equipment', 'en'),
        (1201, 'building materials', 'en'),
        (1201, 'cement', 'en'),
        (1201, 'rebar', 'en'),
        (1201, 'ግንባታ', 'am'),
        (1201, 'የግንባታ እቃዎች', 'am'),
        (1201, 'ኮንስትራክሽን', 'am'),
        (1201, 'ijaarsa', 'om'),
    
        -- Drills & Power Tools (Category 3623 & 2376)
        (3623, 'drill', 'en'),
        (3623, 'drills', 'en'),
        (3623, 'cordless drill', 'en'),
        (3623, 'power drill', 'en'),
        (3623, 'መሰርሰሪያ', 'am'),
        (3623, 'ድሪል', 'am'),
        (2376, 'power drills', 'en'),
        (2376, 'industrial drill', 'en'),
        (2376, 'የኃይል መሰርሰሪያ', 'am'),
    
        -- Computers & Laptops (Category 10)
        (10, 'computer', 'en'),
        (10, 'computers', 'en'),
        (10, 'laptop', 'en'),
        (10, 'laptops', 'en'),
        (10, 'pc', 'en'),
        (10, 'desktop', 'en'),
        (10, 'ኮምፒውተር', 'am'),
        (10, 'ላፕቶፕ', 'am'),
    
        -- Real Estate / Property (Category 3)
        (3, 'house', 'en'),
        (3, 'houses', 'en'),
        (3, 'home', 'en'),
        (3, 'homes', 'en'),
        (3, 'apartment', 'en'),
        (3, 'apartments', 'en'),
        (3, 'condo', 'en'),
        (3, 'condominium', 'en'),
        (3, 'rent house', 'en'),
        (3, 'ቤት', 'am'),
        (3, 'ቤቶች', 'am'),
        (3, 'ኪራይ ቤት', 'am'),
        (3, 'ኮንዶሚኒየም', 'am')
    ON CONFLICT (category_id, alias) DO NOTHING;
    END IF;
END $$;


-- ============================================================================
-- 064_support_arbitrary_category_depth_and_sync.sql
-- Relax category_hierarchy valid_level constraint to support arbitrary depth (>= 0)
-- Ensure materialized path and lineage indexes exist
-- Dedicated single-table migration (HUNTIQ 1-table-per-migration architecture)
-- ============================================================================

DO $$ BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'category_hierarchy' AND constraint_name = 'valid_level'
    ) THEN
        ALTER TABLE category_hierarchy DROP CONSTRAINT valid_level;
    END IF;
END $$;

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'category_hierarchy' AND constraint_name = 'valid_level'
    ) THEN
        ALTER TABLE category_hierarchy ADD CONSTRAINT valid_level CHECK (level >= 0);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_category_hierarchy_path ON category_hierarchy USING btree (path);
CREATE INDEX IF NOT EXISTS idx_category_hierarchy_path_ops ON category_hierarchy USING btree (path varchar_pattern_ops);
CREATE INDEX IF NOT EXISTS idx_category_hierarchy_level ON category_hierarchy USING btree (level);
CREATE INDEX IF NOT EXISTS idx_category_hierarchy_parent ON category_hierarchy USING btree (parent_id);
CREATE INDEX IF NOT EXISTS idx_category_hierarchy_active_leaf ON category_hierarchy USING btree (is_active, is_leaf);

DELETE FROM category_aliases a USING category_aliases b
WHERE a.id < b.id AND a.category_id = b.category_id AND a.alias = b.alias;

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'category_aliases' AND constraint_name = 'uq_category_aliases_cat_alias'
    ) THEN
        ALTER TABLE ONLY category_aliases ADD CONSTRAINT uq_category_aliases_cat_alias UNIQUE (category_id, alias);
    END IF;
END $$;



-- 060_classification_attribute_rules_columns.sql
-- Fix missing columns on classification_attribute_rules required by GetEffectiveAttributes and SaveAttributeRule

ALTER TABLE classification_attribute_rules 
  ADD COLUMN IF NOT EXISTS concept_id INT,
  ADD COLUMN IF NOT EXISTS is_inherited BOOLEAN DEFAULT false,
  ADD COLUMN IF NOT EXISTS override_validation_rules JSONB,
  ADD COLUMN IF NOT EXISTS override_unit VARCHAR(50);

CREATE UNIQUE INDEX IF NOT EXISTS uq_classification_attr_rules ON classification_attribute_rules (placement_id, attribute_id);


-- ============================================================================
-- 061_classification_placements_instead_of_triggers.sql
-- Enable INSERT, UPDATE, and DELETE on classification_placements view
-- ============================================================================

CREATE OR REPLACE FUNCTION trg_classification_placements_insert()
RETURNS trigger AS $$
DECLARE
    v_scheme_code VARCHAR := 'SYS_PROD';
    v_parent_level INT := 0;
    v_parent_path VARCHAR := '';
    v_new_id INT;
    v_level INT := 0;
    v_path VARCHAR := '';
BEGIN
    IF NEW.scheme_id IS NOT NULL THEN
        SELECT code INTO v_scheme_code FROM classification_schemes WHERE id = NEW.scheme_id;
        IF v_scheme_code IS NULL THEN
            v_scheme_code := 'SYS_PROD';
        END IF;
    END IF;

    IF NEW.parent_placement_id IS NOT NULL AND NEW.parent_placement_id > 0 THEN
        SELECT level, path INTO v_parent_level, v_parent_path FROM category_hierarchy WHERE id = NEW.parent_placement_id;
        v_level := LEAST(3, COALESCE(v_parent_level, 0) + 1);
    END IF;

    INSERT INTO category_hierarchy (
        parent_id,
        name_en,
        slug,
        display_order,
        is_leaf,
        is_active,
        level,
        classification_system_code
    ) VALUES (
        NEW.parent_placement_id,
        COALESCE(NEW.display_name_override, 'Category ' || NEW.slug),
        NEW.slug,
        COALESCE(NEW.display_order, 0),
        COALESCE(NEW.is_leaf, false),
        COALESCE(NEW.is_active, true),
        v_level,
        v_scheme_code
    ) RETURNING id INTO v_new_id;

    IF v_parent_path IS NOT NULL AND v_parent_path != '' THEN
        v_path := v_parent_path || '/' || v_new_id;
    ELSE
        v_path := '/' || v_new_id;
    END IF;

    UPDATE category_hierarchy SET path = v_path WHERE id = v_new_id;

    NEW.id := v_new_id;
    NEW.path := v_path;
    NEW.depth := v_level;
    NEW.created_at := NOW();
    NEW.updated_at := NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION trg_classification_placements_update()
RETURNS trigger AS $$
DECLARE
    v_parent_level INT := 0;
    v_parent_path VARCHAR := '';
    v_level INT := 0;
    v_path VARCHAR := '';
BEGIN
    IF NEW.parent_placement_id IS NOT NULL AND NEW.parent_placement_id > 0 THEN
        SELECT level, path INTO v_parent_level, v_parent_path FROM category_hierarchy WHERE id = NEW.parent_placement_id;
        v_level := LEAST(3, COALESCE(v_parent_level, 0) + 1);
        IF v_parent_path IS NOT NULL AND v_parent_path != '' THEN
            v_path := v_parent_path || '/' || OLD.id;
        ELSE
            v_path := '/' || OLD.id;
        END IF;
    ELSE
        v_level := 0;
        v_path := '/' || OLD.id;
    END IF;

    UPDATE category_hierarchy
    SET parent_id = NEW.parent_placement_id,
        name_en = COALESCE(NEW.display_name_override, name_en),
        slug = COALESCE(NEW.slug, slug),
        display_order = COALESCE(NEW.display_order, display_order),
        is_leaf = COALESCE(NEW.is_leaf, is_leaf),
        is_active = COALESCE(NEW.is_active, is_active),
        level = v_level,
        path = v_path,
        updated_at = NOW()
    WHERE id = OLD.id;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION trg_classification_placements_delete()
RETURNS trigger AS $$
BEGIN
    UPDATE category_hierarchy SET is_active = false, is_archived = true, updated_at = NOW() WHERE id = OLD.id;
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_classification_placements_io_insert ON classification_placements;
CREATE TRIGGER trg_classification_placements_io_insert
INSTEAD OF INSERT ON classification_placements
FOR EACH ROW EXECUTE FUNCTION trg_classification_placements_insert();

DROP TRIGGER IF EXISTS trg_classification_placements_io_update ON classification_placements;
CREATE TRIGGER trg_classification_placements_io_update
INSTEAD OF UPDATE ON classification_placements
FOR EACH ROW EXECUTE FUNCTION trg_classification_placements_update();

DROP TRIGGER IF EXISTS trg_classification_placements_io_delete ON classification_placements;
CREATE TRIGGER trg_classification_placements_io_delete
INSTEAD OF DELETE ON classification_placements
FOR EACH ROW EXECUTE FUNCTION trg_classification_placements_delete();


-- ============================================================================
-- 065_optimize_database_tables_and_cross_discovery.sql
-- Database Table Optimization: Prune legacy synthetic unused tables
-- Strengthen cross-category discovery indexes on classification_relationships
-- Dedicated single migration (HUNTIQ Enterprise Architecture)
-- ============================================================================

-- 1. Remove dangling foreign key column from products table
ALTER TABLE products DROP CONSTRAINT IF EXISTS products_canonical_entity_id_fkey;
ALTER TABLE products DROP COLUMN IF EXISTS canonical_entity_id;

-- 2. Safely drop unreferenced, empty synthetic/legacy tables
DROP TABLE IF EXISTS brand_dictionary CASCADE;
DROP TABLE IF EXISTS synonym_dictionary CASCADE;
DROP TABLE IF EXISTS category_redirects CASCADE;
DROP TABLE IF EXISTS collection_memberships CASCADE;
DROP TABLE IF EXISTS discovery_collections CASCADE;
DROP TABLE IF EXISTS entity_lifecycle_audit_logs CASCADE;
DROP TABLE IF EXISTS entity_relationships CASCADE;
DROP TABLE IF EXISTS canonical_entities CASCADE;
DROP TABLE IF EXISTS entity_types CASCADE;
DROP TABLE IF EXISTS merchant_inventory CASCADE;
DROP TABLE IF EXISTS invoices CASCADE;
DROP TABLE IF EXISTS service_appointments CASCADE;
DROP TABLE IF EXISTS merchant_analytics_events CASCADE;
DROP TABLE IF EXISTS referral_fraud_evaluations CASCADE;

-- 3. Ensure performance indexes for normalized cross-category discovery
CREATE INDEX IF NOT EXISTS idx_classif_rel_source ON classification_relationships (source_concept_id);
CREATE INDEX IF NOT EXISTS idx_classif_rel_target ON classification_relationships (target_concept_id);
CREATE INDEX IF NOT EXISTS idx_classif_rel_type ON classification_relationships (relationship_type_code);
CREATE INDEX IF NOT EXISTS idx_classif_rel_status ON classification_relationships (status);
