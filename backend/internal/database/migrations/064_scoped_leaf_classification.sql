-- Classification resolution is scoped by subject system and language, and only
-- returns reviewed leaf categories that can accept a promoted listing.

ALTER TABLE category_hierarchy
    ADD COLUMN IF NOT EXISTS review_reasons text[] NOT NULL DEFAULT '{}'::text[];

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_category_review_reasons_require_review') THEN
        ALTER TABLE category_hierarchy
            ADD CONSTRAINT chk_category_review_reasons_require_review
            CHECK (needs_review OR cardinality(review_reasons) = 0);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_category_hierarchy_listing_scope
    ON category_hierarchy (classification_system_code, is_active, is_archived, needs_review, is_leaf, display_order);

CREATE INDEX IF NOT EXISTS idx_category_aliases_category_language
    ON category_aliases (category_id, language);

-- These repeated marketing/configuration descriptors encode listing attributes,
-- not product/service identity. Keep their IDs for old listings, but require
-- editorial review before they can be selected again.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = 1384) THEN
        UPDATE category_hierarchy c
        SET needs_review = true,
            review_reasons = ARRAY(
                SELECT DISTINCT reason
                FROM unnest(COALESCE(c.review_reasons, '{}'::text[]) || ARRAY['generated_attribute_variant']::text[]) AS reason
                ORDER BY reason
            ),
            updated_at = NOW()
        WHERE c.is_active = true AND c.is_archived = false
          AND c.name_en ILIKE ANY (ARRAY[
              'Standard Industrial%', 'Custom Fabricated%', 'Commercial Grade%',
              'Automated Precision%', 'Specialized Heavy%', 'Compact Modular%',
              'Reinforced Weather-Resistant%', 'Digital Intelligent%', 'Premium Grade%',
              'Heavy-Duty Commercial%', 'Eco-Friendly Energy-Saving%', 'Compact Portable%',
              'Digital Automated%', 'High-Capacity Multi-Function%', 'Reinforced Weatherproof%'
          ])
        ;
    ELSE
        RAISE NOTICE '064: taxonomy DML skipped — parent id 1384 not present';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = 1384) THEN
        UPDATE category_hierarchy c
        SET needs_review = true,
            review_reasons = ARRAY(
                SELECT DISTINCT reason
                FROM unnest(COALESCE(c.review_reasons, '{}'::text[]) || ARRAY['generic_specialized_placeholder']::text[]) AS reason
                ORDER BY reason
            ),
            updated_at = NOW()
        WHERE c.is_active = true AND c.is_archived = false AND c.slug LIKE 'specialized-custom-%'
        ;
    ELSE
        RAISE NOTICE '064: taxonomy DML skipped — parent id 1384 not present';
    END IF;
END $$;


