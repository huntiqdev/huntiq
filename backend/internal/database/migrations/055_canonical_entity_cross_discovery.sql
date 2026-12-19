-- ============================================================================
-- 069_canonical_entity_cross_discovery.sql
-- Cross-Category Discovery via Canonical Entities
--
-- PURPOSE:
--   When a user browses "Construction", they should also see power tools.
--   When they browse "Industrial", they should also see generators and pumps.
--   This migration seeds entity_relationships rows that define those discovery
--   paths. The products table already has canonical_entity_id. The query in
--   product_repo.go uses these rows to expand browse results automatically.
--
-- SAFE: Additive only. No tables dropped, no data deleted.
-- RUN ONCE after 068_category_system_fixes.sql
-- ============================================================================

-- ============================================================================
-- STEP 1: Helper function to look up a canonical_entity id by slug safely.
--         Returns NULL if the entity doesn't exist (prevents FK failures).
-- ============================================================================
CREATE OR REPLACE FUNCTION _get_entity_id(p_slug text)
RETURNS integer LANGUAGE sql STABLE AS $$
  SELECT id FROM canonical_entities WHERE canonical_slug = p_slug LIMIT 1;
$$;

-- ============================================================================
-- STEP 2: Helper function to look up a category id by slug safely.
-- ============================================================================
CREATE OR REPLACE FUNCTION _get_cat_id(p_slug text)
RETURNS integer LANGUAGE sql STABLE AS $$
  SELECT id FROM category_hierarchy WHERE slug = p_slug AND is_active = true LIMIT 1;
$$;

-- ============================================================================
-- STEP 3: Seed canonical entity relationship discovery paths.
--
-- Format: (source_entity_slug, target_category_slug, relationship_type)
-- relationship_type values used here:
--   DISCOVERABLE_THROUGH  — product appears when browsing that category chip
--   USED_IN_INDUSTRY      — product is commonly used in that industry
--
-- Only insert if both the entity and category exist. ON CONFLICT DO NOTHING
-- prevents failures on re-runs.
-- ============================================================================

