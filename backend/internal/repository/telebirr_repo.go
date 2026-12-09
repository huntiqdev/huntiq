package repository

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

// TelebirrRepo persists Telebirr payment orders inside unified `payment_orders`.
type TelebirrRepo struct {
	BaseRepo
}

func NewTelebirrRepo(db *pgxpool.Pool) *TelebirrRepo {
	return &TelebirrRepo{BaseRepo: NewBaseRepo(db)}
}

func mapTelebirrToOrderStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "completed", "successful":
		return "SUCCESSFUL"
	case "failed":
		return "FAILED"
	case "cancelled":
		return "CANCELLED"
	case "expired":
		return "EXPIRED"
	case "processing":
		return "PROCESSING"
	case "pending":
		return "PENDING"
	default:
		return "CREATED"
	}
}

func mapOrderToTelebirrStatus(s string) string {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "SUCCESSFUL":
		return "completed"
	case "FAILED":
		return "failed"
	case "CANCELLED":
		return "cancelled"
	case "EXPIRED":
		return "expired"
	case "PROCESSING":
		return "processing"
	case "CREATED", "PENDING":
		return "pending"
	default:
		return strings.ToLower(s)
	}
}

// CreateOrder persists a new Telebirr order in unified `payment_orders`.
func (r *TelebirrRepo) CreateOrder(ctx context.Context, o *models.TelebirrOrder) error {
	meta := map[string]interface{}{}
	if o.PrepayID != nil && *o.PrepayID != "" {
		meta["prepay_id"] = *o.PrepayID
	}
	orderType := o.OrderType
	if orderType == "" {
		orderType = "telebirr"
	}
	query := `
		INSERT INTO payment_orders (
			order_id, user_id, provider, environment, order_type, user_role,
			amount, currency, title, status, verification_metadata, is_demo, created_at, updated_at
		) VALUES ($1, $2, 'telebirr', 'production', $3, 'seller', $4, $5, $6, $7, $8, false, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query,
		o.OutTradeNo, o.UserID, orderType, o.Amount, o.Currency, o.Title,
		mapTelebirrToOrderStatus(o.Status), MarshalJSONB(meta),
	).Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
}

// GetOrderByOutTradeNo retrieves a Telebirr order by its unique merchant reference.
func (r *TelebirrRepo) GetOrderByOutTradeNo(ctx context.Context, outTradeNo string) (*models.TelebirrOrder, error) {
	var o models.TelebirrOrder
	var rawBytes []byte
	var rawStatus string

	query := `
		SELECT id, order_id, user_id, amount, currency, title, order_type, status,
		       NULLIF(verification_metadata->>'prepay_id', ''), provider_tx_id, payer_phone,
		       raw_callback, verified_at, created_at, updated_at
		FROM payment_orders
		WHERE order_id = $1 AND provider = 'telebirr'
	`
	err := r.db.QueryRow(ctx, query, outTradeNo).Scan(
		&o.ID, &o.OutTradeNo, &o.UserID, &o.Amount, &o.Currency, &o.Title,
		&o.OrderType, &rawStatus, &o.PrepayID, &o.TransactionNo, &o.PayerPhone,
		&rawBytes, &o.VerifiedAt, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	o.Status = mapOrderToTelebirrStatus(rawStatus)
	if len(rawBytes) > 0 {
		_ = json.Unmarshal(rawBytes, &o.RawCallback)
	}
	return &o, nil
}

// UpdateOrderStatus updates order fulfillment status upon webhook notification.
func (r *TelebirrRepo) UpdateOrderStatus(ctx context.Context, outTradeNo, status string, txNo, payerPhone *string, rawCallback map[string]interface{}) error {
	var rawBytes []byte
	if rawCallback != nil {
		rawBytes, _ = json.Marshal(rawCallback)
	}
	mapped := mapTelebirrToOrderStatus(status)
	query := `
		UPDATE payment_orders
		SET status = $1, provider_tx_id = COALESCE($2, provider_tx_id),
		    payer_phone = COALESCE($3, payer_phone), raw_callback = $4,
		    verified_at = CASE WHEN $1 = 'SUCCESSFUL' THEN NOW() ELSE verified_at END,
		    updated_at = NOW()
		WHERE order_id = $5 AND provider = 'telebirr'
	`
	_, err := r.db.Exec(ctx, query, mapped, txNo, payerPhone, rawBytes, outTradeNo)
	return err
}

// GetOrdersByUser retrieves paginated Telebirr orders for a user.
func (r *TelebirrRepo) GetOrdersByUser(ctx context.Context, userID int, limit, offset int) ([]models.TelebirrOrder, int, error) {
	limit, offset = NormalizeLimitOffset(limit, offset, 50, 100)

	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM payment_orders WHERE user_id = $1 AND provider = 'telebirr'`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, order_id, user_id, amount, currency, title, order_type, status,
		       NULLIF(verification_metadata->>'prepay_id', ''), provider_tx_id, payer_phone,
		       verified_at, created_at, updated_at
		FROM payment_orders
		WHERE user_id = $1 AND provider = 'telebirr'
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.TelebirrOrder
	for rows.Next() {
		var o models.TelebirrOrder
		var rawStatus string
		if err := rows.Scan(
			&o.ID, &o.OutTradeNo, &o.UserID, &o.Amount, &o.Currency, &o.Title,
			&o.OrderType, &rawStatus, &o.PrepayID, &o.TransactionNo, &o.PayerPhone,
			&o.VerifiedAt, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		o.Status = mapOrderToTelebirrStatus(rawStatus)
		list = append(list, o)
	}
	return list, total, nil
}
