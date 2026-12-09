package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

// SMSRepo inherits BaseRepo and manages SMS provider configs (`provider_configs`) & delivery audit logs (`audit_logs`).
type SMSRepo struct {
	BaseRepo
}

func NewSMSRepo(db *pgxpool.Pool) *SMSRepo {
	return &SMSRepo{BaseRepo: NewBaseRepo(db)}
}

// GetActiveProviderConfig returns the default active SMS provider configuration.
func (r *SMSRepo) GetActiveProviderConfig(ctx context.Context) (*models.SMSProviderConfig, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, provider_code, provider_name, api_endpoint, short_code, extra_config,
		       is_enabled, is_default, daily_limit, daily_sent, created_at, updated_at
		FROM provider_configs
		WHERE provider_kind = 'sms' AND is_enabled = true
		ORDER BY is_default DESC, id ASC
		LIMIT 1
	`)

	var cfg models.SMSProviderConfig
	var credBytes []byte
	err := row.Scan(
		&cfg.ID, &cfg.ProviderCode, &cfg.ProviderName, &cfg.APIEndpoint, &cfg.SenderID,
		&credBytes, &cfg.IsActive, &cfg.IsDefault, &cfg.DailyLimit, &cfg.DailySent, &cfg.CreatedAt, &cfg.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if len(credBytes) > 0 {
		_ = json.Unmarshal(credBytes, &cfg.Credentials)
	}
	if cfg.Credentials == nil {
		cfg.Credentials = make(map[string]interface{})
	}
	return &cfg, nil
}

// SaveDeliveryLog records an SMS delivery attempt into polymorphic `audit_logs`.
func (r *SMSRepo) SaveDeliveryLog(ctx context.Context, entry *models.SMSDeliveryLog) (int64, error) {
	det := map[string]interface{}{
		"phone_masked":   entry.PhoneMasked,
		"purpose":        entry.Purpose,
		"provider":       entry.Provider,
		"provider_ref":   entry.ProviderRef,
		"error_category": entry.ErrorCategory,
		"retry_count":    entry.RetryCount,
	}
	var id int64
	err := r.db.QueryRow(ctx, `
		INSERT INTO audit_logs (domain, action, entity_type, entity_uid, status, details, created_at)
		VALUES ('sms_delivery', $1, 'sms_message', NULLIF($2,''), $3, $4, $5)
		RETURNING id
	`, entry.Purpose, derefStr(entry.ProviderRef), entry.Status, MarshalJSONB(det), time.Now()).Scan(&id)
	if err != nil {
		return 0, err
	}
	entry.ID = id
	return id, nil
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// UpdateDeliveryLogStatus updates an existing SMS delivery log with provider response.
func (r *SMSRepo) UpdateDeliveryLogStatus(ctx context.Context, id int64, status string, providerRef *string, errCategory *string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE audit_logs
		SET status = $1,
		    entity_uid = COALESCE(NULLIF($2,''), entity_uid),
		    details = details
		        || CASE WHEN $2 IS NOT NULL THEN jsonb_build_object('provider_ref', $2) ELSE '{}'::jsonb END
		        || CASE WHEN $3 IS NOT NULL THEN jsonb_build_object('error_category', $3) ELSE '{}'::jsonb END
		WHERE id = $4 AND domain = 'sms_delivery'
	`, status, derefStr(providerRef), errCategory, id)
	return err
}

// GetDeliveryLogs returns paginated SMS audit logs.
func (r *SMSRepo) GetDeliveryLogs(ctx context.Context, limit, offset int) ([]models.SMSDeliveryLog, int, error) {
	limit, offset = NormalizeLimitOffset(limit, offset, 50, 100)

	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs WHERE domain = 'sms_delivery'`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id,
		       COALESCE(details->>'phone_masked', ''),
		       action,
		       COALESCE(details->>'provider', ''),
		       NULLIF(COALESCE(entity_uid, details->>'provider_ref', ''), ''),
		       status,
		       NULLIF(details->>'error_category', ''),
		       COALESCE((details->>'retry_count')::int, 0),
		       created_at
		FROM audit_logs
		WHERE domain = 'sms_delivery'
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.SMSDeliveryLog
	for rows.Next() {
		var l models.SMSDeliveryLog
		if err := rows.Scan(
			&l.ID, &l.PhoneMasked, &l.Purpose, &l.Provider, &l.ProviderRef,
			&l.Status, &l.ErrorCategory, &l.RetryCount, &l.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, l)
	}
	return list, total, nil
}

// IncrementDailySent increments the sent counter for an SMS provider config.
func (r *SMSRepo) IncrementDailySent(ctx context.Context, providerID int) error {
	_, err := r.db.Exec(ctx, `
		UPDATE provider_configs
		SET daily_sent = daily_sent + 1, updated_at = NOW()
		WHERE id = $1 AND provider_kind = 'sms'
	`, providerID)
	return err
}

// GetProviderConfigs returns all SMS provider configs.
func (r *SMSRepo) GetProviderConfigs(ctx context.Context) ([]models.SMSProviderConfig, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, provider_code, provider_name, api_endpoint, short_code, extra_config,
		       is_enabled, is_default, daily_limit, daily_sent, created_at, updated_at
		FROM provider_configs
		WHERE provider_kind = 'sms'
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.SMSProviderConfig
	for rows.Next() {
		var cfg models.SMSProviderConfig
		var credBytes []byte
		if err := rows.Scan(
			&cfg.ID, &cfg.ProviderCode, &cfg.ProviderName, &cfg.APIEndpoint, &cfg.SenderID,
			&credBytes, &cfg.IsActive, &cfg.IsDefault, &cfg.DailyLimit, &cfg.DailySent, &cfg.CreatedAt, &cfg.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if len(credBytes) > 0 {
			_ = json.Unmarshal(credBytes, &cfg.Credentials)
		}
		list = append(list, cfg)
	}
	return list, nil
}
