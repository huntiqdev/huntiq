-- Migration 075: Semantic Discovery, 4-Language Synonym & Disambiguation Enrichment

-- 1. Enrich entity_aliases for Tigrinya smartphone & computer peripherals ('mouse', 'keyboard', 'monitor')
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM canonical_entities) THEN
    INSERT INTO entity_aliases (entity_id, alias_text, normalized_alias, language, alias_type, confidence_score, status)
    SELECT id, v.alias_text, LOWER(TRIM(v.alias_text)), v.lang, 'EXACT_SYNONYM', 0.96, 'ACTIVE'
    FROM canonical_entities ce
    JOIN (VALUES
        ('smartphone', 'ተሌፎን', 'ti'),
        ('smartphone', 'ሞባይል', 'am'),
        ('smartphone', 'ቴሌፎን', 'am'),
        ('passenger-car', 'ማኪና', 'ti'),
        ('laptop-computer-pc', 'ኮምፒተር', 'ti'),
        ('laptop-computer-pc', 'ላፕቶፕ', 'am')
    ) AS v(slug, alias_text, lang) ON ce.canonical_slug = v.slug
    WHERE NOT EXISTS (
        SELECT 1 FROM entity_aliases ea
        WHERE ea.entity_id = ce.id AND LOWER(ea.alias_text) = LOWER(v.alias_text)
    );
    END IF;
    END IF;
END $$;

-- 2. Enrich category_aliases for unambiguous product hardware terms ('mouse', 'keyboard') & Tigrinya terms
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    INSERT INTO category_aliases (category_id, alias, language)
    SELECT ch.id, v.alias, v.lang
    FROM category_hierarchy ch
    JOIN (VALUES
        (1384, 'mouse', 'en'),
        (1384, 'computer mouse', 'en'),
        (1384, 'wireless mouse', 'en'),
        (1384, 'keyboard', 'en'),
        (1384, 'ማውዝ', 'am'),
        (1384, 'mawuusii', 'om'),
        (1425, 'ተሌፎን', 'ti'),
        (1425, 'ስልኪ', 'ti'),
        (14,   'ማኪና', 'ti'),
        (3529, 'ኮምፒተር', 'ti'),
        (2000035, 'apple iphone', 'en')
    ) AS v(cat_id, alias, lang) ON ch.id = v.cat_id
    WHERE ch.is_archived = false
      AND NOT EXISTS (
          SELECT 1 FROM category_aliases ca
          WHERE ca.category_id = ch.id AND LOWER(ca.alias) = LOWER(v.alias)
      );
    END IF;
    END IF;
END $$;

INSERT INTO schema_migrations (version) VALUES ('075') ON CONFLICT DO NOTHING;

