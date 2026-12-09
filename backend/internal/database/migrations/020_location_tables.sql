-- ============================================================================
-- 026_location_tables.sql
-- Tables: location_hierarchy, locations
-- Consolidated from: 026_location_hierarchy + 027_locations
-- ============================================================================

-- Table: location_hierarchy
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS parent_id integer;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS location_type character varying(50) NOT NULL;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS name_en character varying(200) NOT NULL;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS name_am character varying(200);
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS name_om character varying(200);
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS name_ti character varying(200);
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS slug character varying(200) NOT NULL;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS admin_code character varying(50);
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS level integer DEFAULT 0 NOT NULL;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS path character varying(500);
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS display_order integer DEFAULT 0;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS is_active boolean DEFAULT true;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS is_leaf boolean DEFAULT false;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS is_deprecated boolean DEFAULT false;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS replaced_by_id integer;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS latitude numeric(10,7);
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS longitude numeric(10,7);
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS min_lat numeric(10,7);
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS max_lat numeric(10,7);
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS min_lng numeric(10,7);
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS max_lng numeric(10,7);
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS aliases text[] DEFAULT '{}'::text[];
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS source character varying(100) DEFAULT 'authoritative'::character varying;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS verification_status character varying(50) DEFAULT 'verified'::character varying;
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now();
ALTER TABLE location_hierarchy ADD COLUMN IF NOT EXISTS updated_at timestamp with time zone DEFAULT now();
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'location_hierarchy' AND constraint_name = 'no_circular_location_ref'
    ) THEN
        ALTER TABLE location_hierarchy ADD CONSTRAINT no_circular_location_ref CHECK ((id <> parent_id));
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'location_hierarchy' AND constraint_name = 'valid_location_level'
    ) THEN
        ALTER TABLE location_hierarchy ADD CONSTRAINT valid_location_level CHECK (((level >= 0) AND (level < 10)));
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'location_hierarchy' AND constraint_name = 'location_hierarchy_pkey'
    ) THEN
        ALTER TABLE ONLY location_hierarchy ADD CONSTRAINT location_hierarchy_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_loc_hier_active ON location_hierarchy USING btree (is_active);