-- This list is generated from stable IDs because POSIX alpha classes vary by database locale.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = 1384) THEN
        UPDATE category_hierarchy c
        SET needs_review = true,
            review_reasons = ARRAY(
                SELECT DISTINCT reason
                FROM unnest(COALESCE(c.review_reasons, '{}'::text[]) || ARRAY['suspect_truncated_translation']::text[]) AS reason
                ORDER BY reason
            ),
            updated_at = NOW()
        WHERE c.is_active = true AND c.is_archived = false
          AND c.id = ANY (ARRAY[325, 352, 353, 355, 471, 509, 510, 517, 518, 520, 564, 565, 566, 567, 569, 570, 571, 572, 575, 576, 577, 580, 582, 589, 590, 591, 592, 595, 596, 597, 599, 600, 601, 602, 604, 606, 607, 610, 611, 613, 615, 616, 617, 618, 620, 621, 622, 623, 625, 626, 627, 628, 630, 631, 632, 633, 634, 636, 637, 638, 645, 646, 647, 648, 666, 667, 668, 671, 672, 673, 674, 676, 678, 679, 692, 693, 694, 695, 697, 699, 700, 702, 703, 704, 705, 712, 713, 714, 715, 717, 718, 719, 721, 722, 723, 724, 726, 727, 728, 729, 731, 732, 733, 734, 737, 738, 739, 740, 742, 743, 744, 745, 747, 748, 749, 750, 752, 753, 754, 755, 757, 758, 759, 760, 762, 763, 764, 765, 767, 768, 769, 770, 772, 773, 775, 777, 778, 779, 780, 783, 784, 785, 788, 789, 790, 791, 793, 794, 795, 796, 798, 799, 800, 801, 803, 804, 805, 806, 808, 809, 810, 811, 813, 814, 815, 816, 818, 819, 820, 821, 823, 824, 825, 826, 875, 876, 877, 878, 880, 881, 882, 883, 885, 886, 887, 888, 890, 891, 892, 893, 895, 896, 897, 898, 900, 901, 902, 903, 906, 908, 911, 912, 913, 916, 917, 918, 920, 921, 922, 923, 926, 927, 928, 929, 931, 932, 933, 934, 936, 937, 938, 941, 942, 943, 945, 947, 948, 950, 952, 954, 955, 956, 963, 964, 965, 966, 968, 969, 970, 971, 974, 975, 976, 977, 979, 980, 981, 982, 984, 985, 986, 987, 989, 990, 991, 992, 994, 995, 996, 997, 999, 1000, 1001, 1002, 1004, 1005, 1006, 1007, 1009, 1010, 1011, 1012, 1014, 1015, 1016, 1017, 1019, 1020, 1021, 1022, 1024, 1025, 1026, 1027, 1029, 1030, 1031, 1032, 1035, 1036, 1037, 1038, 1040, 1041, 1042, 1043, 1045, 1046, 1047, 1048, 1050, 1052, 1053, 1055, 1056, 1057, 1058, 1060, 1061, 1062, 1063, 1065, 1066, 1067, 1068, 1070, 1071, 1072, 1073, 1075, 1076, 1077, 1078, 1080, 1081, 1082, 1083, 1086, 1087, 1088, 1089, 1091, 1092, 1094, 1096, 1097, 1098, 1099, 1101, 1102, 1103, 1104, 1107, 1108, 1109, 1111, 1112, 1114, 1116, 1117, 1118, 1119, 1124, 1126, 1127, 1129, 1224, 1243, 1244, 1287, 1288, 1289, 1290, 1299, 1300, 1302, 1385, 1386, 1387, 1388, 1395, 1396, 1397, 1398, 1400, 1401, 1402, 1403, 1405, 1407, 1408, 1421, 1422, 1423, 1424, 1438, 1439, 1441, 1454, 1455, 1456, 1457, 1459, 1460, 1461, 1462, 1464, 1465, 1466, 1467, 1469, 1470, 1471, 1472, 1474, 1475, 1476, 1477, 1487, 1489, 1490, 1491, 1492, 1504, 1505, 1506, 1507, 1510, 1515, 1516, 1517, 1518, 1520, 1521, 1522, 1523, 1525, 1527, 1528, 1529, 1530, 1531, 1532, 1533, 1535, 1536, 1537, 1538, 1540, 1541, 1542, 1543, 1545, 1546, 1547, 1548, 1551, 1552, 1553, 1556, 1557, 1558, 1559, 1561, 1562, 1563, 1564, 1566, 1567, 1571, 1572, 1573, 1576, 1577, 1578, 1579, 1581, 1582, 1587, 1588, 1589, 1591, 1592, 1593, 1594, 1596, 1601, 1602, 1603, 1604, 1607, 1608, 1609, 1610, 1612, 1613, 1615, 1617, 1618, 1619, 1620, 1622, 1624, 1625, 1627, 1628, 1629, 1630, 1632, 1633, 1634, 1635, 1637, 1638, 1639, 1640, 1642, 1643, 1644, 1645, 1647, 1648, 1649, 1650, 1657, 1661, 1664, 1665, 1669, 1673, 1685, 1689, 1695, 1747, 1763, 1765, 1766, 1767, 1768, 1770, 1771, 1772, 1773, 1775, 1776, 1777, 1778, 1780, 1781, 1782, 1783, 1787, 1796, 1800, 1801, 1802, 1803, 1804, 1807, 1808, 1811, 1812, 1813, 1841, 1842, 1843, 1844, 1851, 1852, 1853, 1854, 1861, 1862, 1863, 1864, 1886, 1887, 1898, 1906, 1907, 1908, 1909, 1911, 1929, 1934, 1935, 1936, 1937, 1939, 1940, 1941, 1942, 1945, 1949, 1954, 1959, 1960, 1961, 1962, 1969, 1970, 1971, 1972, 1975, 1976, 1977, 1978, 1980, 1981, 1982, 1983, 1985, 1986, 1987, 1988, 1990, 1991, 1992, 1995, 2000, 2002, 2003, 2005, 2006, 2007, 2008, 2010, 2011, 2012, 2013, 2015, 2016, 2017, 2018, 2021, 2023, 2026, 2027, 2029, 2031, 2032, 2033, 2036, 2037, 2038, 2039, 2041, 2042, 2043, 2044, 2046, 2047, 2048, 2049, 2051, 2052, 2054, 2056, 2058, 2059, 2061, 2062, 2064, 2065, 2067, 2068, 2069, 2070, 2071, 2072, 2073, 2074, 2082, 2083, 2084, 2085, 2087, 2088, 2089, 2090, 2092, 2093, 2094, 2095, 2097, 2098, 2099, 2102, 2103, 2104, 2105, 2107, 2108, 2109, 2110, 2112, 2113, 2114, 2115, 2117, 2118, 2119, 2140, 2214, 2215, 2216, 2217, 2219, 2220, 2221, 2222, 2224, 2225, 2226, 2227, 2229, 2230, 2231, 2232, 2234, 2235, 2236, 2239, 2240, 2241, 2244, 2245, 2246, 2247, 2249, 2250, 2251, 2252, 2254, 2255, 2256, 2257, 2259, 2260, 2261, 2264, 2265, 2266, 2267, 2270, 2272, 2275, 2276, 2277, 2278, 2295, 2296, 2297, 2298, 2301, 2302, 2303, 2307, 2407, 2408, 2410, 2412, 2413, 2414, 2415, 2419, 2422, 2423, 2424, 2425, 2434, 2435, 2437, 2438, 2439, 2440, 2442, 2443, 2444, 2445, 2447, 2448, 2449, 2450, 2542, 2598, 2601, 2612, 2614, 2668, 2669, 2670, 2671, 2684, 2685, 2686, 2698, 2699, 2701, 2703, 2704, 2705, 2706, 2762, 2772, 2836, 2845, 2846, 2847, 2848, 2850, 2851, 2852, 2853, 2855, 2856, 2857, 2868, 2870, 2871, 2872, 2876, 2880, 2881, 2882, 2883, 2886, 2887, 2888, 2889, 2891, 2897, 2903, 2911, 2912, 2913, 2914, 2916, 2917, 2918, 2919, 2968, 2969, 2970, 2971, 2973, 2979, 2980, 2981, 2984, 2985, 2986, 2993, 2994, 2995, 2996, 2998, 3001, 3004, 3005, 3006, 3007, 3009, 3010, 3011, 3012, 3014, 3015, 3016, 3017, 3019, 3020, 3021, 3022, 3029, 3030, 3031, 3032, 3034, 3035, 3036, 3037, 3039, 3040, 3041, 3042, 3044, 3045, 3046, 3047, 3055, 3056, 3058, 3060, 3061, 3062, 3063, 3082, 3091, 3092, 3093, 3094, 3096, 3097, 3098, 3099, 3104, 3106, 3108, 3109, 3111, 3112, 3113, 3114, 3116, 3117, 3119, 3121, 3123, 3124, 3166, 3170, 3174, 3178, 3183, 3189, 3190, 3191, 3193, 3194, 3195, 3196, 3289, 3311, 3312, 3313, 3314, 3316, 3317, 3318, 3319, 3321, 3322, 3323, 3324, 3326, 3327, 3328, 3336, 3337, 3338, 3341, 3342, 3343, 3344, 3346, 3347, 3348, 3349, 3352, 3353, 3355, 3357, 3358, 3359, 3360, 3362, 3363, 3365, 3367, 3368, 3369, 3370, 3372, 3374, 3375, 3378, 3379, 3380, 3382, 3383, 3384, 3385, 3387, 3388, 3389, 3390, 3392, 3393, 3394, 3395, 1013004, 1020070, 1020130, 2000073]::integer[])
        ;
    ELSE
        RAISE NOTICE '064: taxonomy DML skipped — parent id 1384 not present';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = 1384) THEN
        UPDATE category_hierarchy c
        SET review_reasons = ARRAY['editorial_review']::text[], updated_at = NOW()
        WHERE c.needs_review = true AND COALESCE(array_length(c.review_reasons, 1), 0) = 0
        ;
    ELSE
        RAISE NOTICE '064: taxonomy DML skipped — parent id 1384 not present';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF NOT EXISTS (
        SELECT 1 FROM category_hierarchy
        WHERE id = 1384 AND classification_system_code = 'SYS_PROD' AND slug = 'computer-peripherals'
    ) THEN
        RAISE EXCEPTION 'Expected SYS_PROD Computer Peripherals parent (id 1384) was not found';
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM category_hierarchy
        WHERE id = 1386 AND classification_system_code = 'SYS_PROD' AND parent_id = 1384
    ) THEN
        RAISE EXCEPTION 'Expected SYS_PROD Computer Keyboard category (id 1386) was not found';
    END IF;
    IF EXISTS (
        SELECT 1 FROM category_hierarchy WHERE slug = 'computer-keyboards' AND id <> 1386
    ) THEN
        RAISE EXCEPTION 'The computer-keyboards slug is already assigned to another category';
    END IF;
    IF EXISTS (
        SELECT 1 FROM category_hierarchy WHERE slug = 'computer-mice' AND id <> 2000073
    ) THEN
        RAISE EXCEPTION 'The computer-mice slug is already assigned to another category';
    END IF;
    IF EXISTS (
        SELECT 1 FROM category_hierarchy
        WHERE id = 2000073 AND NOT (classification_system_code = 'SYS_PROD' AND slug = 'computer-mice' AND parent_id = 1384)
    ) THEN
        RAISE EXCEPTION 'Category ID 2000073 is already assigned to a different taxonomy node';
    END IF;
    ELSE
        RAISE NOTICE '064: taxonomy assertion block skipped — category_hierarchy is empty (fresh database before cmd/seed)';
    END IF;
