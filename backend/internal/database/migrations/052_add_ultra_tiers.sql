-- 065_add_ultra_tiers.sql
-- Non-transactional enum extensions for ULTRA enterprise membership.
-- Consolidated from: 065_add_ultra_seller_tier + 066_add_ultra_buyer_tier
ALTER TYPE seller_tier ADD VALUE IF NOT EXISTS 'ultra';
ALTER TYPE buyer_tier ADD VALUE IF NOT EXISTS 'ultra';