DO $$
DECLARE
  v_ent  integer;
  v_cat  integer;

  -- (entity_slug, category_slug, relationship_type)
  relations text[][] := ARRAY[

    -- ── Power Tools ──────────────────────────────────────────────────────────
    -- A drill filed under "Tools" should appear in Construction, Industrial, Garage
    ARRAY['power-drill',        'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['power-drill',        'industrial-manufacturing',    'USED_IN_INDUSTRY'],
    ARRAY['power-drill',        'vehicles',                    'DISCOVERABLE_THROUGH'],  -- garage/auto workshop
    ARRAY['power-drill',        'electronics',                 'DISCOVERABLE_THROUGH'],  -- some list under electronics tools

    ARRAY['angle-grinder',      'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['angle-grinder',      'industrial-manufacturing',    'USED_IN_INDUSTRY'],
    ARRAY['angle-grinder',      'vehicles',                    'DISCOVERABLE_THROUGH'],

    ARRAY['welding-machine',    'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['welding-machine',    'industrial-manufacturing',    'USED_IN_INDUSTRY'],
    ARRAY['welding-machine',    'vehicles',                    'DISCOVERABLE_THROUGH'],

    ARRAY['circular-saw',       'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['circular-saw',       'industrial-manufacturing',    'USED_IN_INDUSTRY'],
    ARRAY['circular-saw',       'furniture-furnishings',       'USED_IN_INDUSTRY'],

    ARRAY['jigsaw-tool',        'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['jigsaw-tool',        'furniture-furnishings',       'USED_IN_INDUSTRY'],

    ARRAY['air-compressor',     'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['air-compressor',     'industrial-manufacturing',    'USED_IN_INDUSTRY'],
    ARRAY['air-compressor',     'vehicles',                    'DISCOVERABLE_THROUGH'],

    -- ── Generators & Power ───────────────────────────────────────────────────
    ARRAY['generator',          'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['generator',          'industrial-manufacturing',    'USED_IN_INDUSTRY'],
    ARRAY['generator',          'agriculture',                 'USED_IN_INDUSTRY'],
    ARRAY['generator',          'energy-utilities',            'DISCOVERABLE_THROUGH'],

    ARRAY['solar-panel',        'energy-utilities',            'DISCOVERABLE_THROUGH'],
    ARRAY['solar-panel',        'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['solar-panel',        'agriculture',                 'USED_IN_INDUSTRY'],

    ARRAY['inverter',           'energy-utilities',            'DISCOVERABLE_THROUGH'],
    ARRAY['inverter',           'electronics',                 'DISCOVERABLE_THROUGH'],
    ARRAY['inverter',           'construction-infrastructure', 'DISCOVERABLE_THROUGH'],

    -- ── Water & Pumps ─────────────────────────────────────────────────────────
    ARRAY['water-pump',         'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['water-pump',         'agriculture',                 'USED_IN_INDUSTRY'],
    ARRAY['water-pump',         'industrial-manufacturing',    'USED_IN_INDUSTRY'],

    ARRAY['submersible-pump',   'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['submersible-pump',   'agriculture',                 'USED_IN_INDUSTRY'],

    -- ── Agricultural Equipment ────────────────────────────────────────────────
    ARRAY['tractor',            'agriculture',                 'DISCOVERABLE_THROUGH'],
    ARRAY['tractor',            'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['tractor',            'industrial-manufacturing',    'USED_IN_INDUSTRY'],

    ARRAY['irrigation-system',  'agriculture',                 'DISCOVERABLE_THROUGH'],
    ARRAY['irrigation-system',  'construction-infrastructure', 'DISCOVERABLE_THROUGH'],

    ARRAY['seed-planter',       'agriculture',                 'DISCOVERABLE_THROUGH'],

    ARRAY['grain-mill',         'agriculture',                 'DISCOVERABLE_THROUGH'],
    ARRAY['grain-mill',         'food-beverage',               'USED_IN_INDUSTRY'],
    ARRAY['grain-mill',         'industrial-manufacturing',    'USED_IN_INDUSTRY'],

    -- ── Vehicles & Auto Parts ─────────────────────────────────────────────────
    ARRAY['car-battery',        'vehicles',                    'DISCOVERABLE_THROUGH'],
    ARRAY['car-battery',        'electronics',                 'DISCOVERABLE_THROUGH'],

    ARRAY['car-tyre',           'vehicles',                    'DISCOVERABLE_THROUGH'],
    ARRAY['car-tyre',           'construction-infrastructure', 'USED_IN_INDUSTRY'],  -- heavy equipment tyres

    ARRAY['engine-oil',         'vehicles',                    'DISCOVERABLE_THROUGH'],
    ARRAY['engine-oil',         'industrial-manufacturing',    'USED_IN_INDUSTRY'],

    ARRAY['motorcycle',         'vehicles',                    'DISCOVERABLE_THROUGH'],
    ARRAY['motorcycle',         'agriculture',                 'DISCOVERABLE_THROUGH'],  -- farm motorbikes

    -- ── CCTV / Security ───────────────────────────────────────────────────────
    ARRAY['cctv-camera',        'electronics',                 'DISCOVERABLE_THROUGH'],
    ARRAY['cctv-camera',        'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['cctv-camera',        'property-real-estate',        'DISCOVERABLE_THROUGH'],

    -- ── Computers & Networking ────────────────────────────────────────────────
    ARRAY['laptop',             'computing-it',                'DISCOVERABLE_THROUGH'],
    ARRAY['laptop',             'electronics',                 'DISCOVERABLE_THROUGH'],

    ARRAY['networking-switch',  'computing-it',                'DISCOVERABLE_THROUGH'],
    ARRAY['networking-switch',  'electronics',                 'DISCOVERABLE_THROUGH'],
    ARRAY['networking-switch',  'construction-infrastructure', 'USED_IN_INDUSTRY'],  -- building wiring projects

    ARRAY['printer',            'computing-it',                'DISCOVERABLE_THROUGH'],
    ARRAY['printer',            'electronics',                 'DISCOVERABLE_THROUGH'],
    ARRAY['printer',            'office-workplace-supplies',   'DISCOVERABLE_THROUGH'],

    -- ── Refrigeration & Food Equipment ───────────────────────────────────────
    ARRAY['refrigerator',       'home-appliances-kitchenware', 'DISCOVERABLE_THROUGH'],
    ARRAY['refrigerator',       'food-beverage',               'USED_IN_INDUSTRY'],

    ARRAY['chest-freezer',      'home-appliances-kitchenware', 'DISCOVERABLE_THROUGH'],
    ARRAY['chest-freezer',      'food-beverage',               'USED_IN_INDUSTRY'],
    ARRAY['chest-freezer',      'agriculture',                 'USED_IN_INDUSTRY'],

    ARRAY['industrial-oven',    'food-beverage',               'DISCOVERABLE_THROUGH'],
    ARRAY['industrial-oven',    'industrial-manufacturing',    'USED_IN_INDUSTRY'],

    -- ── Medical & Health ──────────────────────────────────────────────────────
    ARRAY['blood-pressure-monitor', 'home-appliances-kitchenware', 'DISCOVERABLE_THROUGH'],
    ARRAY['blood-pressure-monitor', 'beauty-personal-care',    'DISCOVERABLE_THROUGH'],

    ARRAY['ultrasound-machine', 'industrial-manufacturing',    'USED_IN_INDUSTRY'],
    ARRAY['ultrasound-machine', 'construction-infrastructure', 'USED_IN_INDUSTRY'],  -- pipe/structural scanning

    -- ── Construction Materials & Equipment ───────────────────────────────────
    ARRAY['cement-mixer',       'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['cement-mixer',       'industrial-manufacturing',    'USED_IN_INDUSTRY'],

    ARRAY['scaffolding',        'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['scaffolding',        'industrial-manufacturing',    'USED_IN_INDUSTRY'],

    ARRAY['ladder',             'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['ladder',             'industrial-manufacturing',    'USED_IN_INDUSTRY'],
    ARRAY['ladder',             'home-appliances-kitchenware', 'DISCOVERABLE_THROUGH'],

    ARRAY['excavator',          'construction-infrastructure', 'DISCOVERABLE_THROUGH'],
    ARRAY['excavator',          'mining-extractive',           'USED_IN_INDUSTRY'],
    ARRAY['excavator',          'agriculture',                 'USED_IN_INDUSTRY'],

    -- ── Textiles & Sewing ─────────────────────────────────────────────────────
    ARRAY['sewing-machine',     'textiles-fabrics',            'DISCOVERABLE_THROUGH'],
    ARRAY['sewing-machine',     'clothing-apparel',            'USED_IN_INDUSTRY'],
    ARRAY['sewing-machine',     'industrial-manufacturing',    'USED_IN_INDUSTRY'],

    -- ── Chemicals & Cleaning ──────────────────────────────────────────────────
    ARRAY['cleaning-chemicals', 'chemicals-raw-materials',     'DISCOVERABLE_THROUGH'],
    ARRAY['cleaning-chemicals', 'construction-infrastructure', 'USED_IN_INDUSTRY'],
    ARRAY['cleaning-chemicals', 'home-appliances-kitchenware', 'DISCOVERABLE_THROUGH'],

    ARRAY['fertilizer',         'agriculture',                 'DISCOVERABLE_THROUGH'],
    ARRAY['fertilizer',         'chemicals-raw-materials',     'DISCOVERABLE_THROUGH'],

    -- ── Furniture & Office ────────────────────────────────────────────────────
    ARRAY['office-chair',       'furniture-furnishings',       'DISCOVERABLE_THROUGH'],
    ARRAY['office-chair',       'office-workplace-supplies',   'DISCOVERABLE_THROUGH'],

    ARRAY['metal-shelving',     'furniture-furnishings',       'DISCOVERABLE_THROUGH'],
    ARRAY['metal-shelving',     'industrial-manufacturing',    'USED_IN_INDUSTRY'],
    ARRAY['metal-shelving',     'office-workplace-supplies',   'DISCOVERABLE_THROUGH'],

    -- ── Camera & Photography ──────────────────────────────────────────────────
    ARRAY['dslr-camera',        'electronics',                 'DISCOVERABLE_THROUGH'],
    ARRAY['dslr-camera',        'arts-culture-heritage',       'DISCOVERABLE_THROUGH'],
    ARRAY['dslr-camera',        'entertainment-recreation',    'DISCOVERABLE_THROUGH'],

    ARRAY['drone',              'electronics',                 'DISCOVERABLE_THROUGH'],
    ARRAY['drone',              'construction-infrastructure', 'USED_IN_INDUSTRY'],
    ARRAY['drone',              'agriculture',                 'USED_IN_INDUSTRY'],
    ARRAY['drone',              'arts-culture-heritage',       'DISCOVERABLE_THROUGH'],

    -- ── Footwear (sports cross-lists) ─────────────────────────────────────────
    ARRAY['footwear-shoes',     'footwear-leather',            'DISCOVERABLE_THROUGH'],
    ARRAY['footwear-shoes',     'sports-fitness',              'DISCOVERABLE_THROUGH'],
    ARRAY['footwear-shoes',     'clothing-apparel',            'DISCOVERABLE_THROUGH']

  ];
  r text[];

BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
  FOREACH r SLICE 1 IN ARRAY relations LOOP
    v_ent := _get_entity_id(r[1]);
    v_cat := _get_cat_id(r[2]);

    IF v_ent IS NULL OR v_cat IS NULL THEN
      -- Entity or category doesn't exist in this DB yet — skip silently.
      CONTINUE;
    END IF;

    INSERT INTO entity_relationships (
      source_entity_id,
      target_category_id,
      relationship_type,
      status
    ) VALUES (
      v_ent,
      v_cat,
      r[3],
      'ACTIVE'
    )
    ON CONFLICT DO NOTHING;

  END LOOP;

  RAISE NOTICE 'Cross-category entity_relationships seeded successfully.';
    END IF;
END $$;

-- ============================================================================
-- STEP 4: Index to make the browse-query join fast.
--         (target_category_id is what we filter on when browsing a chip)
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_entity_rel_target_cat_status
  ON entity_relationships (target_category_id, status)
  WHERE status = 'ACTIVE';

-- ============================================================================
-- STEP 5: Drop helper functions (not needed after seed)
-- ============================================================================
DROP FUNCTION IF EXISTS _get_entity_id(text);
DROP FUNCTION IF EXISTS _get_cat_id(text);

COMMENT ON TABLE entity_relationships IS
  'Cross-category product discovery graph. '
  'A product with canonical_entity_id = X will appear when browsing any '
  'category that has an ACTIVE entity_relationships row where source_entity_id = X '
  'and target_category_id = that category (or its ancestor).';