END $$;

-- Computer peripherals lacked a distinct mouse category. Preserve every existing
-- category ID and add one stable leaf for future listings. Linguistic review is
-- deliberately required before this node can be selected by sellers.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = 1384) THEN
        INSERT INTO category_hierarchy (
            id, parent_id, classification_system_code, name_en, name_am, name_om, name_ti,
            slug, description, level, path, display_order, icon, is_active, is_leaf, is_archived, needs_review, review_reasons
        ) VALUES (
            2000073, 1384, 'SYS_PROD', 'Computer Mice', 'የኮምፒውተር ማውሶች', 'Maawusii Kompitaraa', 'ማውስ ኮምፒተር',
            'computer-mice', 'Computer pointing devices and mouse accessories.', 2, '/1/1384/2000073/', 0,
            'Mouse', true, true, false, true, ARRAY['suspect_truncated_translation']::text[]
        )
        ON CONFLICT (id) DO UPDATE SET
            parent_id = EXCLUDED.parent_id,
            classification_system_code = EXCLUDED.classification_system_code,
            name_en = EXCLUDED.name_en,
            name_am = EXCLUDED.name_am,
            name_om = EXCLUDED.name_om,
            name_ti = EXCLUDED.name_ti,
            slug = EXCLUDED.slug,
            description = EXCLUDED.description,
            level = EXCLUDED.level,
            path = EXCLUDED.path,
            is_active = EXCLUDED.is_active,
            is_leaf = EXCLUDED.is_leaf,
            is_archived = EXCLUDED.is_archived,
            needs_review = EXCLUDED.needs_review,
            review_reasons = EXCLUDED.review_reasons,
            updated_at = NOW()
        ;
    ELSE
        RAISE NOTICE '064: taxonomy DML skipped — parent id 1384 not present';
    END IF;
