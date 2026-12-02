-- 065_add_ultra_seller_tier.sql
-- Non-transactional enum extension for seller_tier to support ULTRA enterprise membership.
ALTER TYPE seller_tier ADD VALUE IF NOT EXISTS 'ultra';
