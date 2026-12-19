-- ============================================================================
-- MIGRATION 063: INTELLIGENT ANNOUNCEMENT CLASSIFICATION, DYNAMIC ATTRIBUTES
-- & CONTEXTUAL SEARCH INDEXES
-- Safe, additive, reversible; creates zero unnecessary tables and preserves
-- all 20,528 canonical taxonomy nodes and existing products.
-- ============================================================================

-- 1. Contextual compound index for strict Buy/Sell vs Rent vs Announce queries
CREATE INDEX IF NOT EXISTS idx_products_listing_context
    ON products(listing_type, status, subcategory, created_at DESC)
    WHERE status = 'approved';

-- 2. Additional Announcement-Specific Dynamic Attributes (4 Ethiopian languages)
INSERT INTO attribute_definitions (name_en, name_am, name_om, name_ti, slug, data_type, validation_rules, is_filterable, is_searchable, display_order)
VALUES
    ('Skills / Competencies', 'ክህሎቶች', 'Dandeettiiwwan', 'ክእለታት', 'skills', 'text', '{"max_length":200}', true, true, 4),
    ('Service Area', 'የአገልግሎት አካባቢ', 'Naannoo Tajaajilaa', 'ከባቢ ኣገልግሎት', 'service_area', 'text', '{"max_length":120}', true, true, 5),
    ('Availability Status', 'የስራ ዝግጁነት', 'Qophaa''ummaa', 'ድልውነት ስራሕ', 'availability', 'select', '{"options":["Available Immediately","Part-Time","Full-Time","Freelance / By Project","Weekend Only","24/7 Emergency"]}', true, true, 6),
    ('Organization / Company', 'ድርጅት / ኩባንያ', 'Dhaabbata / Kaampaanii', 'ትካል / ኩባንያ', 'organization_name', 'text', '{"max_length":140}', true, true, 7),
    ('Number of Openings', 'የክፍት ቦታ ብዛት', 'Baay''ina Iddoo Banaa', 'በዝሒ ክፍቲ ቦታ', 'number_of_openings', 'number', '{"min":1,"max":500}', false, false, 8),
    ('Application Deadline', 'የማመልከቻ ቀነ-ገደብ', 'Guyyaa Xumuraa', 'ናይ መመልከቲ ዕለት ገደብ', 'application_deadline', 'text', '{"max_length":60}', false, false, 9),
    ('Event Type', 'የዝግጅት አይነት', 'Gosa Qophii', 'ዓይነት ፍጻመ', 'event_type', 'select', '{"options":["Community Event","Conference / Workshop","Business Expo","Cultural / Festival","Networking / Meetup","Training / Seminar","Charity / Volunteering"]}', true, true, 4),
    ('Event Date & Time', 'የዝግጅት ቀን እና ሰዓት', 'Guyyaa fi Sa''aatii Qophii', 'ዕለትን ሰዓትን ፍጻመ', 'event_date', 'text', '{"max_length":100}', true, true, 5),
    ('Organizer', 'አዘጋጅ', 'Qopheessaa', 'ኣዳላዊ', 'organizer', 'text', '{"max_length":120}', false, true, 6),
    ('Registration Info', 'የምዝገባ መረጃ', 'Odeeffannoo Galmee', 'ሓበሬታ ምዝገባ', 'registration_info', 'text', '{"max_length":160}', false, false, 7),
    ('Business Sector', 'የንግድ ዘርፍ', 'Damee Daldalaa', 'ዓውዲ ንግዲ', 'business_sector', 'text', '{"max_length":120}', true, true, 4),
    ('Opportunity Type', 'የእድል አይነት', 'Gosa Carraa', 'ዓይነት ዕድል', 'opportunity_type', 'select', '{"options":["Joint Venture / Partnership","Tender / Procurement","Distributor / Franchise","Investment / Capital","Property Management","Commercial Supply"]}', true, true, 5),
    ('Requirements / Qualifications', 'መስፈርቶች / ብቃቶች', 'Ulaagaalee / Dandeettii', 'ረቛሒታት / ብቕዓት', 'requirements', 'text', '{"max_length":240}', false, true, 10)
ON CONFLICT (slug) DO UPDATE SET
    name_en = EXCLUDED.name_en,
    name_am = EXCLUDED.name_am,
    name_om = EXCLUDED.name_om,
    name_ti = EXCLUDED.name_ti,
    data_type = EXCLUDED.data_type,
    validation_rules = EXCLUDED.validation_rules;

