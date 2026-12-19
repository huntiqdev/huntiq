-- Migration 062: Product-First Intelligent Classification, 4-Language Parity,
-- Complete Attribute Schema Inheritance, & Automatic Search Indexing
-- Preserves all 83 base tables and all 20,528 categories in category_hierarchy.

-- 0. Synchronize sequences safely before inserts
SELECT setval(pg_get_serial_sequence('attribute_definitions', 'id'), COALESCE((SELECT MAX(id) FROM attribute_definitions), 1), true);
SELECT setval(pg_get_serial_sequence('canonical_entities', 'id'), COALESCE((SELECT MAX(id) FROM canonical_entities), 1), true);
SELECT setval(pg_get_serial_sequence('entity_aliases', 'id'), COALESCE((SELECT MAX(id) FROM entity_aliases), 1), true);
SELECT setval(pg_get_serial_sequence('category_attributes', 'id'), COALESCE((SELECT MAX(id) FROM category_attributes), 1), true);
SELECT setval(pg_get_serial_sequence('category_aliases', 'id'), COALESCE((SELECT MAX(id) FROM category_aliases), 1), true);
SELECT setval(pg_get_serial_sequence('classification_aliases', 'id'), COALESCE((SELECT MAX(id) FROM classification_aliases), 1), true);
SELECT setval(pg_get_serial_sequence('classification_attribute_rules', 'id'), COALESCE((SELECT MAX(id) FROM classification_attribute_rules), 1), true);

-- 1. Upgrade get_category_attributes(p_category_id) to traverse the FULL ancestor lineage via materialized path
-- Previously only checked depth 0 & 1, causing Level 2-4 leaves not to inherit root/parent attributes.
DROP FUNCTION IF EXISTS public.get_category_attributes(integer);
CREATE OR REPLACE FUNCTION public.get_category_attributes(p_category_id integer)
 RETURNS TABLE(
     attribute_id integer,
     name_en character varying,
     name_am character varying,
     name_om character varying,
     name_ti character varying,
     slug character varying,
     data_type character varying,
     validation_rules jsonb,
     unit character varying,
     is_required boolean,
     is_filterable boolean,
     display_order integer
 )
 LANGUAGE plpgsql
 STABLE
AS $function$
BEGIN
    RETURN QUERY
    WITH target_path AS (
        SELECT path FROM category_hierarchy WHERE id = p_category_id
    ),
    category_lineage AS (
        SELECT
            ancestor_id::int AS id,
            (array_length(arr, 1) - idx) AS depth
        FROM target_path,
             LATERAL (SELECT string_to_array(trim(both '/' from path), '/') AS arr) s,
             LATERAL unnest(s.arr) WITH ORDINALITY AS u(ancestor_id, idx)
        WHERE ancestor_id ~ '^[0-9]+$'
        UNION
        SELECT p_category_id AS id, 0 AS depth
    ),
    matched_attrs AS (
        SELECT DISTINCT ON (ad.id)
            ad.id AS attribute_id,
            ad.name_en,
            COALESCE(ad.name_am, '')::varchar AS name_am,
            COALESCE(ad.name_om, '')::varchar AS name_om,
            COALESCE(ad.name_ti, '')::varchar AS name_ti,
            ad.slug,
            ad.data_type,
            ad.validation_rules,
            ad.unit,
            COALESCE(ca.is_required, ad.is_required, false) AS is_required,
            COALESCE(ad.is_filterable, true) AS is_filterable,
            COALESCE(ca.display_order, ad.display_order, 0) AS display_order
        FROM category_lineage cl
        JOIN category_attributes ca ON ca.category_id = cl.id
        JOIN attribute_definitions ad ON ad.id = ca.attribute_id
        ORDER BY ad.id, cl.depth ASC
    )
    SELECT
        m.attribute_id,
        m.name_en,
        m.name_am,
        m.name_om,
        m.name_ti,
        m.slug,
        m.data_type,
        m.validation_rules,
        m.unit,
        m.is_required,
        m.is_filterable,
        m.display_order
    FROM matched_attrs m
    ORDER BY m.display_order ASC, m.name_en ASC;
END;
$function$;

-- 2. Complete 4-language (EN, AM, OM, TI) labels on existing attribute_definitions & add core product/service/rental/job attributes
UPDATE attribute_definitions SET name_ti = 'ዓይነት መተሓሓዚ ሌንስ' WHERE slug = 'mount_type' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ዓቐን ሴንሰር' WHERE slug = 'sensor_size' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ዓቐን RAM' WHERE slug = 'ram_gb' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ዓቐን መኽዘን (Storage)' WHERE slug = 'storage_gb' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ፕሮሰሰር (CPU)' WHERE slug = 'processor' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ዓይነት ነዳዲ' WHERE slug = 'fuel_type' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ማርሽ (Transmission)' WHERE slug = 'transmission' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ኪሎሜተር (Mileage)' WHERE slug = 'mileage_km' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ስፍሓት (m²)' WHERE slug = 'area_sqm' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ክፍልታት መደቀሲ' WHERE slug = 'bedrooms' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ክፍልታት መሕጸቢ' WHERE slug = 'bathrooms' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ውዕል ክራይ' WHERE slug = 'lease_term' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ኣገባብ ኣገልግሎት' WHERE slug = 'service_mode' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'ደረጃ ጽሬት' WHERE slug = 'crop_grade' AND (name_ti IS NULL OR name_ti = '');
UPDATE attribute_definitions SET name_ti = 'መተሓሓዚ መሳርሒ' WHERE slug = 'chuck_type' AND (name_ti IS NULL OR name_ti = '');

