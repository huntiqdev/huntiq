-- Add enterprise role values used by models.RoleDomainPermissions. Keep this
-- file limited to enum alterations because PostgreSQL executes these outside
-- the migration runner's transaction path.
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'gov_compliance_officer';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'legal_counsel';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'hr_director';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'ciso';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'soc_analyst';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'fraud_investigator';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'compliance_auditor';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'finance_director';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'transaction_auditor';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'tax_controller';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'escrow_reconciler';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'finance_support_agent';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'vip_account_director';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'gold_concierge';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'premium_concierge';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'referral_director';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'retention_specialist';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'kyc_verification_officer';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'product_inspection_officer';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'dispute_refund_officer';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'appeals_officer';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'taxonomy_architect';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'gis_location_specialist';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'content_moderator';
ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'customer_support_lead';
