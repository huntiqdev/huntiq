package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ScenarioModel represents a database record in `fpa_records` (`record_type = 'scenario'`).
type ScenarioModel struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TaxRuleModel represents a tax rule stored in `fpa_records` (`record_type = 'tax_rule'`).
type TaxRuleModel struct {
	ID              int       `json:"id"`
	Jurisdiction    string    `json:"jurisdiction"`
	RuleCode        string    `json:"rule_code"`
	RuleName        string    `json:"rule_name"`
	Category        string    `json:"category"`
	StandardRate    *float64  `json:"standard_rate"`
	ThresholdAmount *float64  `json:"threshold_amount"`
	EffectiveDate   string    `json:"effective_date"`
	SourceCitation  string    `json:"source_citation"`
	SourceURL       *string   `json:"source_url"`
	IsVerified      bool      `json:"is_verified"`
	ReviewerNotes   *string   `json:"reviewer_notes"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ActualRecordModel represents monthly accounting actuals stored in `fpa_records` (`record_type = 'actual'`).
type ActualRecordModel struct {
	ID                     int       `json:"id"`
	PeriodMonth            string    `json:"period_month"`
	Currency               string    `json:"currency"`
	ActiveUsers            int       `json:"active_users"`
	CompletedTransactions  int       `json:"completed_transactions"`
	GrossMerchandiseVolume float64   `json:"gross_merchandise_volume"`
	CommissionRevenue      float64   `json:"commission_revenue"`
	ListingFeeRevenue      float64   `json:"listing_fee_revenue"`
	SubscriptionRevenue    float64   `json:"subscription_revenue"`
	OtherRevenue           float64   `json:"other_revenue"`
	InfraCostActual        float64   `json:"infra_cost_actual"`
	StaffingCostActual     float64   `json:"staffing_cost_actual"`
	MarketingCostActual    float64   `json:"marketing_cost_actual"`
	AdminCostActual        float64   `json:"admin_cost_actual"`
	VATCollectedActual     float64   `json:"vat_collected_actual"`
	VATPaidActual          float64   `json:"vat_paid_actual"`
	IncomeTaxPaidActual    float64   `json:"income_tax_paid_actual"`
	ClosingCashBalance     float64   `json:"closing_cash_balance"`
	IsAudited              bool      `json:"is_audited"`
	DataSource             string    `json:"data_source"`
	Notes                  *string   `json:"notes"`
	UpdatedAt              time.Time `json:"updated_at"`
}

// AuditLogModel represents financial audit log entries stored in `audit_logs` (`domain = 'financial'`).
type AuditLogModel struct {
	ID         int             `json:"id"`
	UserID     *int            `json:"user_id"`
	ScenarioID *string         `json:"scenario_id"`
	Action     string          `json:"action"`
	Details    json.RawMessage `json:"details"`
	IPAddress  *string         `json:"ip_address"`
	CreatedAt  time.Time       `json:"created_at"`
}

// FPARepo inherits BaseRepo and manages FP&A records (`fpa_records`) + audit trail (`audit_logs`).
type FPARepo struct {
	BaseRepo
}

func NewFPARepo(db *pgxpool.Pool) *FPARepo {
	return &FPARepo{BaseRepo: NewBaseRepo(db)}
}

func (r *FPARepo) ListScenarios(ctx context.Context) ([]ScenarioModel, error) {
	if r == nil || r.db == nil {
		return []ScenarioModel{
			{ID: "base", Name: "Base Case Planning", Description: "Standard model", IsActive: true},
			{ID: "conservative", Name: "Conservative Downside Case", Description: "Downside model", IsActive: true},
			{ID: "high_growth", Name: "High Growth Upside Case", Description: "Upside model", IsActive: true},
		}, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT record_key, title, COALESCE(payload->>'description', ''), is_active, created_at, updated_at
		FROM fpa_records
		WHERE record_type = 'scenario'
		ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ScenarioModel
	for rows.Next() {
		var s ScenarioModel
		if err := rows.Scan(&s.ID, &s.Name, &s.Description, &s.IsActive, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func (r *FPARepo) GetAssumptions(ctx context.Context, scenarioID, section string) (json.RawMessage, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	var raw json.RawMessage
	err := r.db.QueryRow(ctx, `
		SELECT payload
		FROM fpa_records
		WHERE record_type = 'assumption' AND scenario_key = $1 AND category = $2`,
		scenarioID, section).Scan(&raw)
	return raw, err
}

func (r *FPARepo) SaveAssumptions(ctx context.Context, scenarioID, section string, payload json.RawMessage, adminID int) error {
	if r == nil || r.db == nil {
		return nil
	}
	recordKey := scenarioID + ":" + section
	_, err := r.db.Exec(ctx, `
		INSERT INTO fpa_records (record_type, record_key, scenario_key, category, payload, updated_by, created_at, updated_at)
		VALUES ('assumption', $1, $2, $3, $4, $5, NOW(), NOW())
		ON CONFLICT (record_type, record_key) DO UPDATE
		SET payload = EXCLUDED.payload,
		    updated_by = EXCLUDED.updated_by,
		    updated_at = NOW()`, recordKey, scenarioID, section, MarshalJSONB(payload), adminID)
	return err
}

func (r *FPARepo) ResetAssumptions(ctx context.Context, scenarioID string) error {
	if r == nil || r.db == nil {
		return nil
	}
	_, err := r.db.Exec(ctx, `DELETE FROM fpa_records WHERE record_type = 'assumption' AND scenario_key = $1`, scenarioID)
	return err
}

func (r *FPARepo) ListTaxRules(ctx context.Context) ([]TaxRuleModel, error) {
	if r == nil || r.db == nil {
		return []TaxRuleModel{}, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT id::int, COALESCE(payload->>'jurisdiction', 'ET'), record_key, title, category,
		       (payload->>'standard_rate')::float8, (payload->>'threshold_amount')::float8,
		       COALESCE(payload->>'effective_date', ''), COALESCE(payload->>'source_citation', ''),
		       NULLIF(payload->>'source_url', ''), is_verified, NULLIF(payload->>'reviewer_notes', ''), updated_at
		FROM fpa_records
		WHERE record_type = 'tax_rule'
		ORDER BY category ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []TaxRuleModel
	for rows.Next() {
		var t TaxRuleModel
		if err := rows.Scan(
			&t.ID, &t.Jurisdiction, &t.RuleCode, &t.RuleName, &t.Category,
			&t.StandardRate, &t.ThresholdAmount, &t.EffectiveDate,
			&t.SourceCitation, &t.SourceURL, &t.IsVerified, &t.ReviewerNotes, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, nil
}

func (r *FPARepo) ListActuals(ctx context.Context) ([]ActualRecordModel, error) {
	if r == nil || r.db == nil {
		return []ActualRecordModel{}, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT id::int, record_key, category, is_verified, payload, updated_at
		FROM fpa_records
		WHERE record_type = 'actual'
		ORDER BY record_key DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ActualRecordModel
	for rows.Next() {
		var a ActualRecordModel
		var raw []byte
		if err := rows.Scan(&a.ID, &a.PeriodMonth, &a.Currency, &a.IsAudited, &raw, &a.UpdatedAt); err != nil {
			return nil, err
		}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &a)
		}
		list = append(list, a)
	}
	return list, nil
}

func (r *FPARepo) LogAudit(ctx context.Context, adminID int, scenarioID, action string, details json.RawMessage, ipAddress string) error {
	if r == nil || r.db == nil {
		return nil
	}
	return r.WriteAudit(ctx, AuditEvent{
		Domain:      "financial",
		Action:      action,
		ActorUserID: &adminID,
		EntityType:  "financial_scenario",
		EntityUID:   scenarioID,
		IPAddress:   ipAddress,
		Details:     details,
	})
}

func (r *FPARepo) ListAuditLogs(ctx context.Context, limit int) ([]AuditLogModel, error) {
	if r == nil || r.db == nil {
		return []AuditLogModel{}, nil
	}
	limit, _ = NormalizeLimitOffset(limit, 0, 50, 100)
	rows, err := r.db.Query(ctx, `
		SELECT id::int, actor_user_id, NULLIF(entity_uid, ''), action, details, NULLIF(ip_address, ''), created_at
		FROM audit_logs
		WHERE domain = 'financial'
		ORDER BY created_at DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []AuditLogModel
	for rows.Next() {
		var l AuditLogModel
		if err := rows.Scan(&l.ID, &l.UserID, &l.ScenarioID, &l.Action, &l.Details, &l.IPAddress, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, nil
}