CREATE INDEX IF NOT EXISTS idx_loc_hier_admin_code ON location_hierarchy USING btree (admin_code);
CREATE INDEX IF NOT EXISTS idx_loc_hier_bbox ON location_hierarchy USING btree (min_lat, max_lat, min_lng, max_lng) WHERE (min_lat IS NOT NULL);
CREATE INDEX IF NOT EXISTS idx_loc_hier_coords ON location_hierarchy USING btree (latitude, longitude) WHERE (latitude IS NOT NULL);
CREATE INDEX IF NOT EXISTS idx_loc_hier_level ON location_hierarchy USING btree (level);
CREATE INDEX IF NOT EXISTS idx_loc_hier_name_am_trgm ON location_hierarchy USING gin (name_am gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_loc_hier_name_en_trgm ON location_hierarchy USING gin (name_en gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_loc_hier_name_om_trgm ON location_hierarchy USING gin (name_om gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_loc_hier_name_ti_trgm ON location_hierarchy USING gin (name_ti gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_loc_hier_parent ON location_hierarchy USING btree (parent_id);
CREATE INDEX IF NOT EXISTS idx_loc_hier_path ON location_hierarchy USING btree (path);
CREATE INDEX IF NOT EXISTS idx_loc_hier_slug ON location_hierarchy USING btree (slug);
CREATE INDEX IF NOT EXISTS idx_loc_hier_type ON location_hierarchy USING btree (location_type);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'location_hierarchy' AND constraint_name = 'location_hierarchy_parent_id_fkey'
    ) THEN
        ALTER TABLE ONLY location_hierarchy ADD CONSTRAINT location_hierarchy_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES location_hierarchy(id) ON DELETE RESTRICT;
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'location_hierarchy' AND constraint_name = 'location_hierarchy_replaced_by_id_fkey'
    ) THEN
        ALTER TABLE ONLY location_hierarchy ADD CONSTRAINT location_hierarchy_replaced_by_id_fkey FOREIGN KEY (replaced_by_id) REFERENCES location_hierarchy(id) ON DELETE SET NULL;
    END IF;
END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uq_loc_hier_slug ON location_hierarchy (slug);
-- Recursive Hierarchical Location Functions
CREATE OR REPLACE FUNCTION public.get_location_descendants(p_location_id integer)
RETURNS TABLE(id integer, name_en character varying, slug character varying, level integer)
LANGUAGE plpgsql
AS $function$
BEGIN
    RETURN QUERY
    WITH RECURSIVE descendants AS (
        SELECT lh.id, lh.parent_id, lh.name_en, lh.slug, lh.level
        FROM location_hierarchy lh
        WHERE lh.id = p_location_id
        UNION ALL
        SELECT lh.id, lh.parent_id, lh.name_en, lh.slug, lh.level
        FROM location_hierarchy lh
        JOIN descendants d ON lh.parent_id = d.id
        WHERE lh.is_active = true
    )
    SELECT d.id, d.name_en, d.slug, d.level
    FROM descendants d
    ORDER BY d.level;
END;
$function$;
COMMENT ON FUNCTION public.get_location_descendants(integer) IS
'Recursive location hierarchy resolver: retrieves all descendant zones, subcities, and woredas for a given region or city ID.';
CREATE OR REPLACE FUNCTION public.get_location_ancestors(p_location_id integer)
RETURNS TABLE(id integer, name_en character varying, slug character varying, level integer, location_type character varying)
LANGUAGE plpgsql
AS $function$
BEGIN
    RETURN QUERY
    WITH RECURSIVE ancestors AS (
        SELECT lh.id, lh.parent_id, lh.name_en, lh.slug, lh.level, lh.location_type
        FROM location_hierarchy lh
        WHERE lh.id = p_location_id
        UNION ALL
        SELECT lh.id, lh.parent_id, lh.name_en, lh.slug, lh.level, lh.location_type
        FROM location_hierarchy lh
        JOIN ancestors a ON lh.id = a.parent_id
    )
    SELECT a.id, a.name_en, a.slug, a.level, a.location_type
    FROM ancestors a
    ORDER BY a.level;
END;
$function$;
COMMENT ON FUNCTION public.get_location_ancestors(integer) IS
'Breadcrumb path resolver: traverses ancestors from the specified location back up to country level for precise location mapping.';

-- Table: locations
ALTER TABLE locations ADD COLUMN IF NOT EXISTS region character varying(100) DEFAULT ''::character varying NOT NULL;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS zone character varying(100);
ALTER TABLE locations ADD COLUMN IF NOT EXISTS subcity character varying(100);
ALTER TABLE locations ADD COLUMN IF NOT EXISTS woreda character varying(100);
ALTER TABLE locations ADD COLUMN IF NOT EXISTS region_am text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS region_or text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS region_ti text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS zone_am text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS zone_or text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS zone_ti text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS subcity_am text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS subcity_or text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS subcity_ti text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS woreda_am text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS woreda_or text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS woreda_ti text;
ALTER TABLE locations ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'locations' AND constraint_name = 'locations_pkey'
    ) THEN
        ALTER TABLE ONLY locations ADD CONSTRAINT locations_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_loc_region_am_trgm ON locations USING gin (region_am gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_loc_region_trgm ON locations USING gin (region gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_loc_subcity_am_trgm ON locations USING gin (subcity_am gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_loc_subcity_trgm ON locations USING gin (subcity gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_loc_woreda_trgm ON locations USING gin (woreda gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_loc_zone_trgm ON locations USING gin (zone gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_locations_region ON locations USING btree (region);
CREATE INDEX IF NOT EXISTS idx_locations_subcity ON locations USING btree (subcity);
