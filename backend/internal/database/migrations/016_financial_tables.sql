-- ============================================================================
-- 018_financial_tables.sql
-- Tables: financial_actuals, financial_assumptions, financial_audit_logs,
--         financial_scenarios, financial_tax_rules
-- Consolidated from: 018 + 019 + 020 + 021 + 022
-- ============================================================================

-- Table: financial_actuals
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS period_month character varying(7) NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS currency character varying(10) DEFAULT 'ETB'::character varying NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS active_users integer DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS completed_transactions integer DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS gross_merchandise_volume numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS commission_revenue numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS listing_fee_revenue numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS subscription_revenue numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS other_revenue numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS infra_cost_actual numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS staffing_cost_actual numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS marketing_cost_actual numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS admin_cost_actual numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS vat_collected_actual numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS vat_paid_actual numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS income_tax_paid_actual numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS closing_cash_balance numeric(15,2) DEFAULT 0 NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS is_audited boolean DEFAULT false NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS data_source character varying(100) DEFAULT 'manual_entry'::character varying NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS notes text;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE financial_actuals ADD COLUMN IF NOT EXISTS updated_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_actuals' AND constraint_name = 'financial_actuals_period_month_key'
    ) THEN
        ALTER TABLE ONLY financial_actuals ADD CONSTRAINT financial_actuals_period_month_key UNIQUE (period_month);
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_actuals' AND constraint_name = 'financial_actuals_pkey'
    ) THEN
        ALTER TABLE ONLY financial_actuals ADD CONSTRAINT financial_actuals_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_financial_actuals_period ON financial_actuals USING btree (period_month);

-- Table: financial_scenarios (must exist before financial_assumptions FK)
ALTER TABLE financial_scenarios ADD COLUMN IF NOT EXISTS name character varying(100) NOT NULL;
ALTER TABLE financial_scenarios ADD COLUMN IF NOT EXISTS description text;
ALTER TABLE financial_scenarios ADD COLUMN IF NOT EXISTS is_active boolean DEFAULT true NOT NULL;
ALTER TABLE financial_scenarios ADD COLUMN IF NOT EXISTS created_by integer;
ALTER TABLE financial_scenarios ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE financial_scenarios ADD COLUMN IF NOT EXISTS updated_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_scenarios' AND constraint_name = 'financial_scenarios_pkey'
    ) THEN
        ALTER TABLE ONLY financial_scenarios ADD CONSTRAINT financial_scenarios_pkey PRIMARY KEY (id);
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_scenarios' AND constraint_name = 'financial_scenarios_created_by_fkey'
    ) THEN
        ALTER TABLE ONLY financial_scenarios ADD CONSTRAINT financial_scenarios_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;

-- Table: financial_assumptions
ALTER TABLE financial_assumptions ADD COLUMN IF NOT EXISTS scenario_id character varying(50) NOT NULL;
ALTER TABLE financial_assumptions ADD COLUMN IF NOT EXISTS section character varying(50) NOT NULL;
ALTER TABLE financial_assumptions ADD COLUMN IF NOT EXISTS assumptions_json jsonb NOT NULL;
ALTER TABLE financial_assumptions ADD COLUMN IF NOT EXISTS updated_by integer;
ALTER TABLE financial_assumptions ADD COLUMN IF NOT EXISTS updated_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_assumptions' AND constraint_name = 'financial_assumptions_pkey'
    ) THEN
        ALTER TABLE ONLY financial_assumptions ADD CONSTRAINT financial_assumptions_pkey PRIMARY KEY (id);
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_assumptions' AND constraint_name = 'uq_scenario_section'
    ) THEN
        ALTER TABLE ONLY financial_assumptions ADD CONSTRAINT uq_scenario_section UNIQUE (scenario_id, section);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_financial_assumptions_scenario ON financial_assumptions USING btree (scenario_id);
DO $$ BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'financial_scenarios' AND column_name = 'id' AND data_type = 'integer'
    ) THEN
        ALTER TABLE financial_scenarios ALTER COLUMN id TYPE character varying(50);
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_assumptions' AND constraint_name = 'financial_assumptions_scenario_id_fkey'
    ) THEN
        ALTER TABLE ONLY financial_assumptions ADD CONSTRAINT financial_assumptions_scenario_id_fkey FOREIGN KEY (scenario_id) REFERENCES financial_scenarios(id) ON DELETE CASCADE;
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_assumptions' AND constraint_name = 'financial_assumptions_updated_by_fkey'
    ) THEN
        ALTER TABLE ONLY financial_assumptions ADD CONSTRAINT financial_assumptions_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;

-- Table: financial_audit_logs
ALTER TABLE financial_audit_logs ADD COLUMN IF NOT EXISTS user_id integer;
ALTER TABLE financial_audit_logs ADD COLUMN IF NOT EXISTS scenario_id character varying(50);
ALTER TABLE financial_audit_logs ADD COLUMN IF NOT EXISTS action character varying(100) NOT NULL;
ALTER TABLE financial_audit_logs ADD COLUMN IF NOT EXISTS details jsonb NOT NULL;
ALTER TABLE financial_audit_logs ADD COLUMN IF NOT EXISTS ip_address character varying(45);
ALTER TABLE financial_audit_logs ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_audit_logs' AND constraint_name = 'financial_audit_logs_pkey'
    ) THEN
        ALTER TABLE ONLY financial_audit_logs ADD CONSTRAINT financial_audit_logs_pkey PRIMARY KEY (id);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_financial_audit_logs_created ON financial_audit_logs USING btree (created_at DESC);
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_audit_logs' AND constraint_name = 'financial_audit_logs_user_id_fkey'
    ) THEN
        ALTER TABLE ONLY financial_audit_logs ADD CONSTRAINT financial_audit_logs_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;

-- Table: financial_tax_rules
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS jurisdiction character varying(50) DEFAULT 'ET'::character varying NOT NULL;
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS rule_code character varying(50) NOT NULL;
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS rule_name character varying(150) NOT NULL;
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS category character varying(50) NOT NULL;
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS standard_rate numeric(6,4);
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS threshold_amount numeric(15,2);
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS effective_date date NOT NULL;
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS source_citation text NOT NULL;
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS source_url text;
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS is_verified boolean DEFAULT false NOT NULL;
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS reviewer_notes text;
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS created_at timestamp with time zone DEFAULT now() NOT NULL;
ALTER TABLE financial_tax_rules ADD COLUMN IF NOT EXISTS updated_at timestamp with time zone DEFAULT now() NOT NULL;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_tax_rules' AND constraint_name = 'financial_tax_rules_pkey'
    ) THEN
        ALTER TABLE ONLY financial_tax_rules ADD CONSTRAINT financial_tax_rules_pkey PRIMARY KEY (id);
    END IF;
END $$;
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'financial_tax_rules' AND constraint_name = 'financial_tax_rules_rule_code_key'
    ) THEN
        ALTER TABLE ONLY financial_tax_rules ADD CONSTRAINT financial_tax_rules_rule_code_key UNIQUE (rule_code);
    END IF;
END $$;
