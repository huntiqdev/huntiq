-- ============================================================================
-- 078_taxonomy_seed_guard.sql
-- Ensures baseline classification schemes and relationship types are present.
-- It also reconciles relationship type columns for installations where this
-- table existed before migration 042; CREATE TABLE IF NOT EXISTS does not
-- update the shape of a pre-existing table. Run cmd/seed to load the full
-- category taxonomy on a fresh database.
-- ============================================================================

-- Classification scheme baseline (idempotent — 042 already inserts these but
-- guard here for migrations that reference schemes by ID).
INSERT INTO classification_schemes (code, name_en, description, is_system)
VALUES
    ('SYS_PROD','Physical Products','Sale and rent of physical goods',TRUE),
    ('SYS_SRV', 'Services',         'Professional and commercial services',TRUE),
    ('SYS_EMP', 'Employment',        'Job and career opportunities',TRUE),
    ('SYS_GIG', 'Gigs',              'Short-term freelance engagements',TRUE),
    ('SYS_MED', 'Health',            'Medical and health listings',TRUE),
    ('SYS_OPP', 'Opportunities',     'Tenders and business opportunities',TRUE),
    ('SYS_PRM', 'Premium Announcements','Premium announcement placements',TRUE)
ON CONFLICT (code) DO NOTHING;

-- Older installations may already have this table from an earlier schema
-- variant. CREATE TABLE IF NOT EXISTS in migration 042 does not add columns
-- when that table exists, so reconcile the columns consumed by the API here.
ALTER TABLE classification_relationship_types
    ADD COLUMN IF NOT EXISTS name VARCHAR(120),
    ADD COLUMN IF NOT EXISTS description TEXT,
    ADD COLUMN IF NOT EXISTS is_directed BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS inverse_type_code VARCHAR(60),
    ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;

UPDATE classification_relationship_types
SET name = CASE code
    WHEN 'same_as' THEN 'Same concept'
    WHEN 'broader' THEN 'Broader concept'
    WHEN 'narrower' THEN 'Narrower concept'
    WHEN 'related_to' THEN 'Related concept'
    WHEN 'part_of' THEN 'Part of'
    WHEN 'has_part' THEN 'Has part'
    ELSE code
END
WHERE name IS NULL OR BTRIM(name) = '';

UPDATE classification_relationship_types
SET is_directed = COALESCE(is_directed, TRUE),
    is_active = COALESCE(is_active, TRUE)
WHERE is_directed IS NULL OR is_active IS NULL;

ALTER TABLE classification_relationship_types
    ALTER COLUMN name SET NOT NULL,
    ALTER COLUMN is_directed SET DEFAULT TRUE,
    ALTER COLUMN is_directed SET NOT NULL,
    ALTER COLUMN is_active SET DEFAULT TRUE,
    ALTER COLUMN is_active SET NOT NULL;

-- Relationship type baseline (idempotent).
INSERT INTO classification_relationship_types (code, name, is_directed, inverse_type_code)
VALUES
    ('same_as',    'Same concept',    FALSE, NULL),
    ('broader',    'Broader concept', TRUE,  'narrower'),
    ('narrower',   'Narrower concept',TRUE,  'broader'),
    ('related_to', 'Related concept', FALSE, NULL),
    ('part_of',    'Part of',         TRUE,  'has_part'),
    ('has_part',   'Has part',        TRUE,  'part_of')
ON CONFLICT (code) DO NOTHING;

-- Warn when the full category taxonomy has not yet been loaded.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM category_hierarchy) THEN
        RAISE NOTICE '078: category_hierarchy is empty. Run cmd/seed to populate the taxonomy.';
    END IF;
END $$;
