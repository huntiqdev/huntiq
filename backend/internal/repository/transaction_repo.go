package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

type TransactionRepo struct{ db *pgxpool.Pool }

func NewTransactionRepo(db *pgxpool.Pool) *TransactionRepo { return &TransactionRepo{db: db} }

// CreateReportedAgreement stores a seller-submitted, unverified report. It does
// not calculate platform fees, alter listing availability, or create a sale.
func (r *TransactionRepo) CreateReportedAgreement(ctx context.Context, sellerID int, t *models.Transaction) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var ownerID int
	var status string
	var expiresAt *time.Time
	err = tx.QueryRow(ctx, `SELECT seller_id, status, expires_at FROM products WHERE id=$1 FOR UPDATE`, t.ProductID).Scan(&ownerID, &status, &expiresAt)
	if err != nil {
		return 0, fmt.Errorf("listing not found: %w", err)
	}
	if ownerID != sellerID {
		return 0, errors.New("product does not belong to you")
	}
	if status != "approved" {
		return 0, errors.New("only an active listing can be referenced in a report")
	}
	if expiresAt != nil && !expiresAt.After(time.Now()) {
		return 0, errors.New("this listing has expired")
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO transactions (
			user_id, seller_id, actor_id, product_id, buyer_name, buyer_phone,
			amount, broker_fee, seller_gets, notes, status, transaction_type,
			tx_scope, source_event, agreement_verification_status, reported_at
		) VALUES ($1,$1,$1,$2,$3,$4,$5,0,0,$6,'pending','reported_agreement',
			'reported_agreement','seller_reported','unverified',NOW())
		RETURNING id, tx_scope, agreement_verification_status, reported_at`,
		sellerID, t.ProductID, t.BuyerName, t.BuyerPhone, t.Amount, t.Notes,
	).Scan(&t.ID, &t.TxScope, &t.AgreementVerificationStatus, &t.ReportedAt)
	if err != nil {
		return 0, err
	}
	t.UserID, t.SellerID = sellerID, ownerID
	t.TransactionType, t.Status = "reported_agreement", "pending"
	t.BrokerFee, t.SellerGets = 0, 0
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return t.ID, nil
}

// UpdateStatus closes or cancels only a reported agreement record. This method
// never changes listing state and never edits platform payment transactions.
func (r *TransactionRepo) UpdateStatus(ctx context.Context, txID int, status string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var sellerID int
	err = tx.QueryRow(ctx, `SELECT seller_id FROM transactions
		WHERE id=$1 AND status='pending' AND tx_scope='reported_agreement' FOR UPDATE`, txID).Scan(&sellerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("agreement report %d not found or already processed", txID)
		}
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE transactions SET status=$1, updated_at=NOW() WHERE id=$2`, status, txID); err != nil {
		return err
	}
	_, _ = tx.Exec(ctx, `INSERT INTO notifications (user_id, title, message, type)
		VALUES ($1, 'Agreement report updated', 'Agreement report #' || $2 || ' was updated by an administrator.', 'info')`, sellerID, txID)
	return tx.Commit(ctx)
}
