package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

type PaymentOrderFilter struct {
	UserID      *int
	Provider    string
	Status      string
	Environment string
	Search      string
	Limit       int
	Offset      int
}

type PaymentRepo struct {
	db *pgxpool.Pool
}

func NewPaymentRepo(db *pgxpool.Pool) *PaymentRepo {
	return &PaymentRepo{db: db}
}

func (r *PaymentRepo) IsDevelopmentDatabase(ctx context.Context) (bool, error) {
	var name string
	if err := r.db.QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil {
		return false, err
	}
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.HasSuffix(name, "_dev") || strings.HasSuffix(name, "_development") || strings.HasSuffix(name, "_test"), nil
}

func (r *PaymentRepo) CreateOrder(ctx context.Context, o *models.PaymentOrder) error {
	query := `
		INSERT INTO payment_orders (
			order_id, user_id, provider, environment, order_type, target_tier,
			user_role, duration_days, product_id, amount, currency, title,
			status, payer_phone, provider_tx_id, checkout_url, is_demo,
			otp_verified, verification_metadata, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17, $18, CASE WHEN $19::text IS NOT NULL AND $19::text != '' THEN ($19::text)::jsonb ELSE '{}'::jsonb END, NOW(), NOW()
		)
		RETURNING id, created_at, updated_at
	`
	var metaStr *string
	if o.VerificationMetadata != nil {
		b, _ := json.Marshal(o.VerificationMetadata)
		s := string(b)
		metaStr = &s
	}

	return r.db.QueryRow(ctx, query,
		o.OrderID, o.UserID, o.Provider, o.Environment, o.OrderType, o.TargetTier,
		o.UserRole, o.DurationDays, o.ProductID, o.Amount, o.Currency, o.Title,
		o.Status, o.PayerPhone, o.ProviderTxID, o.CheckoutURL, o.IsDemo,
		o.OTPVerified, metaStr,
	).Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
}

func (r *PaymentRepo) GetOrderByOrderID(ctx context.Context, orderID string) (*models.PaymentOrder, error) {
	query := `
		SELECT p.id, p.order_id, p.user_id, COALESCE(u.name, ''), COALESCE(u.phone, ''),
		       p.provider, p.environment, p.order_type, p.target_tier, p.user_role,
		       p.duration_days, p.product_id, COALESCE(pr.title, ''), p.amount, p.currency,
		       p.title, p.status, p.payer_phone, p.provider_tx_id, p.checkout_url,
		       p.raw_callback, p.verification_metadata, p.is_demo, p.otp_verified,
		       p.otp_verified_at, p.verified_at, p.failure_reason, p.created_at, p.updated_at,
		       p.fulfillment_status, p.simulator_tx_id, p.simulator_display_reference,
		       p.user_submitted_reference, p.settlement_reference, p.verification_source
		FROM payment_orders p
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN products pr ON p.product_id = pr.id
		WHERE p.order_id = $1
	`
	return r.scanOrderRow(r.db.QueryRow(ctx, query, orderID))
}

func (r *PaymentRepo) GetOrderByID(ctx context.Context, id int) (*models.PaymentOrder, error) {
	query := `
		SELECT p.id, p.order_id, p.user_id, COALESCE(u.name, ''), COALESCE(u.phone, ''),
		       p.provider, p.environment, p.order_type, p.target_tier, p.user_role,
		       p.duration_days, p.product_id, COALESCE(pr.title, ''), p.amount, p.currency,
		       p.title, p.status, p.payer_phone, p.provider_tx_id, p.checkout_url,
		       p.raw_callback, p.verification_metadata, p.is_demo, p.otp_verified,
		       p.otp_verified_at, p.verified_at, p.failure_reason, p.created_at, p.updated_at,
		       p.fulfillment_status, p.simulator_tx_id, p.simulator_display_reference,
		       p.user_submitted_reference, p.settlement_reference, p.verification_source
		FROM payment_orders p
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN products pr ON p.product_id = pr.id
		WHERE p.id = $1
	`
	return r.scanOrderRow(r.db.QueryRow(ctx, query, id))
}

func (r *PaymentRepo) scanOrderRow(row pgx.Row) (*models.PaymentOrder, error) {
	var o models.PaymentOrder
	var rawCbBytes, metaBytes []byte

	err := row.Scan(
		&o.ID, &o.OrderID, &o.UserID, &o.UserName, &o.UserPhone,
		&o.Provider, &o.Environment, &o.OrderType, &o.TargetTier, &o.UserRole,
		&o.DurationDays, &o.ProductID, &o.ProductTitle, &o.Amount, &o.Currency,
		&o.Title, &o.Status, &o.PayerPhone, &o.ProviderTxID, &o.CheckoutURL,
		&rawCbBytes, &metaBytes, &o.IsDemo, &o.OTPVerified,
		&o.OTPVerifiedAt, &o.VerifiedAt, &o.FailureReason, &o.CreatedAt, &o.UpdatedAt,
		&o.FulfillmentStatus, &o.SimulatorTxID, &o.SimulatorDisplayReference,
		&o.UserSubmittedReference, &o.SettlementReference, &o.VerificationSource,
	)
	if err != nil {
		return nil, err
	}

	if len(rawCbBytes) > 0 {
		_ = json.Unmarshal(rawCbBytes, &o.RawCallback)
	}
	if len(metaBytes) > 0 {
		_ = json.Unmarshal(metaBytes, &o.VerificationMetadata)
	}

	return &o, nil
}

