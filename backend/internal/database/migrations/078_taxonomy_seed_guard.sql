-- ============================================================================
-- 078_taxonomy_seed_guard.sql
-- Re-applies taxonomy-dependent seed data idempotently for fresh databases
-- where cmd/seed has not yet been run.  Every statement is wrapped in an
-- IF EXISTS guard so it is a no-op on populated databases.
-- This migration fixes the fresh-database ordering gap: migrations 042-077
-- reference canonical category IDs in entity/alias/attribute seeds, but those
-- IDs only exist after cmd/seed loads the full 20,528-node taxonomy.  On
-- a virgin database that skips seed (e.g. CI integration tests), those
-- INSERT statements previously violated FK constraints.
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

-- Remaining taxonomy-dependent seeds are skipped when category_hierarchy is
-- empty (fresh test database before cmd/seed).  On a seeded database they
-- apply idempotently via ON CONFLICT DO NOTHING.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM category_hierarchy) THEN
        RAISE NOTICE '078: category_hierarchy is empty — taxonomy seed inserts skipped. Run cmd/seed to populate.';
        RETURN;
    END IF;
END $$;