INSERT INTO attribute_definitions (name_en, name_am, name_om, name_ti, slug, description, data_type, validation_rules, unit, is_required, is_searchable, is_filterable, display_order)
VALUES
    ('Brand / Make', 'ብራንድ / ማርካ', 'Maqaa Daldalaa', 'ብራንድ / ዓይነት', 'brand', 'Manufacturer or brand name', 'text', '{}'::jsonb, NULL, false, true, true, 1),
    ('Model', 'ሞዴል', 'Moodeela', 'ሞዴል', 'model', 'Product or vehicle model name', 'text', '{}'::jsonb, NULL, false, true, true, 2),
    ('Color', 'ቀለም', 'Halluu', 'ሕብሪ', 'color', 'Primary color', 'text', '{}'::jsonb, NULL, false, true, true, 5),
    ('Year', 'ዓ.ም / ዓመት', 'Bara', 'ዓመት', 'year', 'Manufacture year', 'number', '{"min": 1950, "max": 2030}'::jsonb, NULL, false, true, true, 4),
    ('Operating System', 'ኦፐሬቲንግ ሲስተም', 'Sirna Hojii', 'ኦፐሬቲንግ ሲስተም', 'operating_system', 'Software OS platform', 'select', '{"options": ["Android", "iOS", "Windows", "macOS", "Linux", "HarmonyOS", "Other"]}'::jsonb, NULL, false, true, true, 6),
    ('Network / Connectivity', 'ኔትወርክ / ግንኙነት', 'Neetworkii', 'ኔትወርክ', 'network_type', 'Cellular / wireless network capability', 'select', '{"options": ["5G", "4G LTE", "3G", "Wi-Fi Only", "Dual SIM"]}'::jsonb, NULL, false, true, true, 7),
    ('Screen Size', 'የስክሪን መጠን', 'Hanga Iskiriinii', 'ስፍሓት ስክሪን', 'screen_size', 'Display diagonal size', 'text', '{}'::jsonb, 'inch', false, false, true, 8),
    ('Furnishing', 'የቤት እቃ ሁኔታ', 'Meeshaa Manaa', 'ኩነታት ኣቑሑ ገዛ', 'furnishing', 'Property furnishing status', 'select', '{"options": ["Furnished", "Semi-Furnished", "Unfurnished"]}'::jsonb, NULL, false, true, true, 6),
    ('Floor Level', 'ወለል / ፎቅ', 'Fooqii', 'ደርቢ', 'floor_level', 'Building floor number', 'number', '{"min": 0, "max": 120}'::jsonb, NULL, false, false, true, 7),
    ('Power Source', 'የኃይል ምንጭ', 'Madda Annisaa', 'ምንጪ ሓይሊ', 'power_source', 'Tool or equipment power type', 'select', '{"options": ["Electric (Corded)", "Battery / Cordless", "Petrol / Diesel", "Solar", "Hydraulic", "Manual"]}'::jsonb, NULL, false, true, true, 6),
    ('Size', 'መጠን / ሳይዝ', 'Hanga', 'ዓቐን', 'size', 'Apparel or footwear size', 'text', '{}'::jsonb, NULL, false, true, true, 4),
    ('Material', 'የተሰራበት ቁስ', 'Meeshaa Irraa Hojjetame', 'ንዋት', 'material', 'Primary material composition', 'select', '{"options": ["Wood", "Metal / Steel", "Leather", "Cotton / Fabric", "Plastic", "Glass", "Mixed"]}'::jsonb, NULL, false, true, true, 5),
    ('Author / Publisher', 'ደራሲ / አሳታሚ', 'Barreessaa / Maxxansaa', 'ደራሲ / ኣሕታሚ', 'author_publisher', 'Author or publishing house', 'text', '{}'::jsonb, NULL, false, true, false, 4),
    ('Content Language', 'ቋንቋ', 'Afaan', 'ቋንቋ', 'book_language', 'Language of book or material', 'select', '{"options": ["English", "Amharic", "Afaan Oromo", "Tigrinya", "Multilingual", "Other"]}'::jsonb, NULL, false, true, true, 5),
    ('Profession / Role Title', 'ሙያ / የስራ መደብ', 'Ogummaa / Gosa Hojii', 'ሞያ / መደብ ስራሕ', 'profession', 'Job title or professional specialty', 'text', '{}'::jsonb, NULL, false, true, true, 2),
    ('Employment / Engagement Type', 'የስራ ሁኔታ', 'Haala Hojii', 'ዓይነት ስራሕ', 'employment_type', 'Contract or employment structure', 'select', '{"options": ["Full-Time", "Part-Time", "Contract", "Freelance / Project", "Internship / Volunteering"]}'::jsonb, NULL, false, true, true, 3),
    ('Required Experience', 'የስራ ልምድ', 'Muuxannoo Hojii', 'ልምዲ ስራሕ', 'experience_years', 'Minimum experience level required', 'select', '{"options": ["Entry Level (0-1 yr)", "Mid Level (2-5 yrs)", "Senior (5+ yrs)", "Executive (10+ yrs)"]}'::jsonb, NULL, false, true, true, 4),
    ('Salary / Rate Range', 'የደመወዝ / ክፍያ መጠን', 'Mindaa / Kaffaltii', 'ደሞዝ / ክፍሊት', 'salary_range', 'Indicative compensation or budget', 'text', '{}'::jsonb, 'ETB', false, true, false, 5),
    ('Application / Contact Method', 'የማመልከቻ መንገድ', 'Karaa Iyyannoo', 'መንገዲ ምልክታ', 'application_method', 'Preferred response channel', 'select', '{"options": ["Call Direct", "Apply via HUNTIQ", "Email / CV Submission", "In-Person"]}'::jsonb, NULL, false, false, false, 7)