END $$;


DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy WHERE id = 1384) THEN
        UPDATE category_hierarchy
        SET slug = 'computer-keyboards',
            name_am = 'ኪቦርዶች',
            name_om = 'Kiiboordota',
            name_ti = 'ኪቦርዳት',
            i18n = jsonb_build_object('en', 'Keyboards', 'am', 'ኪቦርዶች', 'om', 'Kiiboordota', 'ti', 'ኪቦርዳት'),
            needs_review = true,
            review_reasons = ARRAY['suspect_truncated_translation']::text[],
            updated_at = NOW()
        WHERE id = 1386
        ;
    ELSE
        RAISE NOTICE '064: taxonomy DML skipped — parent id 1384 not present';
    END IF;
END $$;


INSERT INTO category_redirects (source_slug, destination_id, redirect_type, reason)
SELECT 'keyboards-mice', 1386, 'PERMANENT', 'Keyboard category separated from the new computer mouse category while preserving the existing ID.'
WHERE EXISTS (SELECT 1 FROM category_hierarchy WHERE id = 1386)
  AND NOT EXISTS (SELECT 1 FROM category_redirects WHERE LOWER(source_slug) = 'keyboards-mice');


-- Manual canonical IDs must advance the serial sequence before later admin inserts.
SELECT setval(pg_get_serial_sequence('category_hierarchy', 'id'), COALESCE(MAX(id), 1), true)
FROM category_hierarchy;

