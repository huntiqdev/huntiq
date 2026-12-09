-- HUNTIQ broker model repair.
-- Additive only: preserves existing enquiry, transaction, payment, and rental data.
-- Recovery: this is forward-only because it reclassifies signed legacy seller
-- reports and replaces financial views/functions. Roll back only to application
-- code that still excludes tx_scope='reported_agreement'; never restore legacy
-- unscoped financial queries. Reverting the data classification requires a
-- reviewed restore/recovery plan from a pre-migration backup. Keep all history.

ALTER TABLE order_requests
    ADD COLUMN IF NOT EXISTS buyer_id INTEGER,
    ADD COLUMN IF NOT EXISTS contacted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS closed_at TIMESTAMPTZ;

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'order_requests'
          AND constraint_name = 'order_requests_buyer_id_fkey'
    ) THEN
        ALTER TABLE order_requests
            ADD CONSTRAINT order_requests_buyer_id_fkey
            FOREIGN KEY (buyer_id) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_order_requests_buyer_created
    ON order_requests (buyer_id, created_at DESC) WHERE buyer_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS order_request_status_history (
    id BIGSERIAL PRIMARY KEY,
    order_request_id INTEGER REFERENCES order_requests(id) ON DELETE SET NULL,
    actor_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    actor_role VARCHAR(30) NOT NULL,
    from_status VARCHAR(20) NOT NULL,
    to_status VARCHAR(20) NOT NULL,
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_order_request_history_order
    ON order_request_status_history (order_request_id, created_at DESC);

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS availability_status VARCHAR(32) NOT NULL DEFAULT 'available';
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'products'
          AND constraint_name = 'products_availability_status_check'
    ) THEN
        ALTER TABLE products ADD CONSTRAINT products_availability_status_check
            CHECK (availability_status IN (
                'available', 'temporarily_unavailable', 'withdrawn',
                'owner_confirmed_unavailable'
            ));
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_products_available_discovery
    ON products (availability_status, status, expires_at);

-- Enquiry abuse controls are managed through the existing audited admin
-- settings page. Preserve any value already configured by the operator.
INSERT INTO platform_settings (key, value)
VALUES
    ('enquiry_duplicate_cooldown_minutes', '0'),
    ('enquiry_account_limit_per_hour', '30')
ON CONFLICT (key) DO NOTHING;

ALTER TABLE transactions
    ADD COLUMN IF NOT EXISTS agreement_verification_status VARCHAR(24),
    ADD COLUMN IF NOT EXISTS reported_at TIMESTAMPTZ;

-- The legacy seller-report writer was the only code path inserting product_id,
-- seller_id, buyer identity, broker_fee and seller_gets together. Reclassify only
-- rows with that full signature. Keep amounts/status/history intact and never
-- infer that those old reports were verified sales.
UPDATE transactions
SET tx_scope = 'reported_agreement',
    transaction_type = 'reported_agreement',
    source_event = COALESCE(source_event, 'seller_reported'),
    actor_id = COALESCE(actor_id, seller_id),
    agreement_verification_status = COALESCE(agreement_verification_status, 'unverified'),
    reported_at = COALESCE(reported_at, created_at),
    metadata = COALESCE(metadata, '{}'::jsonb) ||
        '{"source":"legacy_seller_report","agreement_verification_status":"unverified"}'::jsonb
WHERE product_id IS NOT NULL
  AND seller_id IS NOT NULL
  AND NULLIF(BTRIM(COALESCE(buyer_name, '')), '') IS NOT NULL
  AND NULLIF(BTRIM(COALESCE(buyer_phone, '')), '') IS NOT NULL
  AND COALESCE(tx_scope, 'platform') = 'platform'
  AND transaction_type = 'listing_fee';

CREATE INDEX IF NOT EXISTS idx_transactions_reported_seller
    ON transactions (seller_id, created_at DESC)
    WHERE tx_scope = 'reported_agreement';

CREATE TABLE IF NOT EXISTS payment_provider_reference_claims (
    provider_code VARCHAR(50) NOT NULL,
    provider_tx_id VARCHAR(200) NOT NULL,
    order_id VARCHAR(64) NOT NULL REFERENCES payment_orders(order_id) ON DELETE CASCADE,
    claimed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (provider_code, provider_tx_id),
    UNIQUE (order_id)
);

-- Keep payment verification separate from fulfillment so a transient failure
-- while granting a paid benefit can be retried safely. Existing successful
-- orders predate this marker and are treated as already fulfilled.
ALTER TABLE payment_orders
    ADD COLUMN IF NOT EXISTS fulfillment_status VARCHAR(16) NOT NULL DEFAULT 'pending';