ON CONFLICT (slug) DO UPDATE SET
    name_en = EXCLUDED.name_en,
    name_am = EXCLUDED.name_am,
    name_om = EXCLUDED.name_om,
    name_ti = EXCLUDED.name_ti,
    data_type = EXCLUDED.data_type,
    validation_rules = EXCLUDED.validation_rules,
    unit = EXCLUDED.unit,
    is_filterable = EXCLUDED.is_filterable,
    is_searchable = EXCLUDED.is_searchable;

-- 3. Populate hierarchical category_attributes & classification_attribute_rules so inheritance works across ALL 20,528 nodes!
DO $$
DECLARE
    v_brand_id INT; v_model_id INT; v_color_id INT; v_year_id INT;
    v_ram_id INT; v_storage_id INT; v_proc_id INT; v_os_id INT; v_net_id INT; v_screen_id INT;
    v_mount_id INT; v_sensor_id INT;
    v_fuel_id INT; v_trans_id INT; v_mileage_id INT;
    v_area_id INT; v_bed_id INT; v_bath_id INT; v_furn_id INT; v_floor_id INT; v_lease_id INT;
    v_power_id INT; v_chuck_id INT;
    v_size_id INT; v_mat_id INT;
    v_author_id INT; v_lang_id INT;
    v_prof_id INT; v_emp_id INT; v_exp_id INT; v_sal_id INT; v_srv_mode_id INT; v_app_id INT;
    v_cat INT;
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    SELECT id INTO v_brand_id FROM attribute_definitions WHERE slug = 'brand';
    SELECT id INTO v_model_id FROM attribute_definitions WHERE slug = 'model';
    SELECT id INTO v_color_id FROM attribute_definitions WHERE slug = 'color';
    SELECT id INTO v_year_id FROM attribute_definitions WHERE slug = 'year';
    SELECT id INTO v_ram_id FROM attribute_definitions WHERE slug = 'ram_gb';
    SELECT id INTO v_storage_id FROM attribute_definitions WHERE slug = 'storage_gb';
    SELECT id INTO v_proc_id FROM attribute_definitions WHERE slug = 'processor';
    SELECT id INTO v_os_id FROM attribute_definitions WHERE slug = 'operating_system';
    SELECT id INTO v_net_id FROM attribute_definitions WHERE slug = 'network_type';
    SELECT id INTO v_screen_id FROM attribute_definitions WHERE slug = 'screen_size';
    SELECT id INTO v_mount_id FROM attribute_definitions WHERE slug = 'mount_type';
    SELECT id INTO v_sensor_id FROM attribute_definitions WHERE slug = 'sensor_size';
    SELECT id INTO v_fuel_id FROM attribute_definitions WHERE slug = 'fuel_type';
    SELECT id INTO v_trans_id FROM attribute_definitions WHERE slug = 'transmission';
    SELECT id INTO v_mileage_id FROM attribute_definitions WHERE slug = 'mileage_km';
    SELECT id INTO v_area_id FROM attribute_definitions WHERE slug = 'area_sqm';
    SELECT id INTO v_bed_id FROM attribute_definitions WHERE slug = 'bedrooms';
    SELECT id INTO v_bath_id FROM attribute_definitions WHERE slug = 'bathrooms';
    SELECT id INTO v_furn_id FROM attribute_definitions WHERE slug = 'furnishing';
    SELECT id INTO v_floor_id FROM attribute_definitions WHERE slug = 'floor_level';
    SELECT id INTO v_lease_id FROM attribute_definitions WHERE slug = 'lease_term';
    SELECT id INTO v_power_id FROM attribute_definitions WHERE slug = 'power_source';
    SELECT id INTO v_chuck_id FROM attribute_definitions WHERE slug = 'chuck_type';
    SELECT id INTO v_size_id FROM attribute_definitions WHERE slug = 'size';
    SELECT id INTO v_mat_id FROM attribute_definitions WHERE slug = 'material';
    SELECT id INTO v_author_id FROM attribute_definitions WHERE slug = 'author_publisher';
    SELECT id INTO v_lang_id FROM attribute_definitions WHERE slug = 'book_language';
    SELECT id INTO v_prof_id FROM attribute_definitions WHERE slug = 'profession';
    SELECT id INTO v_emp_id FROM attribute_definitions WHERE slug = 'employment_type';
    SELECT id INTO v_exp_id FROM attribute_definitions WHERE slug = 'experience_years';
    SELECT id INTO v_sal_id FROM attribute_definitions WHERE slug = 'salary_range';
    SELECT id INTO v_srv_mode_id FROM attribute_definitions WHERE slug = 'service_mode';
    SELECT id INTO v_app_id FROM attribute_definitions WHERE slug = 'application_method';

    -- Helper macro via repeated upserts into BOTH category_attributes and classification_attribute_rules
    -- Electronics Root (1)
    INSERT INTO category_attributes (category_id, attribute_id, is_required, is_inherited, display_order) VALUES
        (1, v_brand_id, false, true, 1),
        (1, v_model_id, false, true, 2),
        (1, v_color_id, false, true, 10)
    ON CONFLICT (category_id, attribute_id) DO NOTHING;

    -- Phones & Smartphones (9, 1425, 1437)
    FOREACH v_cat IN ARRAY ARRAY[9, 1425, 1437] LOOP
        IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = v_cat) THEN
            INSERT INTO category_attributes (category_id, attribute_id, is_required, is_inherited, display_order) VALUES
                (v_cat, v_brand_id, false, true, 1),
                (v_cat, v_model_id, false, true, 2),
                (v_cat, v_storage_id, false, true, 3),
                (v_cat, v_ram_id, false, true, 4),
                (v_cat, v_os_id, false, true, 5),
                (v_cat, v_net_id, false, true, 6),
                (v_cat, v_color_id, false, true, 7)
            ON CONFLICT (category_id, attribute_id) DO NOTHING;
        END IF;
    END LOOP;

    -- Computers & Laptops (10, 1130)
    FOREACH v_cat IN ARRAY ARRAY[10, 1130] LOOP
        IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = v_cat) THEN
            INSERT INTO category_attributes (category_id, attribute_id, is_required, is_inherited, display_order) VALUES
                (v_cat, v_brand_id, false, true, 1),
                (v_cat, v_model_id, false, true, 2),
                (v_cat, v_proc_id, false, true, 3),
                (v_cat, v_ram_id, false, true, 4),
                (v_cat, v_storage_id, false, true, 5),
                (v_cat, v_screen_id, false, true, 6),
                (v_cat, v_os_id, false, true, 7),
                (v_cat, v_color_id, false, true, 8)
            ON CONFLICT (category_id, attribute_id) DO NOTHING;
        END IF;
    END LOOP;

    -- Cameras (12, 1378)
    FOREACH v_cat IN ARRAY ARRAY[12, 1378] LOOP
        IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = v_cat) THEN
            INSERT INTO category_attributes (category_id, attribute_id, is_required, is_inherited, display_order) VALUES
                (v_cat, v_brand_id, false, true, 1),
                (v_cat, v_model_id, false, true, 2),
                (v_cat, v_mount_id, false, true, 3),
                (v_cat, v_sensor_id, false, true, 4)
            ON CONFLICT (category_id, attribute_id) DO NOTHING;
        END IF;
    END LOOP;

    -- Vehicles & Transport (2, 3197)
    FOREACH v_cat IN ARRAY ARRAY[2, 3197] LOOP
        IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = v_cat) THEN
            INSERT INTO category_attributes (category_id, attribute_id, is_required, is_inherited, display_order) VALUES
                (v_cat, v_brand_id, false, true, 1),
                (v_cat, v_model_id, false, true, 2),
                (v_cat, v_year_id, false, true, 3),
                (v_cat, v_fuel_id, false, true, 4),
                (v_cat, v_trans_id, false, true, 5),
                (v_cat, v_mileage_id, false, true, 6),
                (v_cat, v_color_id, false, true, 7)
            ON CONFLICT (category_id, attribute_id) DO NOTHING;
        END IF;
    END LOOP;

    -- Property & Real Estate (3, 2758)
    FOREACH v_cat IN ARRAY ARRAY[3, 2758] LOOP
        IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = v_cat) THEN
            INSERT INTO category_attributes (category_id, attribute_id, is_required, is_inherited, display_order) VALUES
                (v_cat, v_area_id, false, true, 1),
                (v_cat, v_bed_id, false, true, 2),
                (v_cat, v_bath_id, false, true, 3),
                (v_cat, v_furn_id, false, true, 4),
                (v_cat, v_floor_id, false, true, 5),
                (v_cat, v_lease_id, false, true, 6)
            ON CONFLICT (category_id, attribute_id) DO NOTHING;
        END IF;
    END LOOP;

    -- Tools & Industrial Machinery (8, 35, 288, 2314, 3623)
    FOREACH v_cat IN ARRAY ARRAY[8, 35, 288, 2314, 3623] LOOP
        IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = v_cat) THEN
            INSERT INTO category_attributes (category_id, attribute_id, is_required, is_inherited, display_order) VALUES
                (v_cat, v_brand_id, false, true, 1),
                (v_cat, v_model_id, false, true, 2),
                (v_cat, v_power_id, false, true, 3),
                (v_cat, v_chuck_id, false, true, 4)
            ON CONFLICT (category_id, attribute_id) DO NOTHING;
        END IF;
    END LOOP;

    -- Clothing, Footwear & Fashion (5, 924, 1932, 1651)
    FOREACH v_cat IN ARRAY ARRAY[5, 924, 1932, 1651] LOOP
        IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = v_cat) THEN
            INSERT INTO category_attributes (category_id, attribute_id, is_required, is_inherited, display_order) VALUES
                (v_cat, v_brand_id, false, true, 1),
                (v_cat, v_size_id, false, true, 2),
                (v_cat, v_color_id, false, true, 3),
                (v_cat, v_mat_id, false, true, 4)
            ON CONFLICT (category_id, attribute_id) DO NOTHING;
        END IF;
    END LOOP;

    -- Furniture & Home (6, 2024, 2212)
    FOREACH v_cat IN ARRAY ARRAY[6, 2024, 2212] LOOP
        IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = v_cat) THEN
            INSERT INTO category_attributes (category_id, attribute_id, is_required, is_inherited, display_order) VALUES
                (v_cat, v_mat_id, false, true, 1),
                (v_cat, v_color_id, false, true, 2),
                (v_cat, v_brand_id, false, true, 3)
            ON CONFLICT (category_id, attribute_id) DO NOTHING;
        END IF;
    END LOOP;

    -- Books & Education (735, 1303)
    FOREACH v_cat IN ARRAY ARRAY[735, 1303] LOOP
        IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = v_cat) THEN
            INSERT INTO category_attributes (category_id, attribute_id, is_required, is_inherited, display_order) VALUES
                (v_cat, v_author_id, false, true, 1),
                (v_cat, v_lang_id, false, true, 2)
            ON CONFLICT (category_id, attribute_id) DO NOTHING;
        END IF;
    END LOOP;

    -- Workforce, Jobs, Freelance, Services & Tenders (3396, 1020000, 1020103, 7, 781)
    FOREACH v_cat IN ARRAY ARRAY[3396, 1020000, 1020103, 7, 781] LOOP
        IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = v_cat) THEN
            INSERT INTO category_attributes (category_id, attribute_id, is_required, is_inherited, display_order) VALUES
                (v_cat, v_prof_id, false, true, 1),
                (v_cat, v_emp_id, false, true, 2),
                (v_cat, v_exp_id, false, true, 3),
                (v_cat, v_sal_id, false, true, 4),
                (v_cat, v_srv_mode_id, false, true, 5),
                (v_cat, v_app_id, false, true, 6)
            ON CONFLICT (category_id, attribute_id) DO NOTHING;
        END IF;
    END LOOP;

    -- Mirror category_attributes into classification_attribute_rules where matching placement exists
    INSERT INTO classification_attribute_rules (placement_id, concept_id, attribute_id, is_required, is_inherited, display_order)
    SELECT ca.category_id, cp.concept_id, ca.attribute_id, ca.is_required, ca.is_inherited, ca.display_order
    FROM category_attributes ca
    JOIN classification_placements cp ON cp.id = ca.category_id
    ON CONFLICT (placement_id, attribute_id) DO UPDATE SET
        is_required = EXCLUDED.is_required,
        is_inherited = EXCLUDED.is_inherited,
        display_order = EXCLUDED.display_order;
    END IF;