-- Earlier seed aliases were attached to the non-selectable Computer Peripherals
-- parent. Move keyboard aliases to its leaf and mouse aliases to the new leaf.
DELETE FROM category_aliases
WHERE category_id = 1384
  AND LOWER(TRIM(alias)) IN ('mouse', 'computer mouse', 'wireless mouse', 'keyboard', 'ማውዝ', 'mawuusii');

DELETE FROM category_aliases
WHERE category_id = 1386
  AND LOWER(TRIM(alias)) IN (
      'mouse', 'mice', 'computer mouse', 'wireless mouse',
      'keyboards & mice', 'kibord fi maawusii'
  );

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    IF EXISTS (SELECT 1 FROM category_hierarchy) THEN
    INSERT INTO category_aliases (category_id, alias, language)
    VALUES
        (1386, 'keyboard', 'en'),
        (1386, 'keyboards', 'en'),
        (1386, 'computer keyboards', 'en'),
        (2000073, 'mouse', 'en'),
        (2000073, 'computer mouse', 'en'),
        (2000073, 'wireless mouse', 'en'),
        (2000073, 'ማውዝ', 'am'),
        (2000073, 'mawuusii', 'om')
    ON CONFLICT DO NOTHING;
    END IF;
    END IF;
END $$;

CREATE OR REPLACE FUNCTION public.resolve_category_intent_multisource(
    p_term text,
    p_limit integer,
    p_system_code text,
    p_language text
)
RETURNS TABLE (
    out_category_id integer,
    out_name_en character varying,
    out_name_am character varying,
    out_name_om character varying,
    out_name_ti character varying,
    out_system_code character varying,
    out_needs_review boolean,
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
    v_language text;
BEGIN
    v_clean := LOWER(TRIM(REGEXP_REPLACE(COALESCE(p_term, ''), '\s+', ' ', 'g')));
    v_language := CASE WHEN LOWER(TRIM(COALESCE(p_language, ''))) IN ('or', 'om') THEN 'om'
                       WHEN LOWER(TRIM(COALESCE(p_language, ''))) IN ('am', 'ti') THEN LOWER(TRIM(p_language))
                       WHEN LOWER(TRIM(COALESCE(p_language, ''))) = 'all' THEN 'all'
                       ELSE 'en' END;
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
        SELECT c.id, c.name_en, c.name_am, c.name_om, c.name_ti,
               c.classification_system_code, c.needs_review, c.slug, c.level, c.path,
               100.0::double precision AS score,
               'exact_category_name'::text AS match_source
        FROM category_hierarchy c
        WHERE c.is_active = true AND c.is_archived = false AND c.is_leaf = true AND c.needs_review = false
          AND (p_system_code IS NULL OR p_system_code = '' OR c.classification_system_code = p_system_code)
          AND NOT EXISTS (
              SELECT 1 FROM category_hierarchy review_ancestor
              WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
          )
          AND (
              LOWER(c.name_en) IN (v_clean, v_singular, v_plural)
              OR LOWER(COALESCE(c.name_am, '')) = v_clean
              OR LOWER(COALESCE(c.name_om, '')) = v_clean
              OR LOWER(COALESCE(c.name_ti, '')) = v_clean
              OR LOWER(c.slug) IN (v_clean, v_singular, v_plural)
          )

        UNION ALL

        SELECT c.id, c.name_en, c.name_am, c.name_om, c.name_ti,
               c.classification_system_code, c.needs_review, c.slug, c.level, c.path,
               90.0::double precision AS score,
               'exact_alias'::text AS match_source
        FROM category_aliases a
        JOIN category_hierarchy c ON c.id = a.category_id
        WHERE c.is_active = true AND c.is_archived = false AND c.is_leaf = true AND c.needs_review = false
          AND (p_system_code IS NULL OR p_system_code = '' OR c.classification_system_code = p_system_code)
          AND NOT EXISTS (
              SELECT 1 FROM category_hierarchy review_ancestor
              WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
          )
          AND (v_language = 'all' OR COALESCE(NULLIF(a.language, ''), 'und') IN (v_language, 'und'))
          AND LOWER(TRIM(a.alias)) IN (v_clean, v_singular, v_plural)

        UNION ALL

        SELECT c.id, c.name_en, c.name_am, c.name_om, c.name_ti,
               c.classification_system_code, c.needs_review, c.slug, c.level, c.path,
               72.0::double precision AS score,
               'prefix_match'::text AS match_source
        FROM category_hierarchy c
        WHERE char_length(v_clean) >= 3
          AND c.is_active = true AND c.is_archived = false AND c.is_leaf = true AND c.needs_review = false
          AND (p_system_code IS NULL OR p_system_code = '' OR c.classification_system_code = p_system_code)
          AND NOT EXISTS (
              SELECT 1 FROM category_hierarchy review_ancestor
              WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
          )
          AND (
              c.name_en ILIKE v_clean || '%'
              OR COALESCE(c.name_am, '') LIKE v_clean || '%'
              OR COALESCE(c.name_om, '') ILIKE v_clean || '%'
              OR COALESCE(c.name_ti, '') LIKE v_clean || '%'
              OR c.slug ILIKE v_clean || '%'
          )

        UNION ALL

        SELECT c.id, c.name_en, c.name_am, c.name_om, c.name_ti,
               c.classification_system_code, c.needs_review, c.slug, c.level, c.path,
               48.0::double precision AS score,
               'substring_match'::text AS match_source
        FROM category_hierarchy c
        WHERE char_length(v_clean) >= 4 AND POSITION(' ' IN v_clean) > 0
          AND c.is_active = true AND c.is_archived = false AND c.is_leaf = true AND c.needs_review = false
          AND (p_system_code IS NULL OR p_system_code = '' OR c.classification_system_code = p_system_code)
          AND NOT EXISTS (
              SELECT 1 FROM category_hierarchy review_ancestor
              WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
          )
          AND (
              c.name_en ILIKE v_like
              OR COALESCE(c.name_am, '') LIKE v_like
              OR COALESCE(c.name_om, '') ILIKE v_like
              OR COALESCE(c.name_ti, '') LIKE v_like
              OR EXISTS (
                  SELECT 1 FROM category_aliases a
                  WHERE a.category_id = c.id
                    AND (v_language = 'all' OR COALESCE(NULLIF(a.language, ''), 'und') IN (v_language, 'und'))
                    AND a.alias ILIKE v_like
              )
          )
    ),
    deduped AS (
        SELECT cm.id, cm.name_en, cm.name_am, cm.name_om, cm.name_ti,
               cm.classification_system_code, cm.needs_review, cm.slug, cm.level, cm.path,
               (ARRAY_AGG(cm.match_source ORDER BY cm.score DESC, cm.match_source))[1] AS match_source,
               MAX(cm.score) - (cm.level * 2.0) AS effective_score
        FROM candidate_matches cm
        GROUP BY cm.id, cm.name_en, cm.name_am, cm.name_om, cm.name_ti,
                 cm.classification_system_code, cm.needs_review, cm.slug, cm.level, cm.path
    )
    SELECT d.id, d.name_en, d.name_am, d.name_om, d.name_ti,
           d.classification_system_code, d.needs_review, d.slug, d.level, d.path::text,
           d.effective_score, d.match_source
    FROM deduped d
    ORDER BY d.effective_score DESC, d.level ASC, d.id ASC
    LIMIT p_limit;
