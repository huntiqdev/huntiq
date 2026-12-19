-- Migration 061: Support Three Pillars (Sell, Rent, Announce) and Flexible Pricing
-- Huntiq Enterprise Architecture Upgrade
--
-- Only the enum extension lives here. Every statement that USES the new
-- 'announce' value moved to 077_three_pillars_enum_usage.sql because
-- PostgreSQL disallows using a newly added enum value inside the same
-- transaction that added it.

DO $$
BEGIN
    BEGIN
        ALTER TYPE listing_type ADD VALUE IF NOT EXISTS 'announce';
    EXCEPTION WHEN duplicate_object THEN
        NULL;
    END;
END $$;