END $$;

-- 4. Unify Canonical Entities & 4-Language Aliases (English, Amharic, Oromo, Tigrinya + Typos)
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM canonical_entities) THEN
    INSERT INTO canonical_entities (
        canonical_name_en, canonical_name_am, canonical_name_om, canonical_name_ti,
        canonical_slug, entity_nature, entity_type,
        short_definition_en, short_definition_am, short_definition_om, short_definition_ti,
        primary_category_id, status
    ) VALUES
    (
        'Desktop & Gaming PC', 'ዴስክቶፕ እና ጌሚንግ ፒሲ', 'Kompitaara Minjaalaa fi Geemiingii', 'ዴስክቶፕ ከምኡውን ጌሚንግ ፒሲ',
        'desktop-gaming-pc', 'MATERIAL', 'PRODUCT',
        'Desktop workstation and high-performance gaming computer', 'ለስራ እና ለጌም የሚያገለግል ዴስክቶፕ ኮምፒውተር',
        'Kompitaara hojii fi geemiingii cimina qabu', 'ንስራሕን ጌምን ዝውዕል ዴስክቶፕ ኮምፒተር',
        1392, 'ACTIVE'
    ),
    (
        'Sofa & Living Room Couch', 'ሶፋ እና የመቀመጫ እቃ', 'Sofaa fi Teessoo Manaa', 'ሶፋ ገዛ',
        'sofa-couch', 'MATERIAL', 'PRODUCT',
        'Living room sofa, L-shape couch, and upholstered seating', 'የሳሎን ሶፋ እና የቤት መቀመጫ እቃዎች',
        'Sofaa kutaa taa''umsaa fi teessoo manaa', 'ናይ ሳሎን ሶፋን መንበርን',
        2063, 'ACTIVE'
    ),
    (
        'Footwear & Shoes', 'ጫማዎች እና ስኒከር', 'Kophee fi Sa''anii', 'ሳእኒን ስኒከርን',
        'footwear-shoes', 'MATERIAL', 'PRODUCT',
        'Leather shoes, sneakers, running shoes, and boots', 'የቆዳ ጫማዎች፣ ስኒከር እና የስፖርት ጫማዎች',
        'Kophee gogaa, ispoortii fi kan yeroo hunda', 'ናይ ቆርበት ሳእንን ስኒከርን',
        29, 'ACTIVE'
    ),
    (
        'Books & Literature', 'መጽሐፍት እና የትምህርት ጽሑፎች', 'Kitaabota fi Barnoota', 'መጻሕፍትን መጽናዕትን',
        'books-literature', 'MATERIAL', 'PRODUCT',
        'Printed books, university textbooks, novels, and dictionaries', 'መጽሐፍት፣ የትምህርት መጽሐፎች እና መዝገበ ቃላት',
        'Kitaabota barnootaa, seenaa fi asoosamaa', 'መጻሕፍቲ ትምህርትን ልቢ-ወለድን',
        766, 'ACTIVE'
    )
    ON CONFLICT (canonical_slug) DO UPDATE SET
        primary_category_id = EXCLUDED.primary_category_id,
        canonical_name_ti = EXCLUDED.canonical_name_ti;
    END IF;
    END IF;