UPDATE payment_orders
SET fulfillment_status = 'completed'
WHERE status = 'SUCCESSFUL' AND fulfillment_status = 'pending';
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE table_name = 'payment_orders'
          AND constraint_name = 'payment_orders_fulfillment_status_check'
    ) THEN
        ALTER TABLE payment_orders ADD CONSTRAINT payment_orders_fulfillment_status_check
            CHECK (fulfillment_status IN ('pending', 'completed'));
    END IF;
END $$;

-- Historical unconfirmed commission events tied to reclassified reports remain
-- in the audit trail but must not auto-confirm into payable balances.
CREATE OR REPLACE FUNCTION public.auto_confirm_commissions() RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    UPDATE referral_events re
    SET status = 'confirmed', confirmed_at = NOW(), updated_at = NOW()
    WHERE re.event_type = 'commission'
      AND re.status = 'pending'
      AND re.created_at < NOW() - INTERVAL '30 days'
      AND NOT EXISTS (
          SELECT 1 FROM transactions t
          WHERE t.id = re.transaction_id AND t.tx_scope = 'reported_agreement'
      );
END;
$$;

-- Preserve commissions that were already paid, but keep unpaid commission
-- events sourced from seller-reported agreements out of available balances.
CREATE OR REPLACE VIEW referral_balance_view AS
SELECT u.id AS user_id,
       COALESCE(SUM(rc.amount), 0::numeric) AS total_earned,
       COALESCE((
           SELECT SUM(rw.amount) FROM referral_events rw
           WHERE rw.event_type = 'withdrawal' AND rw.referrer_id = u.id
             AND rw.status IN ('approved', 'paid')
       ), 0::numeric) AS total_withdrawn,
       COALESCE(SUM(rc.amount), 0::numeric) - COALESCE((
           SELECT SUM(rw.amount) FROM referral_events rw
           WHERE rw.event_type = 'withdrawal' AND rw.referrer_id = u.id
             AND rw.status IN ('approved', 'paid', 'pending')
       ), 0::numeric) AS available_balance
FROM users u
LEFT JOIN referral_events rc ON rc.event_type = 'commission'
    AND rc.referrer_id = u.id AND rc.status = 'confirmed'
    AND (rc.paid_at IS NOT NULL OR NOT EXISTS (
        SELECT 1 FROM transactions t
        WHERE t.id = rc.transaction_id AND t.tx_scope = 'reported_agreement'
    ))
GROUP BY u.id;

CREATE OR REPLACE VIEW seller_profit_summary AS
SELECT p.seller_id,
       COALESCE((SELECT SUM(t.amount) FROM transactions t
                 WHERE t.seller_id = p.seller_id AND t.status = 'completed'
                   AND t.tx_scope = 'platform'), 0)::numeric AS total_revenue,
       COALESCE(SUM(p.total_fee_amount) FILTER (WHERE p.fee_paid = TRUE), 0)::numeric AS total_fees_paid,
       (COALESCE((SELECT SUM(t.amount) FROM transactions t
                  WHERE t.seller_id = p.seller_id AND t.status = 'completed'
                    AND t.tx_scope = 'platform'), 0)
        - COALESCE(SUM(p.total_fee_amount) FILTER (WHERE p.fee_paid = TRUE), 0))::numeric AS net_profit
FROM products p
GROUP BY p.seller_id;