END;
$function$;

COMMENT ON FUNCTION public.resolve_category_intent_multisource(text, integer, text, text) IS
    'Language and classification-system scoped search. Only active, reviewed leaf categories can be returned for listing classification.';
COMMENT ON FUNCTION public.resolve_category_intent_multisource(text, integer) IS
    'Backwards-compatible unscoped multilingual search restricted to active, reviewed leaf categories.';

-- Keep the pre-existing two-argument contract safe for older clients. New listing
-- flows must use the scoped overload above; the compatibility overload still
-- returns only selectable leaves and searches aliases in all supported languages.
CREATE OR REPLACE FUNCTION public.resolve_category_intent_multisource(
    p_term text,
    p_limit integer DEFAULT 8
)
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
LANGUAGE sql
STABLE
AS $compatibility_function$
    SELECT scoped.out_category_id, scoped.out_name_en, scoped.out_name_am, scoped.out_name_om,
           scoped.out_name_ti, scoped.out_slug, scoped.out_level, scoped.out_path,
           scoped.out_score, scoped.out_match_source
    FROM public.resolve_category_intent_multisource(p_term, p_limit, '', 'all') scoped;
$compatibility_function$;

CREATE OR REPLACE FUNCTION public.resolve_category_by_alias(p_term text)
RETURNS integer
LANGUAGE plpgsql
STABLE
AS $scalar_function$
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
    WHERE c.is_active = true AND c.is_archived = false AND c.is_leaf = true AND c.needs_review = false
      AND NOT EXISTS (
          SELECT 1 FROM category_hierarchy review_ancestor
          WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
      )
      AND LOWER(TRIM(a.alias)) = v_clean
    HAVING COUNT(DISTINCT a.category_id) = 1;
    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    SELECT MIN(c.id) INTO v_cat_id
    FROM category_hierarchy c
    WHERE c.is_active = true AND c.is_archived = false AND c.is_leaf = true AND c.needs_review = false
      AND NOT EXISTS (
          SELECT 1 FROM category_hierarchy review_ancestor
          WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
      )
      AND (
          LOWER(c.slug) = v_clean OR LOWER(c.name_en) = v_clean
          OR LOWER(COALESCE(c.name_am, '')) = v_clean
          OR LOWER(COALESCE(c.name_om, '')) = v_clean
          OR LOWER(COALESCE(c.name_ti, '')) = v_clean
      )
    HAVING COUNT(DISTINCT c.id) = 1;
    IF v_cat_id IS NOT NULL THEN
        RETURN v_cat_id;
    END IF;

    SELECT MIN(r.destination_id) INTO v_cat_id
    FROM category_redirects r
    JOIN category_hierarchy c ON c.id = r.destination_id
    WHERE LOWER(r.source_slug) = v_clean
      AND c.is_active = true AND c.is_archived = false AND c.is_leaf = true AND c.needs_review = false
      AND NOT EXISTS (
          SELECT 1 FROM category_hierarchy review_ancestor
          WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
      )
    HAVING COUNT(DISTINCT r.destination_id) = 1;

    RETURN v_cat_id;
END;
$scalar_function$;

COMMENT ON FUNCTION public.resolve_category_by_alias(text) IS
    'Exact-only scalar resolution. Ambiguous terms and categories that are inactive, non-leaf, or under review return NULL.';