END $$;

-- Ensure Canonical Entity #1 (Smartphone / Mobile Phone) unifies EN/AM/OM/TI aliases consistently
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM canonical_entities) THEN
    INSERT INTO entity_aliases (entity_id, alias_text, normalized_alias, language, alias_type, confidence_score) VALUES
        (1, 'Phone', 'phone', 'en', 'COMMON_NAME', 1.00),
        (1, 'Phones', 'phones', 'en', 'COMMON_NAME', 1.00),
        (1, 'Mobile Phone', 'mobile phone', 'en', 'EXACT_SYNONYM', 1.00),
        (1, 'Cellphone', 'cellphone', 'en', 'EXACT_SYNONYM', 0.98),
        (1, 'ስልክ', 'ስልክ', 'am', 'EXACT_SYNONYM', 1.00),
        (1, 'ቴሌፎን', 'ቴሌፎን', 'am', 'COMMON_NAME', 0.98),
        (1, 'ሞባይል', 'ሞባይል', 'am', 'COMMON_NAME', 0.98),
        (1, 'Bilbila', 'bilbila', 'om', 'EXACT_SYNONYM', 1.00),
        (1, 'Bilbila Harkaa', 'bilbila harkaa', 'om', 'COMMON_NAME', 0.98),
        (1, 'ስልኪ', 'ስልኪ', 'ti', 'EXACT_SYNONYM', 1.00),
        (1, 'ተንቀሳቓሲ ስልኪ', 'ተንቀሳቓሲ ስልኪ', 'ti', 'COMMON_NAME', 0.98),
        (1, 'Fone', 'fone', 'en', 'PHONETIC', 0.85),
        (1, 'Smartpone', 'smartpone', 'en', 'TYPO_CORRECTION', 0.90),
        (1, 'Slk', 'slk', 'am', 'TRANSLITERATION', 0.90),
        (1, 'Silk', 'silk', 'am', 'TRANSLITERATION', 0.88)
    ON CONFLICT (entity_id, normalized_alias, language) DO UPDATE SET
        confidence_score = GREATEST(entity_aliases.confidence_score, EXCLUDED.confidence_score),
        alias_type = EXCLUDED.alias_type;
    END IF;
    END IF;