CREATE OR REPLACE VIEW admin_profit_summary AS
SELECT
    (SELECT COUNT(*)::integer FROM transactions WHERE status = 'completed' AND tx_scope = 'platform') AS total_transactions,
    (SELECT COALESCE(SUM(amount), 0)::double precision FROM transactions WHERE status = 'completed' AND tx_scope = 'platform') AS gross_volume,
    (SELECT COALESCE(SUM(broker_fee), 0)::double precision FROM transactions WHERE status = 'completed' AND tx_scope = 'platform') AS broker_fee_revenue,
    2.0::double precision AS broker_fee_pct,
    (SELECT COALESCE(SUM(total_fee_amount), 0)::double precision FROM products WHERE fee_paid = TRUE AND status IN ('approved','expired','sold')) AS listing_fee_collected,
    (SELECT COALESCE(SUM(total_fee_amount), 0)::double precision FROM products WHERE fee_paid = FALSE AND status = 'pending') AS listing_fee_outstanding,
    (SELECT COALESCE(SUM(total_fee_amount), 0)::double precision FROM products) AS listing_fee_total,
    (SELECT COALESCE(SUM(amount), 0)::double precision FROM upgrade_requests WHERE status = 'approved' AND role = 'seller') AS seller_upgrade_revenue,
    (SELECT COALESCE(SUM(amount), 0)::double precision FROM upgrade_requests WHERE status = 'approved' AND role = 'buyer') AS buyer_upgrade_revenue,
    (SELECT COALESCE(SUM(amount), 0)::double precision FROM upgrade_requests WHERE status = 'approved') AS total_upgrade_revenue,
    ((SELECT COALESCE(SUM(broker_fee), 0)::double precision FROM transactions WHERE status = 'completed' AND tx_scope = 'platform')
     + (SELECT COALESCE(SUM(total_fee_amount), 0)::double precision FROM products WHERE fee_paid = TRUE AND status IN ('approved','expired','sold'))
     + (SELECT COALESCE(SUM(amount), 0)::double precision FROM upgrade_requests WHERE status = 'approved')) AS total_platform_profit,
    '1.2'::varchar AS referral_commission_rate;

CREATE OR REPLACE VIEW profit_by_seller_tier AS
WITH tiers AS (
    SELECT 'normal'::text AS tier UNION ALL SELECT 'gold' UNION ALL SELECT 'premium'
), prod_stats AS (
    SELECT COALESCE(u.tier::text, 'normal') AS tier, COUNT(p.id) AS products,
           COALESCE(SUM(p.total_fee_amount) FILTER (WHERE p.fee_paid = TRUE), 0) AS listing_fees
    FROM users u LEFT JOIN products p ON p.seller_id = u.id AND p.status IN ('approved','expired','sold')
    WHERE u.role = 'seller' GROUP BY COALESCE(u.tier::text, 'normal')
), tx_stats AS (
    SELECT COALESCE(u.tier::text, 'normal') AS tier,
           COALESCE(SUM(t.amount), 0) AS volume, COALESCE(SUM(t.broker_fee), 0) AS broker_fees
    FROM users u LEFT JOIN transactions t ON t.seller_id = u.id AND t.status = 'completed' AND t.tx_scope = 'platform'
    WHERE u.role = 'seller' GROUP BY COALESCE(u.tier::text, 'normal')
), upg_stats AS (
    SELECT COALESCE(requested_tier, 'gold') AS tier, COALESCE(SUM(amount), 0) AS upgrade_fees
    FROM upgrade_requests WHERE status = 'approved' AND role = 'seller' GROUP BY COALESCE(requested_tier, 'gold')
)
SELECT t.tier, COALESCE(ps.products, 0)::integer AS products,
       COALESCE(ts.volume, 0)::double precision AS volume,
       COALESCE(ts.broker_fees, 0)::double precision AS broker_fees,
       COALESCE(ps.listing_fees, 0)::double precision AS listing_fees,
       COALESCE(us.upgrade_fees, 0)::double precision AS upgrade_fees,
       (COALESCE(ts.broker_fees, 0) + COALESCE(ps.listing_fees, 0) + COALESCE(us.upgrade_fees, 0))::double precision AS total_profit
FROM tiers t LEFT JOIN prod_stats ps ON ps.tier = t.tier
LEFT JOIN tx_stats ts ON ts.tier = t.tier LEFT JOIN upg_stats us ON us.tier = t.tier;

CREATE OR REPLACE VIEW monthly_profit_trend AS
WITH months AS (
    SELECT to_char(d.d, 'YYYY-MM') AS month, date_trunc('month', d.d) AS m_start
    FROM generate_series(now() - INTERVAL '11 months', now(), INTERVAL '1 month') d(d)
), tx_m AS (
    SELECT to_char(created_at, 'YYYY-MM') AS month, COUNT(id) AS tx_count,
           COALESCE(SUM(amount), 0) AS volume, COALESCE(SUM(broker_fee), 0) AS broker_fees
    FROM transactions WHERE status = 'completed' AND tx_scope = 'platform' GROUP BY 1
), fee_m AS (
    SELECT to_char(created_at, 'YYYY-MM') AS month, COALESCE(SUM(total_fee_amount), 0) AS listing_fees
    FROM products WHERE fee_paid = TRUE AND status IN ('approved','expired','sold') GROUP BY 1
)
SELECT m.month, COALESCE(tx.tx_count, 0)::integer AS transactions,
       COALESCE(tx.volume, 0)::double precision AS volume,
       COALESCE(tx.broker_fees, 0)::double precision AS broker_fees,
       COALESCE(fm.listing_fees, 0)::double precision AS listing_fees,
       (COALESCE(tx.broker_fees, 0) + COALESCE(fm.listing_fees, 0))::double precision AS total_profit,
       CASE WHEN COALESCE(tx.volume, 0) > 0
            THEN ROUND(((COALESCE(tx.broker_fees, 0) + COALESCE(fm.listing_fees, 0)) / tx.volume) * 100, 2)::double precision
            ELSE 0.0::double precision END AS avg_fee_pct
