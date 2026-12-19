-- Align the tourism family with the canonical nested taxonomy source.
-- Keep stable category IDs and the existing tourism-travel family slug.

UPDATE category_hierarchy AS category
SET name_en = changes.name_en, updated_at = NOW()
FROM (VALUES
    (3162, 'Eco & Adventure Tourism'),
    (3167, 'Heritage & Cultural Tourism'),
    (3177, 'Pilgrimage & Religious Tourism')
) AS changes(id, name_en)
WHERE category.id = changes.id;

UPDATE category_hierarchy
SET is_active = false, is_archived = true, updated_at = NOW()
WHERE id IN (1013014, 1013342, 1013343, 1013344, 1013345, 1013346, 1013347, 1013348)
  AND (is_active = true OR is_archived = false);

-- Preserve the shorter incoming root slug without changing the stable canonical slug.
INSERT INTO category_redirects (source_slug, destination_id, redirect_type, reason)
SELECT 'tourism', 3161, 'PERMANENT', 'Short tourism family slug resolves to the stable tourism-travel category'
WHERE EXISTS (SELECT 1 FROM category_hierarchy WHERE id = 3161)
  AND NOT EXISTS (
      SELECT 1 FROM category_redirects WHERE LOWER(source_slug) = 'tourism'
  );

-- The taxonomy source uses untagged aliases; match the existing importer convention.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    INSERT INTO category_aliases (category_id, alias, language)
    VALUES
        (3161, 'Tourism & Travel', 'en'),
        (3161, 'Travel', 'en'),
        (3161, 'ቱሪዝምና ጉዞ', 'en'),
        (3161, 'ቱሪዝምን ጉዕዞን', 'en'),
        (3161, 'Tourism', 'en'),
        (3162, 'Adventure Tourism', 'en'),
        (3162, 'Eco & Adventure Tourism', 'en'),
        (3162, 'ኢኮን ጀብደን ቱሪዝምን', 'en'),
        (3162, 'የኢኮና ጀብዱ ቱሪዝም', 'en'),
        (3163, 'Bale', 'en'),
        (3164, 'Danakil', 'en'),
        (3165, 'Simien', 'en'),
        (3166, 'Trekking', 'en'),
        (3167, 'Cultural Tourism', 'en'),
        (3167, 'Heritage & Cultural Tourism', 'en'),
        (3167, 'ቱሪዝም ቅርስን ባህልን', 'en'),
        (3167, 'የቅርስና የባህል ቱሪዝም', 'en'),
        (3168, 'Axum', 'en'),
        (3169, 'Gondar', 'en'),
        (3170, 'Lalibela', 'en'),
        (3171, 'Omo', 'en'),
        (3176, 'Wellness', 'en'),
        (3177, 'Pilgrimage & Religious Tourism', 'en'),
        (3177, 'Religious Tourism', 'en'),
        (3178, 'Hajj', 'en'),
        (3182, 'Reservation Services', 'en'),
        (3182, 'Ticketing & Reservation Services', 'en'),
        (3182, 'ኣገልግሎት ቲኬትን ምዕጻንን', 'en'),
        (3182, 'የቲኬትና የቦታ ማስያዣ አገልግሎት', 'en'),
        (3187, 'Tour Packages & Services', 'en'),
        (3187, 'የጉዞ ጥቅሎችና አገልግሎት', 'en'),
        (3187, 'ጥቅሎታትን ኣገልግሎትን ጉዕዞ', 'en'),
        (3196, 'Visa', 'en')
    ON CONFLICT (category_id, alias) DO NOTHING;
    END IF;
    END IF;
END $$;

INSERT INTO schema_migrations (version) VALUES ('076') ON CONFLICT DO NOTHING;

