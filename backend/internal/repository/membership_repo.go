package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/pkg/constants"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
)

type MembershipRepo struct {
	db *pgxpool.Pool
}

func NewMembershipRepo(db *pgxpool.Pool) *MembershipRepo {
	return &MembershipRepo{db: db}
}

func (r *MembershipRepo) IsDevelopmentDatabase(ctx context.Context) (bool, error) {
	var name string
	if err := r.db.QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil {
		return false, err
	}
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.HasSuffix(name, "_dev") || strings.HasSuffix(name, "_development") || strings.HasSuffix(name, "_test"), nil
}

func (r *MembershipRepo) GetPaymentOperatingMode(ctx context.Context) (string, error) {
	var mode string
	err := r.db.QueryRow(ctx, `SELECT value FROM platform_settings WHERE key='payment_operating_mode'`).Scan(&mode)
	if errors.Is(err, pgx.ErrNoRows) {
		return "demo", nil
	}
	if err != nil {
		return "", err
	}
	if strings.EqualFold(strings.TrimSpace(mode), "production") {
		return "production", nil
	}
	return "demo", nil
}

func (r *MembershipRepo) GetUpgradeByIdempotencyKey(ctx context.Context, userID int, key string) (*models.MembershipUpgradeTransaction, error) {
	if strings.TrimSpace(key) == "" {
		return nil, pgx.ErrNoRows
	}
	var m models.MembershipUpgradeTransaction
	var orderID, provCode, failReason *string
	err := r.db.QueryRow(ctx, `
		SELECT id, COALESCE(tx_uid,''), COALESCE(idempotency_key,''), user_id, COALESCE(from_tier,''), COALESCE(to_tier,''), status,
		       amount, currency, COALESCE(duration_days, 30), payment_order_id, identity_session_id::int,
		       provider_code, failure_reason, COALESCE(initiated_ip,''), completed_at, expires_at, created_at, updated_at
		FROM transactions
		WHERE tx_scope = 'upgrade' AND user_id = $1 AND idempotency_key = $2`,
		userID, strings.TrimSpace(key),
	).Scan(
		&m.ID, &m.UpgradeUID, &m.IdempotencyKey, &m.UserID, &m.FromTier, &m.ToTier, &m.Status,
		&m.Amount, &m.Currency, &m.DurationDays, &orderID, &m.IdentitySessionID,
		&provCode, &failReason, &m.InitiatedIP, &m.CompletedAt, &m.ExpiresAt, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if orderID != nil {
		m.PaymentOrderID = *orderID
	}
	if provCode != nil {
		m.ProviderCode = *provCode
	}
	if failReason != nil {
		m.FailureReason = *failReason
	}
	return &m, nil
}

func (r *MembershipRepo) GetUpgradeByUID(ctx context.Context, uid string) (*models.MembershipUpgradeTransaction, error) {
	var m models.MembershipUpgradeTransaction
	var orderID, provCode, failReason *string
	err := r.db.QueryRow(ctx, `
		SELECT id, COALESCE(tx_uid,''), COALESCE(idempotency_key,''), user_id, COALESCE(from_tier,''), COALESCE(to_tier,''), status,
		       amount, currency, COALESCE(duration_days, 30), payment_order_id, identity_session_id::int,
		       provider_code, failure_reason, COALESCE(initiated_ip,''), completed_at, expires_at, created_at, updated_at
		FROM transactions
		WHERE tx_scope = 'upgrade' AND tx_uid = $1`, strings.TrimSpace(uid),
	).Scan(
		&m.ID, &m.UpgradeUID, &m.IdempotencyKey, &m.UserID, &m.FromTier, &m.ToTier, &m.Status,
		&m.Amount, &m.Currency, &m.DurationDays, &orderID, &m.IdentitySessionID,
		&provCode, &failReason, &m.InitiatedIP, &m.CompletedAt, &m.ExpiresAt, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if orderID != nil {
		m.PaymentOrderID = *orderID
	}
	if provCode != nil {
		m.ProviderCode = *provCode
	}
	if failReason != nil {
		m.FailureReason = *failReason
	}
	return &m, nil
}

func (r *MembershipRepo) CreateUpgradeWithOrder(ctx context.Context, u *models.MembershipUpgradeTransaction, ord *models.PaymentOrder) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Lock the user row to guarantee single concurrent upgrade check per user
	var liveMemTier, liveTier, liveBuyerTier string
	err = tx.QueryRow(ctx, `
		SELECT CASE WHEN membership_expires_at IS NOT NULL AND membership_expires_at <= NOW() THEN 'normal' ELSE COALESCE(membership_tier, 'normal') END,
		       CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (tier_expires_at IS NOT NULL AND tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(tier::text, 'normal') END,
		       CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (buyer_tier_expires_at IS NOT NULL AND buyer_tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(buyer_tier::text, 'normal') END
		FROM users WHERE id = $1 FOR UPDATE`, u.UserID).Scan(&liveMemTier, &liveTier, &liveBuyerTier)
	if err != nil {
		return fmt.Errorf("account not found")
	}
	eff := (&models.User{MembershipTier: liveMemTier, Tier: liveTier, BuyerTier: liveBuyerTier}).EffectiveTier()
	if !constants.IsValidProgressiveTransition(eff, u.ToTier) {
		next, _ := constants.NextProgressiveTier(eff)
		return apperrors.ProgressiveTierSkip(eff, u.ToTier, next)
	}
	u.FromTier = eff

	var inFlight int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM transactions
		WHERE tx_scope = 'upgrade' AND user_id = $1 AND status IN ('pending', 'awaiting_kyc', 'awaiting_payment', 'processing')`,
		u.UserID).Scan(&inFlight); err == nil && inFlight > 0 {
		return apperrors.UpgradeInFlight("an active membership upgrade transaction is already pending — complete or cancel it first")
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO transactions
			(tx_scope, tx_uid, idempotency_key, user_id, from_tier, to_tier, transaction_type, status, amount, currency,
			 duration_days, payment_order_id, identity_session_id, provider_code, failure_reason, initiated_ip, expires_at)
		VALUES ('upgrade', $1, $2, $3, $4, $5, 'membership_upgrade', $6, $7, $8, $9, NULLIF($10,''), $11, NULLIF($12,''), NULLIF($13,''), $14, $15)
		RETURNING id, created_at, updated_at`,
		u.UpgradeUID, u.IdempotencyKey, u.UserID, u.FromTier, u.ToTier, u.Status, u.Amount, u.Currency,
		u.DurationDays, u.PaymentOrderID, u.IdentitySessionID, u.ProviderCode, u.FailureReason, u.InitiatedIP, u.ExpiresAt,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "uq_active_upgrade_per_user_target") {
			return apperrors.UpgradeInFlight("duplicate upgrade request blocked: an active upgrade is already pending")
		}
		return err
	}

	if ord != nil {
		metaJSON, _ := json.Marshal(ord.VerificationMetadata)
		err = tx.QueryRow(ctx, `
			INSERT INTO payment_orders
				(order_id, user_id, provider, environment, order_type, target_tier, user_role,
				 duration_days, amount, currency, title, status, payer_phone, provider_tx_id, checkout_url,
				 verification_metadata, is_demo, otp_verified, idempotency_key, upgrade_transaction_id, failure_reason)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NULLIF($13,''), NULLIF($14,''), NULLIF($15,''),
			        $16, $17, $18, NULLIF($19,''), $20, NULLIF($21,''))
			RETURNING id, created_at, updated_at`,
			ord.OrderID, ord.UserID, ord.Provider, ord.Environment, ord.OrderType, ord.TargetTier, ord.UserRole,
			ord.DurationDays, ord.Amount, ord.Currency, ord.Title, ord.Status, ord.PayerPhone, ord.ProviderTxID, ord.CheckoutURL,
			metaJSON, ord.IsDemo, ord.OTPVerified, u.IdempotencyKey, u.ID, ord.FailureReason,
		).Scan(&ord.ID, &ord.CreatedAt, &ord.UpdatedAt)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *MembershipRepo) TransitionUpgradeState(ctx context.Context, upgradeUID string, userID int, newStatus, reason string) (*models.MembershipUpgradeTransaction, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var curStatus, orderID string
	var id int
	err = tx.QueryRow(ctx, `
		SELECT id, status, COALESCE(payment_order_id, '')
		FROM transactions
		WHERE tx_scope = 'upgrade' AND tx_uid = $1 AND user_id = $2
		FOR UPDATE`, upgradeUID, userID).Scan(&id, &curStatus, &orderID)
	if err != nil {
		return nil, fmt.Errorf("upgrade transaction not found")
	}
	if curStatus == "successful" {
		return nil, errors.New("cannot transition an already completed membership upgrade")
	}

	_, err = tx.Exec(ctx, `
		UPDATE transactions
		SET status = $1, failure_reason = NULLIF($2,''), updated_at = NOW()
		WHERE id = $3`, newStatus, reason, id)
	if err != nil {
		return nil, err
	}

	if orderID != "" {
		ordStatus := "FAILED"
		switch newStatus {
		case "cancelled":
			ordStatus = "CANCELLED"
		case "expired":
			ordStatus = "EXPIRED"
		case "failed":
			ordStatus = "FAILED"
		}
		_, _ = tx.Exec(ctx, `
			UPDATE payment_orders
			SET status = $1, failure_reason = NULLIF($2,''), updated_at = NOW()
			WHERE order_id = $3 AND status NOT IN ('SUCCESSFUL')`, ordStatus, reason, orderID)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetUpgradeByUID(ctx, upgradeUID)
}

// ApplyVerifiedPaymentAndUpgrade atomically verifies payment order & amount inside a DB transaction,
// re-checks progressive transition (NORMAL->GOLD->PREMIUM->ULTRA) & verified identity, and activates the tier.
func (r *MembershipRepo) ApplyVerifiedPaymentAndUpgrade(ctx context.Context, orderID, providerCode, providerTxID, payerPhone string, verifiedAmount float64, verifiedCurrency string, rawCallback map[string]interface{}) (*models.MembershipUpgradeTransaction, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var ordID, userID, durationDays int
	var targetTier *string
	var expectedAmount float64
	var curOrderStatus, curCurrency, curProvider string
	var upgradeTxID *int
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, target_tier, duration_days, amount, currency, status, upgrade_transaction_id, provider
		FROM payment_orders
		WHERE order_id = $1
		FOR UPDATE`, orderID).Scan(&ordID, &userID, &targetTier, &durationDays, &expectedAmount, &curCurrency, &curOrderStatus, &upgradeTxID, &curProvider)
	if err != nil {
		return nil, fmt.Errorf("payment order %s not found", orderID)
	}

	// Idempotent replay handling: already processed -> do not activate twice
	if curOrderStatus == models.PaymentStatusSuccessful {
		_ = tx.Commit(ctx)
		if upgradeTxID != nil {
			var uid string
			_ = r.db.QueryRow(ctx, `SELECT COALESCE(tx_uid,'') FROM transactions WHERE id = $1 AND tx_scope = 'upgrade'`, *upgradeTxID).Scan(&uid)
			if uid != "" {
				return r.GetUpgradeByUID(ctx, uid)
			}
		}
		return nil, nil
	}
	if curOrderStatus == models.PaymentStatusCancelled || curOrderStatus == models.PaymentStatusExpired {
		return nil, fmt.Errorf("payment order %s is already %s and cannot be activated", orderID, curOrderStatus)
	}
	if !strings.EqualFold(strings.TrimSpace(curProvider), strings.TrimSpace(providerCode)) {
		return nil, errors.New("payment provider does not match the payment order")
	}
	if targetTier == nil || *targetTier == "" {
		return nil, errors.New("payment order has no target_tier")
	}
	if strings.TrimSpace(providerTxID) == "" {
		return nil, errors.New("provider payment reference is missing")
	}
	if verifiedAmount <= 0 || expectedAmount <= 0 || math.IsNaN(verifiedAmount) || math.IsNaN(expectedAmount) || math.IsInf(verifiedAmount, 0) || math.IsInf(expectedAmount, 0) || math.Abs(math.Round(verifiedAmount*100)-math.Round(expectedAmount*100)) > 0 {
		return nil, fmt.Errorf("verified payment amount (%.2f) does not match required %.2f %s", verifiedAmount, expectedAmount, curCurrency)
	}
	if !strings.EqualFold(strings.TrimSpace(verifiedCurrency), strings.TrimSpace(curCurrency)) {
		return nil, fmt.Errorf("verified payment currency %s does not match required %s", verifiedCurrency, curCurrency)
	}
	var reusedOrderID string
	err = tx.QueryRow(ctx, `SELECT order_id FROM payment_orders
		WHERE lower(provider)=lower($1) AND provider_tx_id=$2 AND status='SUCCESSFUL' AND order_id<>$3 LIMIT 1`,
		providerCode, providerTxID, orderID).Scan(&reusedOrderID)
	if err == nil {
		return nil, errors.New("provider payment reference was already used")
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	claim, err := tx.Exec(ctx, `INSERT INTO payment_provider_reference_claims (provider_code, provider_tx_id, order_id)
		VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, strings.ToLower(strings.TrimSpace(providerCode)), strings.TrimSpace(providerTxID), orderID)
	if err != nil {
		return nil, err
	}
	if claim.RowsAffected() == 0 {
		var claimedOrderID string
		if err := tx.QueryRow(ctx, `SELECT order_id FROM payment_provider_reference_claims
			WHERE provider_code=$1 AND provider_tx_id=$2`, strings.ToLower(strings.TrimSpace(providerCode)), strings.TrimSpace(providerTxID)).Scan(&claimedOrderID); err != nil {
			return nil, err
		}
		if claimedOrderID != orderID {
			return nil, errors.New("provider payment reference was already used")
		}
	}

	// Lock user row to prevent concurrent upgrade races or tier skips
	var liveMemTier, liveTier, liveBuyerTier, idStatus string
	var legalName *string
	err = tx.QueryRow(ctx, `
		SELECT CASE WHEN membership_expires_at IS NOT NULL AND membership_expires_at <= NOW() THEN 'normal' ELSE COALESCE(membership_tier, 'normal') END,
		       CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (tier_expires_at IS NOT NULL AND tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(tier::text, 'normal') END,
		       CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (buyer_tier_expires_at IS NOT NULL AND buyer_tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(buyer_tier::text, 'normal') END,
		       COALESCE(identity_verification_status,'unverified'), legal_name
		FROM users
		WHERE id = $1
		FOR UPDATE`, userID).Scan(&liveMemTier, &liveTier, &liveBuyerTier, &idStatus, &legalName)
	if err != nil {
		return nil, err
	}

	eff := (&models.User{MembershipTier: liveMemTier, Tier: liveTier, BuyerTier: liveBuyerTier}).EffectiveTier()
	toTier := strings.ToLower(strings.TrimSpace(*targetTier))
	if !constants.IsValidProgressiveTransition(eff, toTier) {
		next, _ := constants.NextProgressiveTier(eff)
		return nil, apperrors.ProgressiveTierSkip(eff, toTier, next)
	}

	// Paid progressive tiers MUST have verified National ID & provider legal name
	if toTier == constants.TierGold || toTier == constants.TierPremium || toTier == constants.TierUltra {
		if idStatus != "verified" || legalName == nil || strings.TrimSpace(*legalName) == "" {
			return nil, apperrors.KYCNationalIDRequired(toTier)
		}
	}

	rawBytes, _ := json.Marshal(rawCallback)
	now := time.Now()
	if durationDays <= 0 {
		durationDays = 30
	}
	expiresAt := now.Add(time.Duration(durationDays) * 24 * time.Hour)

	_, err = tx.Exec(ctx, `
		UPDATE payment_orders
		SET status = 'SUCCESSFUL',
		    fulfillment_status = 'completed',
		    provider_tx_id = COALESCE(NULLIF($1,''), provider_tx_id),
		    payer_phone = COALESCE(NULLIF($2,''), payer_phone),
		    raw_callback = $3,
		    verified_at = $4,
		    updated_at = $4
		WHERE id = $5`, providerTxID, payerPhone, rawBytes, now, ordID)
	if err != nil {
		return nil, err
	}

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
		WHERE id = $4`, toTier, now, expiresAt, userID, toTier, toTier)
	if err != nil {
		return nil, err
	}

	var upgradeUID string
	if upgradeTxID != nil {
		err = tx.QueryRow(ctx, `
			UPDATE transactions
			SET status = 'successful', completed_at = $1, updated_at = $1
			WHERE id = $2 AND tx_scope = 'upgrade'
			RETURNING COALESCE(tx_uid,'')`, now, *upgradeTxID).Scan(&upgradeUID)
		if err != nil {
			return nil, err
		}
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message, type)
		VALUES ($1, $2, $3, 'membership_upgrade')`,
		userID,
		fmt.Sprintf("Upgraded to %s Membership", strings.ToUpper(toTier)),
		fmt.Sprintf("Your HUNTIQ account has been transactionally upgraded to %s via verified payment %s.", strings.ToUpper(toTier), orderID),
	)

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	if upgradeUID != "" {
		return r.GetUpgradeByUID(ctx, upgradeUID)
	}
	return nil, nil
}