FROM months m LEFT JOIN tx_m tx ON tx.month = m.month LEFT JOIN fee_m fm ON fm.month = m.month
ORDER BY m.m_start DESC;

CREATE OR REPLACE VIEW weekly_profit_trend AS
WITH weeks AS (
    SELECT to_char(d.d, 'YYYY-"W"IW') AS week, date_trunc('week', d.d) AS week_start
    FROM generate_series(now() - INTERVAL '84 days', now(), INTERVAL '7 days') d(d)
), tx_w AS (
    SELECT to_char(created_at, 'YYYY-"W"IW') AS week, COUNT(id) AS tx_count,
           COALESCE(SUM(amount), 0) AS volume, COALESCE(SUM(broker_fee), 0) AS broker_fees
    FROM transactions WHERE status = 'completed' AND tx_scope = 'platform' GROUP BY 1
), fee_w AS (
    SELECT to_char(created_at, 'YYYY-"W"IW') AS week, COALESCE(SUM(total_fee_amount), 0) AS listing_fees
    FROM products WHERE fee_paid = TRUE AND status IN ('approved','expired','sold') GROUP BY 1
)
SELECT w.week, COALESCE(tx.volume, 0)::double precision AS volume,
       COALESCE(tx.broker_fees, 0)::double precision AS broker_fees,
       COALESCE(fw.listing_fees, 0)::double precision AS listing_fees,
       (COALESCE(tx.broker_fees, 0) + COALESCE(fw.listing_fees, 0))::double precision AS total_profit,
       COALESCE(tx.tx_count, 0)::integer AS transactions,
       CASE WHEN COALESCE(tx.volume, 0) > 0
            THEN ROUND(((COALESCE(tx.broker_fees, 0) + COALESCE(fw.listing_fees, 0)) / tx.volume) * 100, 2)::double precision
            ELSE 0.0::double precision END AS avg_fee_pct,
       w.week_start
FROM weeks w LEFT JOIN tx_w tx ON tx.week = w.week LEFT JOIN fee_w fw ON fw.week = w.week;

CREATE OR REPLACE VIEW annual_profit_trend AS
WITH years AS (
    SELECT EXTRACT(year FROM d.d)::integer AS year
    FROM generate_series(now() - INTERVAL '4 years', now(), INTERVAL '1 year') d(d)
), tx_y AS (
    SELECT EXTRACT(year FROM created_at)::integer AS year, COUNT(id) AS tx_count,
           COALESCE(SUM(amount), 0) AS volume, COALESCE(SUM(broker_fee), 0) AS broker_fees
    FROM transactions WHERE status = 'completed' AND tx_scope = 'platform'
    GROUP BY EXTRACT(year FROM created_at)::integer
), fee_y AS (
    SELECT EXTRACT(year FROM created_at)::integer AS year, COALESCE(SUM(total_fee_amount), 0) AS listing_fees
    FROM products WHERE fee_paid = TRUE AND status IN ('approved','expired','sold')
    GROUP BY EXTRACT(year FROM created_at)::integer
)
SELECT y.year, COALESCE(ty.tx_count, 0)::integer AS transactions,
       COALESCE(ty.volume, 0)::double precision AS volume,
       COALESCE(ty.broker_fees, 0)::double precision AS broker_fees,
       COALESCE(fy.listing_fees, 0)::double precision AS listing_fees,
       (COALESCE(ty.broker_fees, 0) + COALESCE(fy.listing_fees, 0))::double precision AS total_profit,
       CASE WHEN COALESCE(ty.volume, 0) > 0
            THEN ROUND(((COALESCE(ty.broker_fees, 0) + COALESCE(fy.listing_fees, 0)) / ty.volume) * 100, 2)::double precision
            ELSE 0.0::double precision END AS avg_fee_pct
FROM years y LEFT JOIN tx_y ty ON ty.year = y.year LEFT JOIN fee_y fy ON fy.year = y.year;
