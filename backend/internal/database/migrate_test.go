package database

import (
	"context"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestMigrationsDirectorySequentialAndValid(t *testing.T) {
	dir := LocateMigrationsDir("")
	res, err := ValidateMigrationsDirectory(dir)
	if err != nil {
		t.Fatalf("ValidateMigrationsDirectory(%q) error: %v", dir, err)
	}
	if !res.Valid {
		t.Fatalf("migrations validation failed: %v", res.Errors)
	}
	if res.TotalFiles < 64 {
		t.Fatalf("expected at least 64 migration files (including 064), got %d", res.TotalFiles)
	}
}

func TestBrokerRepairMigrationOnDisposableDatabase(t *testing.T) {
	dsn := os.Getenv("HUNTIQ_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set HUNTIQ_TEST_DATABASE_URL to a disposable PostgreSQL database")
	}
	parsed, err := url.Parse(dsn)
	if err != nil || !strings.Contains(strings.ToLower(parsed.Path), "test") {
		t.Fatal("HUNTIQ_TEST_DATABASE_URL must name a disposable database containing 'test'")
	}
	host := parsed.Query().Get("host")
	if host == "" {
		host = parsed.Hostname()
	}
	loopback := host == "localhost" || strings.HasPrefix(host, "/tmp/")
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		loopback = true
	}
	if !loopback {
		t.Fatal("HUNTIQ_TEST_DATABASE_URL must connect through localhost or a /tmp Unix socket")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to disposable PostgreSQL database: %v", err)
	}
	defer pool.Close()
	prepareStatements := []string{
		`CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, role VARCHAR(30), tier VARCHAR(30))`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS role VARCHAR(30), ADD COLUMN IF NOT EXISTS tier VARCHAR(30)`,
		`CREATE TABLE IF NOT EXISTS products (id INTEGER PRIMARY KEY, seller_id INTEGER, total_fee_amount NUMERIC(12,2), fee_paid BOOLEAN DEFAULT FALSE, status VARCHAR(30), created_at TIMESTAMPTZ DEFAULT NOW(), expires_at TIMESTAMPTZ)`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS total_fee_amount NUMERIC(12,2), ADD COLUMN IF NOT EXISTS fee_paid BOOLEAN DEFAULT FALSE, ADD COLUMN IF NOT EXISTS status VARCHAR(30), ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ DEFAULT NOW(), ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ`,
		`CREATE TABLE IF NOT EXISTS order_requests (id INTEGER PRIMARY KEY, product_id INTEGER, seller_id INTEGER, buyer_name TEXT, buyer_phone TEXT, status VARCHAR(30), created_at TIMESTAMPTZ DEFAULT NOW())`,
		`ALTER TABLE order_requests ADD COLUMN IF NOT EXISTS product_id INTEGER, ADD COLUMN IF NOT EXISTS seller_id INTEGER, ADD COLUMN IF NOT EXISTS buyer_name TEXT, ADD COLUMN IF NOT EXISTS buyer_phone TEXT, ADD COLUMN IF NOT EXISTS status VARCHAR(30), ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ DEFAULT NOW()`,
		`CREATE TABLE IF NOT EXISTS transactions (id INTEGER PRIMARY KEY, product_id INTEGER, seller_id INTEGER, user_id INTEGER, actor_id INTEGER, buyer_name TEXT, buyer_phone TEXT, tx_scope VARCHAR(30) DEFAULT 'platform', transaction_type VARCHAR(60), source_event VARCHAR(60), agreement_verification_status VARCHAR(24), reported_at TIMESTAMPTZ, status VARCHAR(30), amount NUMERIC(12,2) DEFAULT 0, broker_fee NUMERIC(12,2) DEFAULT 0, seller_gets NUMERIC(12,2) DEFAULT 0, metadata JSONB DEFAULT '{}'::jsonb, created_at TIMESTAMPTZ DEFAULT NOW(), updated_at TIMESTAMPTZ DEFAULT NOW())`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS product_id INTEGER, ADD COLUMN IF NOT EXISTS seller_id INTEGER, ADD COLUMN IF NOT EXISTS user_id INTEGER, ADD COLUMN IF NOT EXISTS actor_id INTEGER, ADD COLUMN IF NOT EXISTS buyer_name TEXT, ADD COLUMN IF NOT EXISTS buyer_phone TEXT, ADD COLUMN IF NOT EXISTS tx_scope VARCHAR(30) DEFAULT 'platform', ADD COLUMN IF NOT EXISTS transaction_type VARCHAR(60), ADD COLUMN IF NOT EXISTS source_event VARCHAR(60), ADD COLUMN IF NOT EXISTS agreement_verification_status VARCHAR(24), ADD COLUMN IF NOT EXISTS reported_at TIMESTAMPTZ, ADD COLUMN IF NOT EXISTS status VARCHAR(30), ADD COLUMN IF NOT EXISTS amount NUMERIC(12,2) DEFAULT 0, ADD COLUMN IF NOT EXISTS broker_fee NUMERIC(12,2) DEFAULT 0, ADD COLUMN IF NOT EXISTS seller_gets NUMERIC(12,2) DEFAULT 0, ADD COLUMN IF NOT EXISTS metadata JSONB DEFAULT '{}'::jsonb, ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ DEFAULT NOW(), ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ DEFAULT NOW()`,
		`CREATE TABLE IF NOT EXISTS payment_orders (order_id VARCHAR(64) PRIMARY KEY, user_id INTEGER, provider VARCHAR(50), provider_tx_id VARCHAR(200), status VARCHAR(30), amount NUMERIC(12,2), currency VARCHAR(10))`,
		`ALTER TABLE payment_orders ADD COLUMN IF NOT EXISTS user_id INTEGER, ADD COLUMN IF NOT EXISTS provider VARCHAR(50), ADD COLUMN IF NOT EXISTS provider_tx_id VARCHAR(200), ADD COLUMN IF NOT EXISTS status VARCHAR(30), ADD COLUMN IF NOT EXISTS amount NUMERIC(12,2), ADD COLUMN IF NOT EXISTS currency VARCHAR(10)`,
		`CREATE TABLE IF NOT EXISTS referral_events (id INTEGER PRIMARY KEY, event_type VARCHAR(30), status VARCHAR(30), transaction_id INTEGER, amount NUMERIC(12,2) DEFAULT 0, referrer_id INTEGER, paid_at TIMESTAMPTZ, confirmed_at TIMESTAMPTZ, created_at TIMESTAMPTZ DEFAULT NOW(), updated_at TIMESTAMPTZ DEFAULT NOW())`,
		`ALTER TABLE referral_events ADD COLUMN IF NOT EXISTS paid_at TIMESTAMPTZ, ADD COLUMN IF NOT EXISTS confirmed_at TIMESTAMPTZ, ADD COLUMN IF NOT EXISTS amount NUMERIC(12,2) DEFAULT 0, ADD COLUMN IF NOT EXISTS referrer_id INTEGER`,
		`CREATE TABLE IF NOT EXISTS upgrade_requests (id INTEGER PRIMARY KEY, status VARCHAR(30), role VARCHAR(30), amount NUMERIC(12,2), requested_tier VARCHAR(30))`,
		`CREATE TABLE IF NOT EXISTS platform_settings (id BIGSERIAL PRIMARY KEY, key VARCHAR(100) UNIQUE, value TEXT NOT NULL DEFAULT '', updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`,
		`CREATE TABLE IF NOT EXISTS schema_migrations (version VARCHAR(255) PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`,
	}
	for _, statement := range prepareStatements {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("prepare disposable migration fixture: %v", err)
		}
	}
	entries, err := os.ReadDir(LocateMigrationsDir(""))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") || strings.HasPrefix(entry.Name(), "079_") {
			continue
		}
		if _, err := pool.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES ($1) ON CONFLICT (version) DO NOTHING`, entry.Name()); err != nil {
			t.Fatalf("prepare existing schema version %s: %v", entry.Name(), err)
		}
	}
	if err := RunMigrations(ctx, pool, ""); err != nil {
		t.Fatalf("apply broker repair migration: %v", err)
	}
	for _, table := range []string{"order_request_status_history", "payment_provider_reference_claims"} {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT to_regclass('public.' || $1) IS NOT NULL`, table).Scan(&exists); err != nil || !exists {
			t.Fatalf("expected migration table %q, exists=%v, error=%v", table, exists, err)
		}
	}
	for _, column := range []struct{ table, name string }{
		{"order_requests", "buyer_id"},
		{"products", "availability_status"},
		{"transactions", "agreement_verification_status"},
		{"payment_orders", "fulfillment_status"},
	} {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema='public' AND table_name=$1 AND column_name=$2
		)`, column.table, column.name).Scan(&exists); err != nil || !exists {
			t.Fatalf("expected %s.%s from migration, exists=%v, error=%v", column.table, column.name, exists, err)
		}
	}
	for _, view := range []string{"seller_profit_summary", "admin_profit_summary", "profit_by_seller_tier", "monthly_profit_trend", "weekly_profit_trend", "annual_profit_trend", "referral_balance_view"} {
		if _, err := pool.Exec(ctx, `SELECT * FROM `+view+` LIMIT 0`); err != nil {
			t.Fatalf("view %s does not compile after migration: %v", view, err)
		}
	}
	for key, want := range map[string]string{
		"enquiry_duplicate_cooldown_minutes": "0",
		"enquiry_account_limit_per_hour":     "30",
	} {
		var value string
		if err := pool.QueryRow(ctx, `SELECT value FROM platform_settings WHERE key=$1`, key).Scan(&value); err != nil || value != want {
			t.Fatalf("setting %s = %q, want %q (error=%v)", key, value, want, err)
		}
	}
	var applied int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version LIKE '079_%'`).Scan(&applied); err != nil || applied != 1 {
		t.Fatalf("expected broker repair migration marker, count=%d error=%v", applied, err)
	}
}