func (r *PaymentRepo) UpdateOrderStatus(ctx context.Context, orderID, status string, providerTxID, payerPhone, failureReason *string, rawCallback, metadata map[string]interface{}) error {
	var rawStr, metaStr *string
	if rawCallback != nil {
		b, _ := json.Marshal(rawCallback)
		s := string(b)
		rawStr = &s
	}
	if metadata != nil {
		b, _ := json.Marshal(metadata)
		s := string(b)
		metaStr = &s
	}

	query := `
		UPDATE payment_orders
		SET status = $1::varchar,
		    provider_tx_id = COALESCE($2, provider_tx_id),
		    payer_phone = COALESCE($3, payer_phone),
		    failure_reason = COALESCE($4, failure_reason),
		    raw_callback = CASE WHEN $5::text IS NOT NULL AND $5::text != '' THEN ($5::text)::jsonb ELSE raw_callback END,
		    verification_metadata = CASE WHEN $6::text IS NOT NULL AND $6::text != '' THEN ($6::text)::jsonb ELSE verification_metadata END,
		    verified_at = CASE WHEN $1::varchar = 'SUCCESSFUL' THEN NOW() ELSE verified_at END,
		    updated_at = NOW()
		WHERE order_id = $7 AND status <> 'SUCCESSFUL'
	`
	_, err := r.db.Exec(ctx, query, status, providerTxID, payerPhone, failureReason, rawStr, metaStr, orderID)
	return err
}