END $$;

-- Ensure Key Canonical Entities have full 4-language + typo aliases (Camera, Laptop, Car, Drill, Apartment, Sofa, Shoes, Books, Gaming PC)
DO $$
DECLARE
    v_pc_id INT; v_sofa_id INT; v_shoe_id INT; v_book_id INT;
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    SELECT id INTO v_pc_id FROM canonical_entities WHERE canonical_slug = 'desktop-gaming-pc';
    SELECT id INTO v_sofa_id FROM canonical_entities WHERE canonical_slug = 'sofa-couch';
    SELECT id INTO v_shoe_id FROM canonical_entities WHERE canonical_slug = 'footwear-shoes';
    SELECT id INTO v_book_id FROM canonical_entities WHERE canonical_slug = 'books-literature';

    -- Gaming PC / Desktop PC
    IF v_pc_id IS NOT NULL THEN
        INSERT INTO entity_aliases (entity_id, alias_text, normalized_alias, language, alias_type, confidence_score) VALUES
            (v_pc_id, 'Gaming PC', 'gaming pc', 'en', 'EXACT_SYNONYM', 1.00),
            (v_pc_id, 'Desktop PC', 'desktop pc', 'en', 'EXACT_SYNONYM', 1.00),
            (v_pc_id, 'Gaming Computer', 'gaming computer', 'en', 'COMMON_NAME', 0.98),
            (v_pc_id, 'Geming PC', 'geming pc', 'en', 'TYPO_CORRECTION', 0.90),
            (v_pc_id, 'ጌሚንግ ፒሲ', 'ጌሚንግ ፒሲ', 'am', 'EXACT_SYNONYM', 1.00),
            (v_pc_id, 'ዴስክቶፕ ኮምፒውተር', 'ዴስክቶፕ ኮምፒውተር', 'am', 'EXACT_SYNONYM', 1.00)
        ON CONFLICT (entity_id, normalized_alias, language) DO NOTHING;
    END IF;

    -- Sofa
    IF v_sofa_id IS NOT NULL THEN
        INSERT INTO entity_aliases (entity_id, alias_text, normalized_alias, language, alias_type, confidence_score) VALUES
            (v_sofa_id, 'Sofa', 'sofa', 'en', 'EXACT_SYNONYM', 1.00),
            (v_sofa_id, 'Sofas', 'sofas', 'en', 'EXACT_SYNONYM', 1.00),
            (v_sofa_id, 'Couch', 'couch', 'en', 'EXACT_SYNONYM', 0.98),
            (v_sofa_id, 'ሶፋ', 'ሶፋ', 'am', 'EXACT_SYNONYM', 1.00),
            (v_sofa_id, 'Sofaa', 'sofaa', 'om', 'EXACT_SYNONYM', 1.00),
            (v_sofa_id, 'ሶፋ ገዛ', 'ሶፋ ገዛ', 'ti', 'EXACT_SYNONYM', 1.00)
        ON CONFLICT (entity_id, normalized_alias, language) DO NOTHING;
    END IF;

    -- Shoes
    IF v_shoe_id IS NOT NULL THEN
        INSERT INTO entity_aliases (entity_id, alias_text, normalized_alias, language, alias_type, confidence_score) VALUES
            (v_shoe_id, 'Shoes', 'shoes', 'en', 'EXACT_SYNONYM', 1.00),
            (v_shoe_id, 'Shoe', 'shoe', 'en', 'EXACT_SYNONYM', 1.00),
            (v_shoe_id, 'Sneakers', 'sneakers', 'en', 'COMMON_NAME', 0.98),
            (v_shoe_id, 'Shooz', 'shooz', 'en', 'TYPO_CORRECTION', 0.90),
            (v_shoe_id, 'ጫማ', 'ጫማ', 'am', 'EXACT_SYNONYM', 1.00),
            (v_shoe_id, 'Kophee', 'kophee', 'om', 'EXACT_SYNONYM', 1.00),
            (v_shoe_id, 'ሳእኒ', 'ሳእኒ', 'ti', 'EXACT_SYNONYM', 1.00)
        ON CONFLICT (entity_id, normalized_alias, language) DO NOTHING;
    END IF;

    -- Books
    IF v_book_id IS NOT NULL THEN
        INSERT INTO entity_aliases (entity_id, alias_text, normalized_alias, language, alias_type, confidence_score) VALUES
            (v_book_id, 'Book', 'book', 'en', 'EXACT_SYNONYM', 1.00),
            (v_book_id, 'Books', 'books', 'en', 'EXACT_SYNONYM', 1.00),
            (v_book_id, 'Textbook', 'textbook', 'en', 'COMMON_NAME', 0.98),
            (v_book_id, 'መጽሐፍ', 'መጽሐፍ', 'am', 'EXACT_SYNONYM', 1.00),
            (v_book_id, 'መጻሕፍት', 'መጻሕፍት', 'am', 'EXACT_SYNONYM', 1.00),
            (v_book_id, 'Kitaaba', 'kitaaba', 'om', 'EXACT_SYNONYM', 1.00),
            (v_book_id, 'መጽሓፍ', 'መጽሓፍ', 'ti', 'EXACT_SYNONYM', 1.00)
        ON CONFLICT (entity_id, normalized_alias, language) DO NOTHING;
    END IF;
    END IF;