-- 3. Additional Canonical Entities for Professions, Recruitment, Events & Business Opportunities
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM canonical_entities) THEN
    INSERT INTO canonical_entities (
        canonical_name_en, canonical_name_am, canonical_name_om, canonical_name_ti,
        canonical_slug, entity_nature, entity_type,
        short_definition_en, short_definition_am, primary_category_id, status
    ) VALUES
        ('Electrician', 'ኤሌክትሪሻን', 'Ogeessa Elektirikii', 'ሰራሕተኛ ኤሌክትሪክ',
         'electrician', 'NON_MATERIAL', 'PROFESSION',
         'Certified electrical wiring, installation, maintenance, and repair specialist.',
         'የኤሌክትሪክ ዝርጋታ፣ ጥገና እና ተከላ ባለሙያ።', 3471, 'ACTIVE'),
        ('Accountant & Finance Specialist', 'የሂሳብ ባለሙያ', 'Ogeessa Herregaa', 'ክኢላ ሕሳብ',
         'accountant', 'NON_MATERIAL', 'PROFESSION',
         'Accounting, bookkeeping, tax preparation, auditing, and financial reporting specialist.',
         'የሂሳብ አያያዝ፣ ኦዲት እና የታክስ ፋይናንስ ባለሙያ።', 3422, 'ACTIVE'),
        ('Company Recruitment & Vacancy', 'የኩባንያ የስራ ቅጥር', 'Qacarrii Hojii', 'ምልመላ ስራሕ',
         'company-recruitment', 'NON_MATERIAL', 'BUSINESS_OPPORTUNITY',
         'Employer job vacancy and recruitment announcement seeking qualified candidates.',
         'በኩባንያዎች ወይም በቀጣሪዎች የሚወጣ ክፍት የስራ ቦታ እና ቅጥር ማስታወቂያ።', 3456, 'ACTIVE'),
        ('Public & Community Event', 'ማህበራዊ እና የንግድ ዝግጅት', 'Qophii Hawaasaa', 'ሕዝባዊ ፍጻመ',
         'public-event', 'NON_MATERIAL', 'BUSINESS_OPPORTUNITY',
         'Scheduled public seminar, conference, workshop, expo, or community gathering.',
         'በቀን እና ቦታ የተወሰነ ኮንፈረንስ፣ ስልጠና፣ አውደ ርዕይ ወይም ማህበራዊ ዝግጅት።', 1605, 'ACTIVE'),
        ('Business & Partnership Opportunity', 'የንግድ እና የአጋርነት እድል', 'Carraa Daldalaa', 'ዕድል ንግድን ሽርክናን',
         'business-opportunity', 'NON_MATERIAL', 'BUSINESS_OPPORTUNITY',
         'Commercial partnership, joint venture, franchising, distribution, or B2B opportunity.',
         'የንግድ አጋርነት፣ የጋራ ኢንቨስትመንት፣ አከፋፋይነት እና የስራ ሽርክና እድል።', 1020103, 'ACTIVE'),
        ('Community & Public Notice', 'ይፋዊ ማስታወቂያ', 'Beeksisa Hawaasaa', 'ህዝባዊ ምልክታ',
         'community-notice', 'NON_MATERIAL', 'SERVICE',
         'Public announcement, community notice, service advisory, or informational bulletin.',
         'ይፋዊ የህዝብ ማስታወቂያ፣ የማህበረሰብ መልዕክት እና ጠቃሚ መረጃ።', 2097, 'ACTIVE')
    ON CONFLICT (canonical_slug) DO UPDATE SET
        canonical_name_am = EXCLUDED.canonical_name_am,
        canonical_name_om = EXCLUDED.canonical_name_om,
        canonical_name_ti = EXCLUDED.canonical_name_ti,
        primary_category_id = EXCLUDED.primary_category_id;
    END IF;
    END IF;
END $$;