// TryMarkOrderSuccessful is a compare-and-set so only one concurrent callback
// can trigger fulfillment for an order.
func (r *PaymentRepo) TryMarkOrderSuccessful(ctx context.Context, orderID, providerCode string, providerTxID, payerPhone *string, rawCallback, metadata map[string]interface{}) (bool, error) {
	var rawStr, metaStr *string
	if rawCallback != nil {
		b, _ := json.Marshal(rawCallback)
		v := string(b)
		rawStr = &v
	}
	if metadata != nil {
		b, _ := json.Marshal(metadata)
		v := string(b)
		metaStr = &v
	}
	if providerTxID == nil || strings.TrimSpace(*providerTxID) == "" {
		return false, errors.New("provider payment reference is missing")
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var storedProvider, currentStatus string
	err = tx.QueryRow(ctx, `SELECT provider, status FROM payment_orders WHERE order_id=$1 FOR UPDATE`, orderID).Scan(&storedProvider, &currentStatus)
	if err != nil {
		return false, err
	}
	if !strings.EqualFold(storedProvider, providerCode) {
		return false, errors.New("payment provider does not match the payment order")
	}
	if currentStatus == models.PaymentStatusSuccessful {
		return false, tx.Commit(ctx)
	}
	if currentStatus == models.PaymentStatusCancelled || currentStatus == models.PaymentStatusExpired {
		return false, errors.New("payment order is no longer eligible for verification")
	}

	var oldOrderID string
	err = tx.QueryRow(ctx, `SELECT order_id FROM payment_orders
		WHERE lower(provider)=lower($1) AND provider_tx_id=$2 AND status='SUCCESSFUL' AND order_id<>$3 LIMIT 1`,
		providerCode, *providerTxID, orderID).Scan(&oldOrderID)
	if err == nil {
		return false, errors.New("provider payment reference was already used")
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}

	claim, err := tx.Exec(ctx, `INSERT INTO payment_provider_reference_claims (provider_code, provider_tx_id, order_id)
		VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, strings.ToLower(strings.TrimSpace(providerCode)), strings.TrimSpace(*providerTxID), orderID)
	if err != nil {
		return false, err
	}
	if claim.RowsAffected() == 0 {
		var claimedOrderID string
		if err := tx.QueryRow(ctx, `SELECT order_id FROM payment_provider_reference_claims
			WHERE provider_code=$1 AND provider_tx_id=$2`, strings.ToLower(strings.TrimSpace(providerCode)), strings.TrimSpace(*providerTxID)).Scan(&claimedOrderID); err != nil {
			return false, err
		}
		if claimedOrderID != orderID {
			return false, errors.New("provider payment reference was already used")
		}
	}
	tag, err := tx.Exec(ctx, `UPDATE payment_orders
		SET status='SUCCESSFUL', provider_tx_id=COALESCE($1,provider_tx_id),
		    payer_phone=COALESCE($2,payer_phone),
		    raw_callback=CASE WHEN $3::text IS NOT NULL AND $3::text!='' THEN ($3::text)::jsonb ELSE raw_callback END,
		    verification_metadata=CASE WHEN $4::text IS NOT NULL AND $4::text!='' THEN ($4::text)::jsonb ELSE verification_metadata END,
		    verified_at=NOW(), updated_at=NOW()
		WHERE order_id=$5 AND status NOT IN ('SUCCESSFUL','CANCELLED','EXPIRED')`,
		providerTxID, payerPhone, rawStr, metaStr, orderID)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() != 1 {
		return false, errors.New("payment order is no longer eligible for verification")
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

// MarkOrderFulfilled handles successful orders whose type has no paid side effect.
func (r *PaymentRepo) MarkOrderFulfilled(ctx context.Context, orderID string) error {
	_, err := r.db.Exec(ctx, `UPDATE payment_orders SET fulfillment_status='completed', updated_at=NOW()
		WHERE order_id=$1 AND status='SUCCESSFUL' AND fulfillment_status='pending'`, orderID)
	return err
}

func beginPaymentFulfillment(ctx context.Context, tx pgx.Tx, orderID string) (bool, error) {
	var status, fulfillment string
	if err := tx.QueryRow(ctx, `SELECT status, fulfillment_status FROM payment_orders WHERE order_id=$1 FOR UPDATE`, orderID).Scan(&status, &fulfillment); err != nil {
		return false, err
	}
	if status != models.PaymentStatusSuccessful {
		return false, errors.New("payment must be verified before fulfillment")
	}
	if fulfillment == "completed" {
		return false, nil
	}
	return true, nil
}

func completePaymentFulfillment(ctx context.Context, tx pgx.Tx, orderID string) error {
	tag, err := tx.Exec(ctx, `UPDATE payment_orders SET fulfillment_status='completed', updated_at=NOW()
		WHERE order_id=$1 AND fulfillment_status='pending'`, orderID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("payment fulfillment state changed unexpectedly")
	}
	return nil
}

func (r *PaymentRepo) SetOTPVerified(ctx context.Context, orderID string) error {
	query := `
		UPDATE payment_orders
		SET otp_verified = true, otp_verified_at = NOW(), updated_at = NOW()
		WHERE order_id = $1
	`
	_, err := r.db.Exec(ctx, query, orderID)
	return err
}

func (r *PaymentRepo) ListOrders(ctx context.Context, f PaymentOrderFilter) ([]models.PaymentOrder, int, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 50
	}
	if f.Offset < 0 {
		f.Offset = 0
	}

	var where []string
	var args []interface{}
	idx := 1

	if f.UserID != nil && *f.UserID > 0 {
		where = append(where, fmt.Sprintf("p.user_id = $%d", idx))
		args = append(args, *f.UserID)
		idx++
	}
	if f.Provider != "" && f.Provider != "all" {
		where = append(where, fmt.Sprintf("p.provider = $%d", idx))
		args = append(args, f.Provider)
		idx++
	}
	if f.Status != "" && f.Status != "all" {
		where = append(where, fmt.Sprintf("p.status = $%d", idx))
		args = append(args, f.Status)
		idx++
	}
	if f.Environment != "" && f.Environment != "all" {
		where = append(where, fmt.Sprintf("p.environment = $%d", idx))
		args = append(args, f.Environment)
		idx++
	}
	if f.Search != "" {
		where = append(where, fmt.Sprintf("(p.order_id ILIKE $%d OR u.name ILIKE $%d OR u.phone ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+f.Search+"%")
		idx++
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM payment_orders p LEFT JOIN users u ON p.user_id = u.id %s`, whereClause)
	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT p.id, p.order_id, p.user_id, COALESCE(u.name, ''), COALESCE(u.phone, ''),
		       p.provider, p.environment, p.order_type, p.target_tier, p.user_role,
		       p.duration_days, p.product_id, COALESCE(pr.title, ''), p.amount, p.currency,
		       p.title, p.status, p.payer_phone, p.provider_tx_id, p.checkout_url,
		       p.raw_callback, p.verification_metadata, p.is_demo, p.otp_verified,
		       p.otp_verified_at, p.verified_at, p.failure_reason, p.created_at, p.updated_at,
		       p.fulfillment_status, p.simulator_tx_id, p.simulator_display_reference,
		       p.user_submitted_reference, p.settlement_reference, p.verification_source
		FROM payment_orders p
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN products pr ON p.product_id = pr.id
		%s
		ORDER BY p.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1)

	args = append(args, f.Limit, f.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.PaymentOrder
	for rows.Next() {
		var o models.PaymentOrder
		var rawCbBytes, metaBytes []byte

		if err := rows.Scan(
			&o.ID, &o.OrderID, &o.UserID, &o.UserName, &o.UserPhone,
			&o.Provider, &o.Environment, &o.OrderType, &o.TargetTier, &o.UserRole,
			&o.DurationDays, &o.ProductID, &o.ProductTitle, &o.Amount, &o.Currency,
			&o.Title, &o.Status, &o.PayerPhone, &o.ProviderTxID, &o.CheckoutURL,
			&rawCbBytes, &metaBytes, &o.IsDemo, &o.OTPVerified,
			&o.OTPVerifiedAt, &o.VerifiedAt, &o.FailureReason, &o.CreatedAt, &o.UpdatedAt,
			&o.FulfillmentStatus, &o.SimulatorTxID, &o.SimulatorDisplayReference,
			&o.UserSubmittedReference, &o.SettlementReference, &o.VerificationSource,
		); err != nil {
			return nil, 0, err
		}

		if len(rawCbBytes) > 0 {
			_ = json.Unmarshal(rawCbBytes, &o.RawCallback)
		}
		if len(metaBytes) > 0 {
			_ = json.Unmarshal(metaBytes, &o.VerificationMetadata)
		}

		list = append(list, o)
	}

	return list, total, nil
}

func (r *PaymentRepo) ListDevelopmentPaymentOrders(ctx context.Context, testUserIDs []int, search, status string, limit int) ([]models.PaymentOrder, int, error) {
	if len(testUserIDs) == 0 {
		return []models.PaymentOrder{}, 0, nil
	}
	isolated, err := r.IsDevelopmentDatabase(ctx)
	if err != nil {
		return nil, 0, err
	}
	if !isolated {
		return nil, 0, errors.New("development payment simulator requires an isolated database")
	}
	mode, err := r.GetGlobalOperatingMode(ctx)
	if err != nil {
		return nil, 0, err
	}
	if mode != "demo" {
		return nil, 0, errors.New("development payment simulator is disabled in production mode")
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	search = strings.TrimSpace(search)
	status = strings.ToUpper(strings.TrimSpace(status))

	where := `p.user_id = ANY($1::int[]) AND p.provider = 'demo_mock' AND p.environment = 'demo' AND p.is_demo = TRUE AND p.order_type = 'tier_upgrade'`
	args := []interface{}{testUserIDs}
	if search != "" {
		args = append(args, "%"+search+"%")
		where += fmt.Sprintf(` AND (p.order_id ILIKE $%d OR u.name ILIKE $%d OR u.phone ILIKE $%d OR p.user_id::text ILIKE $%d OR p.simulator_tx_id ILIKE $%d OR p.simulator_display_reference ILIKE $%d)`, len(args), len(args), len(args), len(args), len(args), len(args))
	}
	if status != "" && status != "ALL" {
		args = append(args, status)
		where += fmt.Sprintf(" AND p.status = $%d", len(args))
	}
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM payment_orders p LEFT JOIN users u ON u.id=p.user_id WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, limit)
	query := fmt.Sprintf(`
		SELECT p.id, p.order_id, p.user_id, COALESCE(u.name, ''), COALESCE(u.phone, ''),
		       p.provider, p.environment, p.order_type, p.target_tier, p.user_role,
		       p.duration_days, p.product_id, COALESCE(pr.title, ''), p.amount, p.currency,
		       p.title, p.status, p.payer_phone, p.provider_tx_id, p.checkout_url,
		       p.raw_callback, p.verification_metadata, p.is_demo, p.otp_verified,
		       p.otp_verified_at, p.verified_at, p.failure_reason, p.created_at, p.updated_at,
		       p.fulfillment_status, p.simulator_tx_id, p.simulator_display_reference,
		       p.user_submitted_reference, p.settlement_reference, p.verification_source
		FROM payment_orders p
		LEFT JOIN users u ON p.user_id=u.id
		LEFT JOIN products pr ON p.product_id=pr.id
		WHERE %s
		ORDER BY p.created_at DESC
		LIMIT $%d`, where, len(args))
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	orders := make([]models.PaymentOrder, 0)
	for rows.Next() {
		order, scanErr := r.scanOrderRow(rows)
		if scanErr != nil {
			return nil, 0, scanErr
		}
		orders = append(orders, *order)
	}
	return orders, total, rows.Err()
}

// DecideDevelopmentPayment makes an immutable, audited test decision and, for
// approval, activates the test entitlement in the same transaction.
func (r *PaymentRepo) DecideDevelopmentPayment(
	ctx context.Context,
	orderID string,
	testUserIDs []int,
	actorAdminID int,
	action, reason, displayReference, correlationID string,
) error {
	action = strings.ToLower(strings.TrimSpace(action))
	if action != "approve" && action != "reject" && action != "expire" {
		return errors.New("action must be approve, reject, or expire")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" || len(reason) > 1000 {
		return errors.New("a decision reason of 1 to 1000 characters is required")
	}
	displayReference = strings.TrimSpace(displayReference)
	if len(displayReference) > 128 || strings.ContainsAny(displayReference, "\r\n\x00") {
		return errors.New("display reference is invalid")
	}
	correlationID = strings.TrimSpace(correlationID)
	if correlationID == "" || len(correlationID) > 64 {
		return errors.New("correlation ID is required")
	}
	if actorAdminID <= 0 || len(testUserIDs) == 0 {
		return errors.New("development payment authorization is not configured")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var databaseName, operatingMode string
	if err := tx.QueryRow(ctx, `SELECT current_database()`).Scan(&databaseName); err != nil {
		return err
	}
	databaseName = strings.ToLower(strings.TrimSpace(databaseName))
	if !strings.HasSuffix(databaseName, "_dev") && !strings.HasSuffix(databaseName, "_development") && !strings.HasSuffix(databaseName, "_test") {
		return errors.New("development payment simulator requires an isolated database")
	}
	if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT value FROM platform_settings WHERE key='payment_operating_mode'), 'demo')`).Scan(&operatingMode); err != nil {
		return err
	}
	if operatingMode == "production" {
		return errors.New("development payment simulator is disabled in production mode")
	}

	var order models.PaymentOrder
	var providerTxID *string
	var upgradeTransactionID *int
	if err := tx.QueryRow(ctx, `
		SELECT id, order_id, user_id, provider, environment, order_type, target_tier,
		       user_role, duration_days, status, is_demo, provider_tx_id, upgrade_transaction_id
		FROM payment_orders WHERE order_id=$1 FOR UPDATE`, orderID).Scan(
		&order.ID, &order.OrderID, &order.UserID, &order.Provider, &order.Environment,
		&order.OrderType, &order.TargetTier, &order.UserRole, &order.DurationDays,
		&order.Status, &order.IsDemo, &providerTxID, &upgradeTransactionID,
	); err != nil {
		return err
	}
	allowed := false
	for _, id := range testUserIDs {
		if id == order.UserID {
			allowed = true
			break
		}
	}
	if !allowed || order.Provider != "demo_mock" || order.Environment != models.PaymentEnvDemo || !order.IsDemo || order.OrderType != models.OrderTypeTierUpgrade || order.TargetTier == nil || providerTxID != nil || upgradeTransactionID == nil {
		return errors.New("payment order is outside the configured simulator scope")
	}
	if order.Status != models.PaymentStatusCreated && order.Status != models.PaymentStatusPending {
		return errors.New("payment order is no longer pending a simulator decision")
	}

	decision := map[string]string{"approve": "approved", "reject": "rejected", "expire": "expired"}[action]
	nextStatus := map[string]string{"approve": models.PaymentStatusSuccessful, "reject": models.PaymentStatusFailed, "expire": models.PaymentStatusExpired}[action]
	var simulatorTxID *string
	if action == "approve" {
		bytes := make([]byte, 16)
		if _, err := rand.Read(bytes); err != nil {
			return fmt.Errorf("generate simulator transaction reference: %w", err)
		}
		value := "SIM-" + strings.ToUpper(hex.EncodeToString(bytes))
		simulatorTxID = &value
	}
	var displayRef *string
	if displayReference != "" {
		displayRef = &displayReference
	}
	_, err = tx.Exec(ctx, `
		UPDATE payment_orders
		SET status=$1, simulator_tx_id=$2, simulator_display_reference=$3,
		    verification_source='development_simulator',
		    failure_reason=CASE WHEN $4='approved' THEN NULL ELSE $5 END,
		    verified_at=CASE WHEN $4='approved' THEN NOW() ELSE verified_at END,
		    updated_at=NOW()
		WHERE id=$6`, nextStatus, simulatorTxID, displayRef, decision, reason, order.ID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO payment_simulator_decisions
			(payment_order_id, order_id, action, simulator_tx_id, display_reference, reason, actor_admin_id, correlation_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		order.ID, order.OrderID, decision, simulatorTxID, displayRef, reason, actorAdminID, correlationID)
	if err != nil {
		return err
	}
	upgradeStatus := map[string]string{"approve": "successful", "reject": "failed", "expire": "expired"}[action]
	var upgradeFailureReason interface{}
	if action != "approve" {
		upgradeFailureReason = reason
	}
	upgradeResult, err := tx.Exec(ctx, `
		UPDATE transactions
		SET status=$1, failure_reason=$2, completed_at=CASE WHEN $1='successful' THEN NOW() ELSE completed_at END, updated_at=NOW()
		WHERE id=$3 AND tx_scope='upgrade' AND payment_order_id=$4 AND status='awaiting_payment'`,
		upgradeStatus, upgradeFailureReason, *upgradeTransactionID, order.OrderID)
	if err != nil {
		return err
	}
	if upgradeResult.RowsAffected() != 1 {
		return errors.New("linked membership upgrade is not awaiting a simulator decision")
	}
	if action == "approve" {
		if err := activateTierEntitlementTx(ctx, tx, order.UserID, order.UserRole, *order.TargetTier, order.DurationDays, order.OrderID, true); err != nil {
			return err
		}
	}
	actorID, targetUserID := actorAdminID, order.UserID
	if err := WriteAuditTx(ctx, tx, AuditEvent{
		Domain:       "payment_simulator",
		Action:       decision,
		ActorUserID:  &actorID,
		TargetUserID: &targetUserID,
		EntityType:   "payment_order",
		EntityUID:    order.OrderID,
		Status:       "simulated",
		Details: map[string]interface{}{
			"simulated": true, "action": decision, "reason": reason,
			"display_reference": displayReference, "correlation_id": correlationID,
		},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ── Provider Configuration Management ─────────────────────────────────────────

func (r *PaymentRepo) GetProviderConfigs(ctx context.Context) ([]models.PaymentProviderConfig, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, provider_code, provider_name, environment_mode, is_enabled,
		       api_endpoint, app_id, 
		       CASE WHEN secret_encrypted != '' THEN '••••••••••••' ELSE '' END as app_key_masked,
		       short_code, notify_url, return_url, extra_config, updated_by, created_at, updated_at
		FROM provider_configs
		WHERE provider_kind = 'payment'
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []models.PaymentProviderConfig
	for rows.Next() {
		var c models.PaymentProviderConfig
		var extraBytes []byte
		if err := rows.Scan(
			&c.ID, &c.ProviderCode, &c.ProviderName, &c.EnvironmentMode, &c.IsEnabled,
			&c.APIEndpoint, &c.AppID, &c.AppKeyMasked, &c.ShortCode, &c.NotifyURL, &c.ReturnURL,
			&extraBytes, &c.UpdatedBy, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if len(extraBytes) > 0 {
			_ = json.Unmarshal(extraBytes, &c.ExtraConfig)
		}
		configs = append(configs, c)
	}
	return configs, nil
}

func (r *PaymentRepo) GetProviderConfigByCode(ctx context.Context, code string) (*models.PaymentProviderConfig, error) {
	var c models.PaymentProviderConfig
	var extraBytes []byte
	err := r.db.QueryRow(ctx, `
		SELECT id, provider_code, provider_name, environment_mode, is_enabled,
		       api_endpoint, app_id, 
		       CASE WHEN secret_encrypted != '' THEN '••••••••••••' ELSE '' END as app_key_masked,
		       short_code, notify_url, return_url, extra_config, updated_by, created_at, updated_at
		FROM provider_configs
		WHERE provider_kind = 'payment' AND provider_code = $1
	`, code).Scan(
		&c.ID, &c.ProviderCode, &c.ProviderName, &c.EnvironmentMode, &c.IsEnabled,
		&c.APIEndpoint, &c.AppID, &c.AppKeyMasked, &c.ShortCode, &c.NotifyURL, &c.ReturnURL,
		&extraBytes, &c.UpdatedBy, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if len(extraBytes) > 0 {
		_ = json.Unmarshal(extraBytes, &c.ExtraConfig)
	}
	return &c, nil
}

func (r *PaymentRepo) UpdateProviderConfig(ctx context.Context, code, envMode string, isEnabled bool, endpoint, appID, appKey, shortCode, notifyURL, returnURL string, updatedBy int) error {
	query := `
		UPDATE provider_configs
		SET environment_mode = $1,
		    is_enabled = $2,
		    api_endpoint = $3,
		    app_id = $4,
		    secret_encrypted = CASE WHEN $5 != '' THEN $5 ELSE secret_encrypted END,
		    short_code = $6,
		    notify_url = $7,
		    return_url = $8,
		    updated_by = $9,
		    updated_at = NOW()
		WHERE provider_kind = 'payment' AND provider_code = $10
	`
	_, err := r.db.Exec(ctx, query, envMode, isEnabled, endpoint, appID, appKey, shortCode, notifyURL, returnURL, updatedBy, code)
	return err
}

func (r *PaymentRepo) SetGlobalOperatingMode(ctx context.Context, mode string) error {
	query := `
		UPDATE provider_configs
		SET environment_mode = $1, updated_at = NOW()
		WHERE provider_kind = 'payment' AND provider_code != 'demo_mock'
	`
	_, err := r.db.Exec(ctx, query, mode)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, `
		INSERT INTO platform_settings (key, value, updated_at)
		VALUES ('payment_operating_mode', $1, NOW())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
	`, mode)
	return err
}

func (r *PaymentRepo) GetGlobalOperatingMode(ctx context.Context) (string, error) {
	var mode string
	err := r.db.QueryRow(ctx, `SELECT value FROM platform_settings WHERE key = 'payment_operating_mode'`).Scan(&mode)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "demo", nil
		}
		return "", err
	}
	if mode != "production" {
		return "demo", nil
	}
	return "production", nil
}

func (r *PaymentRepo) GetTierPricing(ctx context.Context) (map[string]float64, error) {
	rows, err := r.db.Query(ctx, `
		SELECT key, value FROM platform_settings
		WHERE key IN (
			'seller_gold_price_etb', 'seller_premium_price_etb', 'seller_ultra_price_etb',
			'buyer_gold_price_etb', 'buyer_premium_price_etb', 'buyer_ultra_price_etb',
			'listing_fee_etb'
		)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pricing := map[string]float64{
		"seller_gold_price_etb":    500.0,
		"seller_premium_price_etb": 2000.0,
		"seller_ultra_price_etb":   7500.0,
		"buyer_gold_price_etb":     200.0,
		"buyer_premium_price_etb":  500.0,
		"buyer_ultra_price_etb":    7500.0,
		"listing_fee_etb":          50.0,
	}

	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err == nil {
			var f float64
			if _, err := fmt.Sscanf(v, "%f", &f); err == nil && f > 0 {
				pricing[k] = f
			}
		}
	}

	// Keep unified tier pricing aligned with membership_plans if dynamically updated by admin
	planRows, pErr := r.db.Query(ctx, `SELECT tier_code, monthly_price_etb::float8 FROM membership_plans WHERE is_active = true`)
	if pErr == nil {
		defer planRows.Close()
		for planRows.Next() {
			var code string
			var price float64
			if err := planRows.Scan(&code, &price); err == nil && price > 0 {
				switch code {
				case "gold":
					pricing["seller_gold_price_etb"] = price
				case "premium":
					pricing["seller_premium_price_etb"] = price
				case "ultra":
					pricing["seller_ultra_price_etb"] = price
					pricing["buyer_ultra_price_etb"] = price
				}
			}
		}
	}
	return pricing, nil
}

