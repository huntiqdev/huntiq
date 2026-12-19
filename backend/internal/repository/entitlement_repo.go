package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

type EntitlementRepo struct {
	db *pgxpool.Pool
}

func NewEntitlementRepo(db *pgxpool.Pool) *EntitlementRepo {
	return &EntitlementRepo{db: db}
}

func (r *EntitlementRepo) ListPlans(ctx context.Context, activeOnly bool) ([]models.MembershipPlan, error) {
	q := `
		SELECT tier_code, tier_rank, display_name, description,
		       monthly_price_etb, yearly_price_etb,
		       requires_national_id, requires_national_id_otp, requires_payment,
		       badge_label, badge_color, is_active, created_at, updated_at
		FROM membership_plans`
	if activeOnly {
		q += ` WHERE is_active = TRUE`
	}
	q += ` ORDER BY tier_rank ASC`

	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []models.MembershipPlan
	for rows.Next() {
		var p models.MembershipPlan
		if err := rows.Scan(
			&p.TierCode, &p.TierRank, &p.DisplayName, &p.Description,
			&p.MonthlyPriceETB, &p.YearlyPriceETB,
			&p.RequiresNationalID, &p.RequiresNationalIDOTP, &p.RequiresPayment,
			&p.BadgeLabel, &p.BadgeColor, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		plans = append(plans, p)
	}
	return plans, rows.Err()
}

func (r *EntitlementRepo) GetPlan(ctx context.Context, tierCode string) (*models.MembershipPlan, error) {
	var p models.MembershipPlan
	err := r.db.QueryRow(ctx, `
		SELECT tier_code, tier_rank, display_name, description,
		       monthly_price_etb, yearly_price_etb,
		       requires_national_id, requires_national_id_otp, requires_payment,
		       badge_label, badge_color, is_active, created_at, updated_at
		FROM membership_plans
		WHERE tier_code = $1`, strings.ToLower(strings.TrimSpace(tierCode))).Scan(
		&p.TierCode, &p.TierRank, &p.DisplayName, &p.Description,
		&p.MonthlyPriceETB, &p.YearlyPriceETB,
		&p.RequiresNationalID, &p.RequiresNationalIDOTP, &p.RequiresPayment,
		&p.BadgeLabel, &p.BadgeColor, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *EntitlementRepo) UpdatePlan(ctx context.Context, tierCode string, displayName, description *string, monthlyPrice, yearlyPrice *float64, reqNID, reqNIDOTP, isActive *bool) error {
	_, err := r.db.Exec(ctx, `
		UPDATE membership_plans
		SET display_name = COALESCE($2, display_name),
		    description = COALESCE($3, description),
		    monthly_price_etb = COALESCE($4, monthly_price_etb),
		    yearly_price_etb = COALESCE($5, yearly_price_etb),
		    requires_national_id = COALESCE($6, requires_national_id),
		    requires_national_id_otp = COALESCE($7, requires_national_id_otp),
		    is_active = COALESCE($8, is_active),
		    updated_at = NOW()
		WHERE tier_code = $1`,
		strings.ToLower(strings.TrimSpace(tierCode)),
		displayName, description, monthlyPrice, yearlyPrice, reqNID, reqNIDOTP, isActive,
	)
	return err
}

// SyncPlanPriceSetting keeps platform_settings *_price_etb keys aligned whenever an admin edits membership_plans.
func (r *EntitlementRepo) SyncPlanPriceSetting(ctx context.Context, tierCode string, monthlyPrice float64, adminID int) {
	if monthlyPrice <= 0 {
		return
	}
	valStr := fmt.Sprintf("%.2f", monthlyPrice)
	if float64(int64(monthlyPrice)) == monthlyPrice {
		valStr = fmt.Sprintf("%d", int64(monthlyPrice))
	}
	var keys []string
	switch strings.ToLower(strings.TrimSpace(tierCode)) {
	case "gold":
		keys = []string{"seller_gold_price_etb"}
	case "premium":
		keys = []string{"seller_premium_price_etb"}
	case "ultra":
		keys = []string{"seller_ultra_price_etb", "buyer_ultra_price_etb"}
	}
	for _, k := range keys {
		_, _ = r.db.Exec(ctx, `
			INSERT INTO platform_settings (key, value, updated_by, updated_at)
			VALUES ($1, $2, NULLIF($3, 0), NOW())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_by = COALESCE(EXCLUDED.updated_by, platform_settings.updated_by), updated_at = NOW()
		`, k, valStr, adminID)
	}
}

func (r *EntitlementRepo) ListEntitlements(ctx context.Context, tierCode string) ([]models.MembershipEntitlement, error) {
	q := `
		SELECT id, tier_code, feature_key, bool_value, int_value, numeric_value, text_value,
		       description, updated_by, updated_at
		FROM membership_entitlements`
	var args []interface{}
	if strings.TrimSpace(tierCode) != "" {
		q += ` WHERE tier_code = $1`
		args = append(args, strings.ToLower(strings.TrimSpace(tierCode)))
	}
	q += ` ORDER BY tier_code ASC, feature_key ASC`

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.MembershipEntitlement
	for rows.Next() {
		var e models.MembershipEntitlement
		if err := rows.Scan(
			&e.ID, &e.TierCode, &e.FeatureKey, &e.BoolValue, &e.IntValue,
			&e.NumericValue, &e.TextValue, &e.Description, &e.UpdatedBy, &e.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	return items, rows.Err()
}

func (r *EntitlementRepo) UpsertEntitlement(ctx context.Context, tierCode, featureKey string, boolVal *bool, intVal *int, numericVal *float64, textVal *string, desc string, adminID int) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO membership_entitlements (tier_code, feature_key, bool_value, int_value, numeric_value, text_value, description, updated_by, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, 0), NOW())
		ON CONFLICT (tier_code, feature_key) DO UPDATE SET
			bool_value = COALESCE(EXCLUDED.bool_value, membership_entitlements.bool_value),
			int_value = COALESCE(EXCLUDED.int_value, membership_entitlements.int_value),
			numeric_value = COALESCE(EXCLUDED.numeric_value, membership_entitlements.numeric_value),
			text_value = COALESCE(EXCLUDED.text_value, membership_entitlements.text_value),
			description = CASE WHEN EXCLUDED.description != '' THEN EXCLUDED.description ELSE membership_entitlements.description END,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()`,
		strings.ToLower(strings.TrimSpace(tierCode)),
		strings.TrimSpace(featureKey),
		boolVal, intVal, numericVal, textVal, strings.TrimSpace(desc), adminID,
	)
	return err
}

type UserMembershipSnapshot struct {
	UserID                     int
	DisplayName                string
	LegalName                  *string
	LegalNameVerifiedAt        *time.Time
	IdentityVerificationStatus string
	IdentityProviderReference  *string
	MembershipTier             string
	ShowMembershipBadge        bool
	IsActive                   bool
	IsBanned                   bool
	MembershipExpiresAt        *time.Time
	Capabilities               []string
}

func (r *EntitlementRepo) GetUserSnapshot(ctx context.Context, userID int) (*UserMembershipSnapshot, error) {
	var s UserMembershipSnapshot
	var legacyTier, legacyBuyerTier string
	err := r.db.QueryRow(ctx, `
		SELECT id,
		       COALESCE(NULLIF(display_name, ''), name, ''),
		       legal_name,
		       legal_name_verified_at,
		       COALESCE(identity_verification_status, 'unverified'),
		       identity_provider_reference,
		       CASE
		         WHEN membership_expires_at IS NOT NULL AND membership_expires_at <= NOW() THEN 'normal'
		         ELSE COALESCE(membership_tier, 'normal')
		       END,
		       CASE
		         WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW())
		              OR (tier_expires_at IS NOT NULL AND tier_expires_at <= NOW()) THEN 'normal'
		         ELSE COALESCE(tier::text, 'normal')
		       END,
		       CASE
		         WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW())
		              OR (buyer_tier_expires_at IS NOT NULL AND buyer_tier_expires_at <= NOW()) THEN 'normal'
		         ELSE COALESCE(buyer_tier::text, 'normal')
		       END,
		       COALESCE(show_membership_badge, TRUE),
		       is_active,
		       COALESCE(is_banned, FALSE),
		       membership_expires_at
		FROM users
		WHERE id = $1`, userID).Scan(
		&s.UserID, &s.DisplayName, &s.LegalName, &s.LegalNameVerifiedAt,
		&s.IdentityVerificationStatus, &s.IdentityProviderReference,
		&s.MembershipTier, &legacyTier, &legacyBuyerTier,
		&s.ShowMembershipBadge, &s.IsActive, &s.IsBanned, &s.MembershipExpiresAt,
	)
	if err != nil {
		return nil, err
	}
	u := models.User{
		MembershipTier: s.MembershipTier,
		Tier:           legacyTier,
		BuyerTier:      legacyBuyerTier,
	}
	s.MembershipTier = u.EffectiveTier()

	rows, err := r.db.Query(ctx, `SELECT capability FROM user_capabilities WHERE user_id = $1 AND status = 'active' ORDER BY capability ASC`, userID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var capName string
			if rows.Scan(&capName) == nil {
				s.Capabilities = append(s.Capabilities, capName)
			}
		}
	}
	return &s, nil
}

func (r *EntitlementRepo) SetBadgeVisibility(ctx context.Context, userID int, visible bool) error {
	tag, err := r.db.Exec(ctx, `UPDATE users SET show_membership_badge = $1, updated_at = NOW() WHERE id = $2`, visible, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user %d not found", userID)
	}
	return nil
}

func (r *EntitlementRepo) SetUserAccountStatus(ctx context.Context, userID int, active bool, reason string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET is_active = $1,
		    deactivation_reason = CASE WHEN $1 = FALSE THEN NULLIF($2, '') ELSE NULL END,
		    updated_at = NOW()
		WHERE id = $3 AND role != 'admin'`, active, reason, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("non-admin user %d not found", userID)
	}
	return nil
}
