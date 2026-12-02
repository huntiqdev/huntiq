-- 066_add_ultra_buyer_tier.sql
-- Non-transactional enum extension for buyer_tier to keep unified membership synchronized.
ALTER TYPE buyer_tier ADD VALUE IF NOT EXISTS 'ultra';