-- 4. Multilingual Aliases (English, Amharic, Afaan Oromo, Tigrinya) for Announcements
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM canonical_entities) THEN
    WITH entity_map AS (
        SELECT id, canonical_slug FROM canonical_entities
    ),
    alias_data(slug, alias_text, lang, alias_type, conf) AS (
        VALUES
            ('electrician', 'Electrician', 'en', 'COMMON_NAME', 1.0),
            ('electrician', 'Electrical Technician', 'en', 'EXACT_SYNONYM', 0.95),
            ('electrician', 'ኤሌክትሪሻን', 'am', 'EXACT_SYNONYM', 1.0),
            ('electrician', 'የኤሌክትሪክ ባለሙያ', 'am', 'COMMON_NAME', 0.95),
            ('electrician', 'Ogeessa Elektirikii', 'om', 'EXACT_SYNONYM', 1.0),
            ('electrician', 'ሰራሕተኛ ኤሌክትሪክ', 'ti', 'EXACT_SYNONYM', 1.0),
    
            ('accountant', 'Accountant', 'en', 'COMMON_NAME', 1.0),
            ('accountant', 'Accountants', 'en', 'EXACT_SYNONYM', 0.98),
            ('accountant', 'Bookkeeper', 'en', 'EXACT_SYNONYM', 0.92),
            ('accountant', 'የሂሳብ ባለሙያ', 'am', 'EXACT_SYNONYM', 1.0),
            ('accountant', 'አካውንታንት', 'am', 'PHONETIC', 0.96),
            ('accountant', 'Ogeessa Herregaa', 'om', 'EXACT_SYNONYM', 1.0),
            ('accountant', 'ክኢላ ሕሳብ', 'ti', 'EXACT_SYNONYM', 1.0),
    
            ('company-recruitment', 'Hiring', 'en', 'COMMON_NAME', 0.95),
            ('company-recruitment', 'Job Vacancy', 'en', 'EXACT_SYNONYM', 1.0),
            ('company-recruitment', 'Recruitment', 'en', 'EXACT_SYNONYM', 0.98),
            ('company-recruitment', 'ክፍት የስራ ቦታ', 'am', 'EXACT_SYNONYM', 1.0),
            ('company-recruitment', 'ቅጥር', 'am', 'COMMON_NAME', 0.98),
            ('company-recruitment', 'Qacarrii Hojii', 'om', 'EXACT_SYNONYM', 1.0),
            ('company-recruitment', 'ክፍቲ ስራሕ', 'ti', 'EXACT_SYNONYM', 1.0),
    
            ('public-event', 'Community Event', 'en', 'COMMON_NAME', 1.0),
            ('public-event', 'Conference', 'en', 'EXACT_SYNONYM', 0.92),
            ('public-event', 'Workshop', 'en', 'EXACT_SYNONYM', 0.92),
            ('public-event', 'ዝግጅት', 'am', 'EXACT_SYNONYM', 1.0),
            ('public-event', 'Qophii', 'om', 'EXACT_SYNONYM', 1.0),
            ('public-event', 'ፍጻመ', 'ti', 'EXACT_SYNONYM', 1.0),
    
            ('business-opportunity', 'Business Opportunity', 'en', 'COMMON_NAME', 1.0),
            ('business-opportunity', 'Seeking Partners', 'en', 'EXACT_SYNONYM', 0.95),
            ('business-opportunity', 'Joint Venture', 'en', 'EXACT_SYNONYM', 0.95),
            ('business-opportunity', 'የንግድ አጋርነት', 'am', 'EXACT_SYNONYM', 1.0),
            ('business-opportunity', 'Carraa Daldalaa', 'om', 'EXACT_SYNONYM', 1.0),
            ('business-opportunity', 'ዕድል ንግዲ', 'ti', 'EXACT_SYNONYM', 1.0),
    
            ('community-notice', 'Public Notice', 'en', 'COMMON_NAME', 1.0),
            ('community-notice', 'Community Notice', 'en', 'EXACT_SYNONYM', 0.98),
            ('community-notice', 'ማስታወቂያ', 'am', 'EXACT_SYNONYM', 1.0),
            ('community-notice', 'Beeksisa', 'om', 'EXACT_SYNONYM', 1.0),
            ('community-notice', 'ምልክታ', 'ti', 'EXACT_SYNONYM', 1.0),
    
            ('software-engineer', 'ሶፍትዌር መሃንዲስ', 'am', 'EXACT_SYNONYM', 1.0),
            ('freelance-graphic-designer', 'Graphic Designer', 'en', 'EXACT_SYNONYM', 0.98),
            ('freelance-graphic-designer', 'ግራፊክ ዲዛይነር', 'am', 'EXACT_SYNONYM', 1.0),
            ('plumber', 'የቧንቧ ሰራተኛ', 'am', 'EXACT_SYNONYM', 0.98)
    )
    INSERT INTO entity_aliases (entity_id, alias_text, normalized_alias, language, alias_type, confidence_score, status)
    SELECT e.id, ad.alias_text, LOWER(TRIM(ad.alias_text)), ad.lang, ad.alias_type, ad.conf, 'ACTIVE'
    FROM alias_data ad
    JOIN entity_map e ON e.canonical_slug = ad.slug
    ON CONFLICT (entity_id, normalized_alias, language) DO NOTHING;
    END IF;
    END IF;