func (r *MembershipRepo) ListUserUpgrades(ctx context.Context, userID int) ([]models.MembershipUpgradeTransaction, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, COALESCE(tx_uid,''), COALESCE(idempotency_key,''), user_id, COALESCE(from_tier,''), COALESCE(to_tier,''), status,
		       amount, currency, COALESCE(duration_days, 30), COALESCE(payment_order_id,''), identity_session_id::int,
		       COALESCE(provider_code,''), COALESCE(failure_reason,''), COALESCE(initiated_ip,''),
		       completed_at, expires_at, created_at, updated_at
		FROM transactions
		WHERE tx_scope = 'upgrade' AND user_id = $1
		ORDER BY created_at DESC LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.MembershipUpgradeTransaction
	for rows.Next() {
		var m models.MembershipUpgradeTransaction
		if err := rows.Scan(
			&m.ID, &m.UpgradeUID, &m.IdempotencyKey, &m.UserID, &m.FromTier, &m.ToTier, &m.Status,
			&m.Amount, &m.Currency, &m.DurationDays, &m.PaymentOrderID, &m.IdentitySessionID,
			&m.ProviderCode, &m.FailureReason, &m.InitiatedIP,
			&m.CompletedAt, &m.ExpiresAt, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			continue
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *MembershipRepo) ListAdminUpgrades(ctx context.Context, status string, page, limit int) ([]models.MembershipUpgradeTransaction, int, error) {
	limit, page, offset := NormalizeLimitPage(limit, page, 30, 100)
	where := "WHERE m.tx_scope = 'upgrade'"
	var args []interface{}
	if strings.TrimSpace(status) != "" && status != "all" {
		where += " AND m.status = $1"
		args = append(args, status)
	}
	var total int
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM transactions m `+where, args...).Scan(&total)

	args = append(args, limit, offset)
	rows, err := r.db.Query(ctx, fmt.Sprintf(`
		SELECT m.id, COALESCE(m.tx_uid,''), COALESCE(m.idempotency_key,''), m.user_id,
		       COALESCE(NULLIF(u.display_name,''), u.name, ''), COALESCE(u.phone, ''),
		       COALESCE(m.from_tier,''), COALESCE(m.to_tier,''), m.status, m.amount, m.currency, COALESCE(m.duration_days, 30),
		       COALESCE(m.payment_order_id,''), m.identity_session_id::int,
		       COALESCE(m.provider_code,''), COALESCE(m.failure_reason,''), COALESCE(m.initiated_ip,''),
		       m.completed_at, m.expires_at, m.created_at, m.updated_at
		FROM transactions m
		LEFT JOIN users u ON u.id = m.user_id
		%s
		ORDER BY m.created_at DESC
		LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []models.MembershipUpgradeTransaction
	for rows.Next() {
		var m models.MembershipUpgradeTransaction
		if err := rows.Scan(
			&m.ID, &m.UpgradeUID, &m.IdempotencyKey, &m.UserID, &m.UserName, &m.UserPhone,
			&m.FromTier, &m.ToTier, &m.Status, &m.Amount, &m.Currency, &m.DurationDays,
			&m.PaymentOrderID, &m.IdentitySessionID, &m.ProviderCode, &m.FailureReason, &m.InitiatedIP,
			&m.CompletedAt, &m.ExpiresAt, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			continue
		}
		out = append(out, m)
	}
	return out, total, nil
}