func (r *PaymentRepo) GetDecryptedAppKey(ctx context.Context, providerCode string) (string, error) {
	var appKey string
	err := r.db.QueryRow(ctx, `
		SELECT secret_encrypted FROM provider_configs WHERE provider_kind = 'payment' AND provider_code = $1
	`, providerCode).Scan(&appKey)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return appKey, nil
}

// ActivateTier atomically upgrades the unified account membership tier (NORMAL -> GOLD -> PREMIUM -> ULTRA),
// keeping legacy columns synced cleanly without skipping progressive tiers.
func (r *PaymentRepo) ActivateTier(ctx context.Context, userID int, userRole, targetTier string, durationDays int, orderID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := activateTierEntitlementTx(ctx, tx, userID, userRole, targetTier, durationDays, orderID, false); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func activateTierEntitlementTx(ctx context.Context, tx pgx.Tx, userID int, userRole, targetTier string, durationDays int, orderID string, simulated bool) error {
	_ = userRole
	shouldFulfill, err := beginPaymentFulfillment(ctx, tx, orderID)
	if err != nil {
		return err
	}
	if !shouldFulfill {
		return nil
	}

	targetTierLower := strings.ToLower(strings.TrimSpace(targetTier))
	if targetTierLower != "gold" && targetTierLower != "premium" && targetTierLower != "ultra" {
		return fmt.Errorf("invalid target tier %q", targetTier)
	}

	if durationDays <= 0 {
		durationDays = 30
	}

	var curMem, curTier, curBuyer string
	var curExpiresAt *time.Time
	err = tx.QueryRow(ctx, `
		SELECT CASE WHEN membership_expires_at IS NOT NULL AND membership_expires_at <= NOW() THEN 'normal' ELSE COALESCE(membership_tier, 'normal') END,
		       CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (tier_expires_at IS NOT NULL AND tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(tier::varchar, 'normal') END,
		       CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (buyer_tier_expires_at IS NOT NULL AND buyer_tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(buyer_tier::varchar, 'normal') END,
		       COALESCE(membership_expires_at, tier_expires_at, buyer_tier_expires_at)
		FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&curMem, &curTier, &curBuyer, &curExpiresAt)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	effCurrent := (&models.User{MembershipTier: curMem, Tier: curTier, BuyerTier: curBuyer}).EffectiveTier()
	rank := map[string]int{"normal": 0, "gold": 1, "premium": 2, "ultra": 3}
	if rank[targetTierLower] != rank[effCurrent]+1 && targetTierLower != effCurrent {
		return fmt.Errorf("progressive upgrade violation: cannot transition %s directly to %s", effCurrent, targetTierLower)
	}

	var expiresAt time.Time
	if curExpiresAt != nil && curExpiresAt.After(time.Now()) {
		expiresAt = curExpiresAt.AddDate(0, 0, durationDays)
	} else {
		expiresAt = time.Now().AddDate(0, 0, durationDays)
	}

	now := time.Now()
	_, err = tx.Exec(ctx, `
		UPDATE users
		SET membership_tier = $1,
		    tier = $5::seller_tier,
		    buyer_tier = $6::buyer_tier,
		    membership_paid_at = $2,
		    membership_expires_at = $3,
		    tier_paid_at = $2,
		    tier_expires_at = $3,
		    buyer_tier_paid_at = $2,
		    buyer_tier_expires_at = $3,
		    updated_at = $2
		WHERE id = $4`, targetTierLower, now, expiresAt, userID, targetTierLower, targetTierLower)
	if err != nil {
		return fmt.Errorf("failed to update membership tier: %w", err)
	}

	reason := fmt.Sprintf("Payment verified order: %s", orderID)
	if simulated {
		reason = fmt.Sprintf("TEST ONLY simulator approval: %s", orderID)
	}
	if err := WriteAuditTx(ctx, tx, AuditEvent{
		Domain:       "user_tier",
		Action:       "tier_changed",
		TargetUserID: &userID,
		Details: map[string]interface{}{
			"tier_type":     "membership",
			"old_tier":      effCurrent,
			"new_tier":      targetTierLower,
			"reason":        reason,
			"simulated":     simulated,
			"duration_days": durationDays,
			"expires_at":    expiresAt,
		},
	}); err != nil {
		return err
	}

	title := "Membership Upgraded!"
	message := fmt.Sprintf("Congratulations! Your HUNTIQ membership has been upgraded to %s for %d days.", strings.ToUpper(targetTierLower), durationDays)
	if simulated {
		title = "TEST ONLY: Membership Demo Activated"
		message = fmt.Sprintf("TEST ONLY — your demo HUNTIQ membership is now %s for %d days. No payment was made.", strings.ToUpper(targetTierLower), durationDays)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message, type)
		VALUES ($1, $2, $3, 'tier_upgrade')
	`, userID, title, message); err != nil {
		return err
	}

	if err := completePaymentFulfillment(ctx, tx, orderID); err != nil {
		return err
	}
	return nil
}

// ActivateListingFee marks the product listing fee as paid and notifies the seller.
func (r *PaymentRepo) ActivateListingFee(ctx context.Context, productID int, amount float64, orderID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	shouldFulfill, err := beginPaymentFulfillment(ctx, tx, orderID)
	if err != nil {
		return err
	}
	if !shouldFulfill {
		return tx.Commit(ctx)
	}

	var sellerID int
	var title string
	err = tx.QueryRow(ctx, `
		SELECT seller_id, title FROM products WHERE id = $1 FOR UPDATE
	`, productID).Scan(&sellerID, &title)
	if err != nil {
		return fmt.Errorf("product not found: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE products
		SET fee_paid = true, fee_payment_pending = false, fee_paid_at = NOW(), total_fee_amount = $1, updated_at = NOW()
		WHERE id = $2
	`, amount, productID)
	if err != nil {
		return fmt.Errorf("failed to activate listing fee: %w", err)
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message, type)
		VALUES ($1, 'Listing Fee Paid & Active!', $2, 'listing_fee')
	`, sellerID, fmt.Sprintf("Listing fee of %.2f ETB for '%s' has been verified (Order: %s). Your listing is active and published.", amount, title, orderID))

	if err := completePaymentFulfillment(ctx, tx, orderID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ActivateReuploadCredit grants one paid listing upload pass to a seller after post-delete payment verification.
func (r *PaymentRepo) ActivateReuploadCredit(ctx context.Context, userID int, amount float64, orderID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	shouldFulfill, err := beginPaymentFulfillment(ctx, tx, orderID)
	if err != nil {
		return err
	}
	if !shouldFulfill {
		return tx.Commit(ctx)
	}

	tag, err := tx.Exec(ctx, `
		UPDATE users
		SET paid_upload_credits = paid_upload_credits + 1,
		    updated_at = NOW()
		WHERE id = $1
	`, userID)
	if err != nil {
		return fmt.Errorf("failed to grant upload credit: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message, type)
		VALUES ($1, 'Upload Pass Unlocked!', $2, 'listing_fee')
	`, userID, fmt.Sprintf("Payment of %.2f ETB verified (Order: %s). You now have 1 paid listing upload pass ready to publish.", amount, orderID))

	if err := completePaymentFulfillment(ctx, tx, orderID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RecordTransaction writes double-entry financial transaction record.
func (r *PaymentRepo) RecordTransaction(ctx context.Context, o *models.PaymentOrder) error {
	// Insert into transactions or admin ledger
	_, err := r.db.Exec(ctx, `
		INSERT INTO admin_activity_logs (admin_id, action, details, created_at)
		VALUES (NULL, 'PAYMENT_VERIFIED', $1, NOW())
	`, fmt.Sprintf("Order %s for %.2f %s (%s) verified via %s [demo=%v]", o.OrderID, o.Amount, o.Currency, o.OrderType, o.Provider, o.IsDemo))
	return err
}