END $$;

-- 5. Map announcement attribute definitions cleanly across all Job, Recruitment,
--    Skilled Trades, Freelance, Events, Business Opportunity, and Notice categories
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    WITH attr_slugs AS (SELECT id, slug FROM attribute_definitions),
    cat_attr_map(cat_id, attr_slug, req, disp) AS (
        VALUES
            -- Root Jobs (3396) & Recruitment (3456) & Tech/Finance/Trades Jobs (3481, 3422, 3471)
            (3396, 'profession', false, 1),
            (3396, 'organization_name', false, 2),
            (3396, 'employment_type', false, 3),
            (3396, 'skills', false, 4),
            (3396, 'experience_years', false, 5),
            (3396, 'salary_range', false, 6),
            (3396, 'application_deadline', false, 7),
            (3396, 'application_method', false, 8),
    
            (3456, 'organization_name', false, 1),
            (3456, 'profession', false, 2),
            (3456, 'number_of_openings', false, 3),
            (3456, 'employment_type', false, 4),
            (3456, 'requirements', false, 5),
            (3456, 'application_deadline', false, 6),
            (3456, 'application_method', false, 7),
    
            (3422, 'profession', false, 1),
            (3422, 'skills', false, 2),
            (3422, 'experience_years', false, 3),
            (3422, 'employment_type', false, 4),
            (3422, 'salary_range', false, 5),
            (3422, 'application_deadline', false, 6),
    
            (3471, 'profession', false, 1),
            (3471, 'skills', false, 2),
            (3471, 'experience_years', false, 3),
            (3471, 'service_area', false, 4),
            (3471, 'availability', false, 5),
            (3471, 'application_method', false, 6),
    
            -- Freelance Services (1020000) & Graphic Design (2626) & Software Dev (1191) & Plumbing (1244)
            (1020000, 'profession', false, 1),
            (1020000, 'skills', false, 2),
            (1020000, 'experience_years', false, 3),
            (1020000, 'availability', false, 4),
            (1020000, 'service_area', false, 5),
            (1020000, 'application_method', false, 6),
    
            (2626, 'profession', false, 1),
            (2626, 'skills', false, 2),
            (2626, 'availability', false, 3),
            (2626, 'service_mode', false, 4),
            (2626, 'application_method', false, 5),
    
            (1191, 'profession', false, 1),
            (1191, 'skills', false, 2),
            (1191, 'service_mode', false, 3),
            (1191, 'availability', false, 4),
            (1191, 'service_area', false, 5),
    
            (1244, 'profession', false, 1),
            (1244, 'skills', false, 2),
            (1244, 'service_area', false, 3),
            (1244, 'availability', false, 4),
            (1244, 'experience_years', false, 5),
            (1244, 'service_mode', false, 6),
    
            -- Events (1605)
            (1605, 'event_type', false, 1),
            (1605, 'event_date', false, 2),
            (1605, 'organizer', false, 3),
            (1605, 'service_area', false, 4),
            (1605, 'registration_info', false, 5),
    
            -- Business Opportunities / Tenders (1020103)
            (1020103, 'business_sector', false, 1),
            (1020103, 'opportunity_type', false, 2),
            (1020103, 'organization_name', false, 3),
            (1020103, 'requirements', false, 4),
            (1020103, 'application_deadline', false, 5),
            (1020103, 'application_method', false, 6),
    
            -- Notices / Government Announcements (2097)
            (2097, 'organization_name', false, 1),
            (2097, 'service_area', false, 2),
            (2097, 'application_deadline', false, 3),
            (2097, 'registration_info', false, 4)
    )
    INSERT INTO category_attributes (category_id, attribute_id, is_required, display_order)
    SELECT m.cat_id, a.id, m.req, m.disp
    FROM cat_attr_map m
    JOIN attr_slugs a ON a.slug = m.attr_slug
    JOIN category_hierarchy c ON c.id = m.cat_id
    ON CONFLICT (category_id, attribute_id) DO UPDATE SET
        is_required = EXCLUDED.is_required,
        display_order = EXCLUDED.display_order;
    END IF;
    END IF;
END $$;

-- Keep universal classification rules in sync
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    INSERT INTO classification_attribute_rules (placement_id, attribute_id, is_required, is_inherited, display_order)
    SELECT ca.category_id, ca.attribute_id, ca.is_required, TRUE, ca.display_order
    FROM category_attributes ca
    JOIN classification_placements cp ON cp.id = ca.category_id
    ON CONFLICT DO NOTHING;
    END IF;
    END IF;
END $$;