END $$;

-- Add 4-language aliases directly onto category_aliases for smartphones (1425), desktop-pcs (1392), sofas (2063), shoes (29), books (766), cameras (12), laptops (3529), cars (14)
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    INSERT INTO category_aliases (category_id, alias, language) VALUES
        (1425, 'phone', 'en'), (1425, 'ስልክ', 'am'), (1425, 'bilbila', 'om'), (1425, 'ስልኪ', 'ti'), (1425, 'ቴሌፎን', 'ti'),
        (1392, 'gaming pc', 'en'), (1392, 'gaming computer', 'en'), (1392, 'ጌሚንግ ፒሲ', 'am'),
        (2063, 'sofa', 'en'), (2063, 'couch', 'en'), (2063, 'ሶፋ', 'am'), (2063, 'sofaa', 'om'),
        (29, 'shoes', 'en'), (29, 'sneakers', 'en'), (29, 'ጫማ', 'am'), (29, 'kophee', 'om'), (29, 'ሳእኒ', 'ti'),
        (766, 'book', 'en'), (766, 'books', 'en'), (766, 'መጽሐፍ', 'am'), (766, 'kitaaba', 'om'), (766, 'መጽሓፍ', 'ti'),
        (12, 'camera', 'en'), (12, 'ካሜራ', 'am'), (12, 'kaameraa', 'om'), (12, 'ካሜራ', 'ti'),
        (3529, 'laptop', 'en'), (3529, 'ላፕቶፕ', 'am'), (3529, 'laaptooppii', 'om'), (3529, 'ላፕቶፕ', 'ti'),
        (14, 'car', 'en'), (14, 'መኪና', 'am'), (14, 'konkolaataa', 'om'), (14, 'መኪና', 'ti'),
        (20, 'apartment', 'en'), (20, 'አፓርታማ', 'am'), (20, 'appaartaamaa', 'om'), (20, 'ኣፓርታማ', 'ti')
    ON CONFLICT DO NOTHING;
    END IF;
    END IF;
