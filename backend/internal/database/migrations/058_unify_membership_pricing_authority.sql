-- 072_unify_membership_pricing_authority.sql
-- Unify conflicting legacy upgrade pricing keys in platform_settings with authoritative membership_plans / *_price_etb keys (Workstream 06).

INSERT INTO platform_settings (key, value, description, updated_by)
SELECT v.k, v.val, v.descr, (SELECT id FROM users WHERE role = 'admin' ORDER BY id ASC LIMIT 1)
FROM (VALUES
    ('seller_ultra_price_etb', '7500', 'Authoritative monthly price for ULTRA Enterprise membership'),
    ('buyer_ultra_price_etb',  '7500', 'Authoritative monthly price for ULTRA Enterprise membership'),
    ('ultra_startup_fee',      '0.75', 'ULTRA startup fee percentage (synced with membership_entitlements)'),
    ('ultra_weekly_increment', '0.05', 'ULTRA weekly increment percentage (synced with membership_entitlements)'),
    ('ultra_max_images',       '35',   'ULTRA max listing images (synced with membership_entitlements)')
) AS v(k, val, descr)
ON CONFLICT (key) DO NOTHING;

-- Synchronize stale legacy buyer upgrade price keys (previously 10000/50000) to match authoritative buyer_*_price_etb
-- Always preserve non-NULL updated_by for settings_change_log trigger integrity.
UPDATE platform_settings ps
SET value = COALESCE((SELECT value FROM platform_settings WHERE key = 'buyer_gold_price_etb'), '200'),
    updated_by = COALESCE(ps.updated_by, (SELECT id FROM users WHERE role = 'admin' ORDER BY id ASC LIMIT 1)),
    updated_at = NOW()
WHERE ps.key = 'buyer_gold_upgrade_price'
  AND ps.value = '10000';

UPDATE platform_settings ps
SET value = COALESCE((SELECT value FROM platform_settings WHERE key = 'buyer_premium_price_etb'), '500'),
    updated_by = COALESCE(ps.updated_by, (SELECT id FROM users WHERE role = 'admin' ORDER BY id ASC LIMIT 1)),
    updated_at = NOW()
WHERE ps.key = 'buyer_premium_upgrade_price'
  AND ps.value = '50000';