END $$;

-- 5. Sync classification_aliases with category_aliases where missing
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    INSERT INTO classification_aliases (concept_id, alias, language)
    SELECT ca.category_id, ca.alias, ca.language
    FROM category_aliases ca
    JOIN classification_concepts cc ON cc.id = ca.category_id
    WHERE NOT EXISTS (
        SELECT 1 FROM classification_aliases cl WHERE cl.concept_id = ca.category_id AND LOWER(cl.alias) = LOWER(ca.alias)
    )
    ON CONFLICT DO NOTHING;
    END IF;
    END IF;
END $$;

-- 6. Automatic PostgreSQL Search Indexing Trigger on products (updates search_vector on INSERT / UPDATE)
CREATE OR REPLACE FUNCTION public.fn_products_update_search_vector()
RETURNS trigger
LANGUAGE plpgsql
AS $function$
DECLARE
    v_cat_text TEXT := '';
    v_attr_text TEXT := '';
BEGIN
    -- Pull multilingual category labels so searching in EN/AM/OM/TI matches the listing!
    IF NEW.category_hierarchy_id IS NOT NULL THEN
        SELECT COALESCE(name_en, '') || ' ' || COALESCE(name_am, '') || ' ' || COALESCE(name_om, '') || ' ' || COALESCE(name_ti, '')
        INTO v_cat_text
        FROM category_hierarchy
        WHERE id = NEW.category_hierarchy_id;
    END IF;

    -- Flatten attributes JSON values
    IF NEW.attributes IS NOT NULL AND NEW.attributes <> '{}'::jsonb THEN
        SELECT string_agg(value::text, ' ')
        INTO v_attr_text
        FROM jsonb_each_text(NEW.attributes);
    END IF;

    NEW.search_vector :=
        setweight(to_tsvector('simple', COALESCE(NEW.title, '')), 'A') ||
        setweight(to_tsvector('simple', COALESCE(NEW.subcategory, '') || ' ' || COALESCE(NEW.item, '') || ' ' || COALESCE(NEW.custom_model_name, '') || ' ' || COALESCE(NEW.listing_type::text, '')), 'B') ||
        setweight(to_tsvector('simple', COALESCE(NEW.description, '') || ' ' || COALESCE(v_cat_text, '') || ' ' || COALESCE(v_attr_text, '')), 'C');

    RETURN NEW;
END;
$function$;

DROP TRIGGER IF EXISTS trg_products_update_search_vector ON public.products;
CREATE TRIGGER trg_products_update_search_vector
BEFORE INSERT OR UPDATE ON public.products
FOR EACH ROW
EXECUTE FUNCTION public.fn_products_update_search_vector();

-- Backfill search_vector for existing products
UPDATE products SET updated_at = NOW();
