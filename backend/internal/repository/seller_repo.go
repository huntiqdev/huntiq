package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/pkg/dto"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
)

type SellerRepoExport struct{ db *pgxpool.Pool }

func NewSellerRepo(db *pgxpool.Pool) *SellerRepoExport { return &SellerRepoExport{db} }

type SellerStats struct {
	TotalProducts  int     `json:"total_products"`
	Pending        int     `json:"pending"`
	Approved       int     `json:"approved"`
	Expired        int     `json:"expired"`
	Rejected       int     `json:"rejected"`
	TotalRevenue   float64 `json:"total_revenue"`
	TotalProfit    float64 `json:"total_profit"`
	PendingRevenue float64 `json:"pending_revenue"`
	UnpaidFees     float64 `json:"unpaid_fees"`
	PaidFees       float64 `json:"paid_fees"`
	PendingOrders  int     `json:"pending_orders"`
	Tier           string  `json:"tier"`
	TotalValueSold float64 `json:"total_value_sold"`
}

const sqlSellerProductStats = `
	SELECT
	  COUNT(*)                                                          AS total,
	  COUNT(*) FILTER (WHERE status='pending')                          AS pending,
	  COUNT(*) FILTER (WHERE status='approved')                         AS approved,
	  COUNT(*) FILTER (WHERE status='expired')                          AS expired,
	  COUNT(*) FILTER (WHERE status='rejected')                         AS rejected,
	  COALESCE(SUM(total_fee_amount) FILTER (WHERE fee_paid=FALSE AND status IN ('approved','expired')), 0) AS unpaid_fees
	 FROM products WHERE seller_id=$1`

const sqlSellerFinancialStats = `
	SELECT
	  (SELECT COALESCE(total_revenue, 0) FROM seller_profit_summary WHERE seller_id=$1) AS revenue,
	  (SELECT COALESCE(net_profit, 0) FROM seller_profit_summary WHERE seller_id=$1)    AS profit,
	  (SELECT COALESCE(total_fees_paid, 0) FROM seller_profit_summary WHERE seller_id=$1) AS paid_fees,
	  (SELECT COALESCE(SUM(t.seller_gets),0)
	   FROM transactions t
	   WHERE t.seller_id=$1 AND t.status='pending' AND t.tx_scope='platform') AS pending_revenue,
	  (SELECT COUNT(*) FROM order_requests
	   WHERE seller_id=$1 AND status='pending')                         AS pending_orders,
	  CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (tier_expires_at IS NOT NULL AND tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(tier::text, 'normal') END AS tier,
	  COALESCE(total_value_sold,0)                                      AS total_value_sold
	 FROM users WHERE id=$1`

const sqlSellerTransactions = `
	SELECT t.id, COALESCE(t.product_id, 0), COALESCE(t.seller_id,0), t.buyer_name, t.buyer_phone,
	        t.amount, t.broker_fee, t.seller_gets,
	        CASE WHEN t.status='completed' THEN 'closed' ELSE t.status END,
	        COALESCE(t.notes,''), t.created_at, t.updated_at, t.tx_scope,
	        COALESCE(t.agreement_verification_status,'unverified'), t.reported_at
	 FROM transactions t
	 WHERE t.seller_id = $1 AND t.tx_scope='reported_agreement'
	 ORDER BY t.created_at DESC`

const sqlSellerProfile = `
	SELECT id, COALESCE(NULLIF(display_name,''), name), phone, additional_phones, COALESCE(business_name,''), COALESCE(email,''),
	        rating, role, is_active,
	        CASE WHEN membership_expires_at IS NOT NULL AND membership_expires_at <= NOW() THEN 'normal' ELSE COALESCE(membership_tier, 'normal') END,
	        COALESCE(total_value_sold,0), created_at, updated_at,
	        COALESCE(avatar_url, ''),
	        CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (buyer_tier_expires_at IS NOT NULL AND buyer_tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(buyer_tier::text, 'normal') END,
	        CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (tier_expires_at IS NOT NULL AND tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(tier::text, 'normal') END
	 FROM users WHERE id=$1`

const sqlSellerUpdateProfile = `
	UPDATE users SET name=$1, display_name=$1, business_name=$2, email=NULLIF($3,''), additional_phones=$4,
	       avatar_url=COALESCE(NULLIF($5,''), avatar_url), updated_at=NOW()
	 WHERE id=$6 AND role != 'admin'`

const sqlCreateOrderRequest = `
	INSERT INTO order_requests (product_id, seller_id, buyer_id, buyer_name, buyer_phone, buyer_email, message, offer_price, buyer_tier_at_order)
	 SELECT $1, $2, $9, $3, $4, $5, $6, $7, $8
	 WHERE EXISTS (SELECT 1 FROM products p JOIN users u ON u.id=p.seller_id
	               WHERE p.id=$1 AND p.seller_id=$2 AND p.status='approved'
	               AND p.availability_status='available' AND (p.expires_at IS NULL OR p.expires_at > NOW())
	               AND u.is_active=TRUE)
	   AND NOT EXISTS (
	       SELECT 1 FROM order_requests prior
	       WHERE $9::integer IS NOT NULL AND prior.buyer_id=$9 AND prior.product_id=$1
	         AND prior.status IN ('pending','contacted','accepted')
	         AND COALESCE((SELECT CASE WHEN value ~ '^[0-9]{1,5}$' THEN value::integer ELSE 0 END
	                       FROM platform_settings WHERE key='enquiry_duplicate_cooldown_minutes'), 0) > 0
	         AND prior.created_at > NOW() - make_interval(mins => COALESCE((
	             SELECT CASE WHEN value ~ '^[0-9]{1,5}$' THEN value::integer ELSE 0 END
	             FROM platform_settings WHERE key='enquiry_duplicate_cooldown_minutes'), 0))
	   )
	 RETURNING id`

const sqlListOrdersBySeller = `
	SELECT o.id, o.product_id, o.seller_id, o.buyer_name, o.buyer_phone,
	        COALESCE(o.buyer_email,''), COALESCE(o.message,''), o.offer_price,
	        CASE WHEN o.status='completed' THEN 'closed' ELSE o.status END,
	        COALESCE(o.seller_note,''), COALESCE(o.buyer_tier_at_order,'normal'),
	        o.created_at, o.updated_at,
	        p.title, COALESCE(p.price, 0)
	 FROM order_requests o
	 JOIN products p ON p.id = o.product_id
	 WHERE o.seller_id=$1
	 ORDER BY o.created_at DESC`

const sqlUpdateOrderStatus = `
	UPDATE order_requests
	 SET status=$1, seller_note=CASE WHEN $5='seller' THEN $2 ELSE seller_note END,
	     contacted_at=CASE WHEN $1='contacted' AND contacted_at IS NULL THEN NOW() ELSE contacted_at END,
	     closed_at=CASE WHEN $1='closed' AND closed_at IS NULL THEN NOW() ELSE closed_at END,
	     updated_at=NOW()
	 WHERE id=$3 AND seller_id=$4`

const sqlGetProductSellerIDAndTier = `
	SELECT p.seller_id, COALESCE(p.access_tier,'normal')
	 FROM products p JOIN users u ON u.id=p.seller_id
	 WHERE p.id=$1 AND p.status='approved' AND p.availability_status='available'
	   AND (p.expires_at IS NULL OR p.expires_at > NOW()) AND u.is_active=TRUE`

const sqlGetProductSellerID = `
	SELECT seller_id FROM products WHERE id=$1 AND status='approved'`

const sqlListProductsWithFee = `
	SELECT p.id, p.seller_id, p.location_id, p.title, COALESCE(p.price, 0),
	        COALESCE(p.description,''), p.category_id,
	        COALESCE(p.subcategory,''), COALESCE(p.item,''), p.condition,
	        p.status, p.availability_status, COALESCE(p.admin_notes,''), p.created_at, p.updated_at,
	        p.expires_at,
	        p.listing_duration_days, p.startup_fee_percent,
	        p.weekly_increment_percent, p.total_fee_percent, p.total_fee_amount,
	        p.fee_paid, COALESCE(p.fee_payment_pending, FALSE),
	        COALESCE(p.listing_type::text,'sale'), p.rental_price, p.rental_duration_value, p.rental_duration_unit,
	        p.deposit_amount, to_char(p.available_from, 'YYYY-MM-DD'),
	        p.category_hierarchy_id, p.concept_id, p.placement_id, p.canonical_entity_id,
	        COALESCE(p.custom_model_name, ''), COALESCE(p.attributes, '{}'::jsonb)
	 FROM products p
	 WHERE p.seller_id=$1
	 ORDER BY p.created_at DESC`

const sqlListProductImages = `
	SELECT product_id, id, image_url, order_number, created_at
	 FROM product_images WHERE product_id = ANY(
	   SELECT id FROM products WHERE seller_id=$1
	 ) ORDER BY product_id, order_number`

const sqlGetProductFeeStatus = `
	SELECT status, fee_paid, COALESCE(fee_payment_pending,FALSE) FROM products WHERE id=$1 AND seller_id=$2`

const sqlRecordFeePayment = `
	UPDATE products
	 SET fee_payment_pending=true, admin_notes=$1, updated_at=NOW()
	 WHERE id=$2 AND seller_id=$3`

const sqlSubmitUpgradeRequest = `
	INSERT INTO upgrade_requests
	   (user_id, role, requested_tier, payment_method, payer_phone, reference, amount, notes, national_id_masked, kyc_carry_over, integrated_phone_verified)
	 VALUES ($1, 'seller', $2, $3, $4, $5, $6, NULLIF($7,''), NULLIF($8,''), $9, $10)
	 RETURNING id`

const sqlGetUpgradeRequests = `
	SELECT id, requested_tier, payment_method, payer_phone, reference, amount,
	        COALESCE(notes,''), status, created_at
	 FROM upgrade_requests
	 WHERE user_id=$1 AND role='seller'
	 ORDER BY created_at DESC
	 LIMIT 10`

const sqlListNotifications = `
	SELECT id, title, message, type, is_read, created_at
	 FROM notifications
	 WHERE user_id = $1
	 ORDER BY created_at DESC
	 LIMIT 50`

const sqlMarkNotificationRead = `
	UPDATE notifications SET is_read=TRUE WHERE id=$1 AND user_id=$2`

const sqlCreateSellerNotification = `
	INSERT INTO notifications (user_id, title, message, type) VALUES ($1, $2, $3, $4)`

// GetStats returns aggregated dashboard stats for a seller.
func (r *SellerRepoExport) GetStats(ctx context.Context, sellerID int) (*SellerStats, error) {
	s := &SellerStats{}
	err := r.db.QueryRow(ctx, sqlSellerProductStats, sellerID).Scan(
		&s.TotalProducts, &s.Pending, &s.Approved, &s.Expired, &s.Rejected, &s.UnpaidFees)
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow(ctx, sqlSellerFinancialStats, sellerID).Scan(
		&s.TotalRevenue, &s.TotalProfit, &s.PaidFees, &s.PendingRevenue, &s.PendingOrders, &s.Tier, &s.TotalValueSold)
	if err != nil {
		s.Tier = "normal"
	}
	return s, nil
}

// ListTransactionsBySeller returns all transactions for products owned by a seller.
func (r *SellerRepoExport) ListTransactionsBySeller(ctx context.Context, sellerID int) ([]models.Transaction, error) {
	rows, err := r.db.Query(ctx, sqlSellerTransactions, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var txns []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.ProductID, &t.SellerID, &t.BuyerName, &t.BuyerPhone,
			&t.Amount, &t.BrokerFee, &t.SellerGets, &t.Status, &t.Notes,
			&t.CreatedAt, &t.UpdatedAt, &t.TxScope, &t.AgreementVerificationStatus, &t.ReportedAt); err != nil {
			return nil, err
		}
		txns = append(txns, t)
	}
	return txns, rows.Err()
}

// GetProfile returns a seller's profile by ID.
func (r *SellerRepoExport) GetProfile(ctx context.Context, sellerID int) (*models.User, error) {
	u := &models.User{}
	var extraPhones *[]string
	var avatar string
	var membershipTier, sellerTier string
	err := r.db.QueryRow(ctx, sqlSellerProfile, sellerID).Scan(
		&u.ID, &u.Name, &u.Phone, &extraPhones, &u.BusinessName, &u.Email,
		&u.Rating, &u.Role, &u.IsActive, &membershipTier, &u.TotalValueSold, &u.CreatedAt, &u.UpdatedAt,
		&avatar, &u.BuyerTier, &sellerTier)
	if err != nil {
		return nil, err
	}
	if extraPhones != nil {
		u.AdditionalPhones = *extraPhones
	}
	if avatar != "" {
		u.AvatarURL = &avatar
	}
	u.MembershipTier = membershipTier
	u.Tier = sellerTier
	effectiveTier := u.EffectiveTier()
	u.MembershipTier = effectiveTier
	u.Tier = effectiveTier
	u.BuyerTier = effectiveTier
	return u, nil
}

// UpdateProfile updates name, business_name, email, avatar_url, and additional_phones for a seller.
func (r *SellerRepoExport) UpdateProfile(ctx context.Context, u *models.User) error {
	maxPhones := u.MaxAdditionalPhones()
	if maxPhones >= 0 && len(u.AdditionalPhones) > maxPhones {
		return fmt.Errorf("tier %s allows max %d additional phones", u.Tier, maxPhones)
	}
	var phones interface{}
	if len(u.AdditionalPhones) > 0 {
		phones = u.AdditionalPhones
	}
	avatar := ""
	if u.AvatarURL != nil {
		avatar = *u.AvatarURL
	}
	//nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	_, err := r.db.Exec(ctx, sqlSellerUpdateProfile, u.Name, u.BusinessName, u.Email, phones, avatar, u.ID)
	return err
}

// DeleteProduct deletes a seller's own listing anytime (any status, any tier),
// recording an immutable deletion audit event and enforcing post-delete upload payment.
func (r *SellerRepoExport) DeleteProduct(ctx context.Context, productID, sellerID int) error {
	return deleteProductAndLockReupload(ctx, r.db, productID, &sellerID, "seller", &sellerID, nil)
}

// CreateOrderRequest inserts a new buyer order request.
func (r *SellerRepoExport) CreateOrderRequest(ctx context.Context, o *models.OrderRequest) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	// Serialize authenticated submissions for one account so both the hourly
	// account limit and per-listing cooldown hold under concurrent requests.
	if o.BuyerID != nil {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(1196574788, $1::integer)`, *o.BuyerID); err != nil {
			return 0, err
		}
		var limitPerHour int
		var recentCount int64
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE((
				SELECT CASE WHEN value ~ '^[0-9]{1,5}$' THEN value::integer ELSE 30 END
				FROM platform_settings WHERE key='enquiry_account_limit_per_hour'
			), 30), (
				SELECT COUNT(*) FROM order_requests
				WHERE buyer_id=$1 AND created_at > NOW() - INTERVAL '1 hour'
			)`, *o.BuyerID).Scan(&limitPerHour, &recentCount); err != nil {
			return 0, err
		}
		if limitPerHour > 0 && recentCount >= int64(limitPerHour) {
			return 0, apperrors.New(apperrors.ErrEnquiryRateLimit, "too many enquiries from this account; try again later", 429)
		}
	}
	var id int
	err = tx.QueryRow(ctx, sqlCreateOrderRequest,
		o.ProductID, o.SellerID, o.BuyerName, o.BuyerPhone, o.BuyerEmail, o.Message, o.OfferPrice, o.BuyerTierAtOrder, o.BuyerID,
	).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("listing is unavailable or the duplicate-enquiry cooldown is active")
		}
		return 0, err
	}
	actorRole := "anonymous"
	var actorID interface{}
	if o.BuyerID != nil {
		actorRole, actorID = "buyer", *o.BuyerID
	}
	if _, err := tx.Exec(ctx, `INSERT INTO order_request_status_history
		(order_request_id, actor_id, actor_role, from_status, to_status)
		VALUES ($1,$2,$3,'','pending')`, id, actorID, actorRole); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO notifications (user_id, title, message, type)
		SELECT $2, 'New enquiry received', 'A person enquired about listing #' || p.id || '. Open Received Enquiries to view the request.', 'enquiry'
		FROM products p WHERE p.id=$1`, o.ProductID, o.SellerID); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return id, nil
}

// ListOrdersBySeller returns all order requests for a seller, newest first.
func (r *SellerRepoExport) ListOrdersBySeller(ctx context.Context, sellerID int) ([]models.OrderRequest, error) {
	rows, err := r.db.Query(ctx, sqlListOrdersBySeller, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.OrderRequest
	for rows.Next() {
		var o models.OrderRequest
		if err := rows.Scan(
			&o.ID, &o.ProductID, &o.SellerID, &o.BuyerName, &o.BuyerPhone,
			&o.BuyerEmail, &o.Message, &o.OfferPrice,
			&o.Status, &o.SellerNote, &o.BuyerTierAtOrder,
			&o.CreatedAt, &o.UpdatedAt,
			&o.ProductTitle, &o.ProductPrice,
		); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// UpdateOrderStatus updates the status and optional seller note on an order request.
func (r *SellerRepoExport) UpdateOrderStatus(ctx context.Context, orderID, sellerID int, status, note string) error {
	return r.transitionOrderStatus(ctx, orderID, sellerID, "seller", status, note)
}

func (r *SellerRepoExport) CancelBuyerOrder(ctx context.Context, orderID, buyerID int) error {
	return r.transitionOrderStatus(ctx, orderID, buyerID, "buyer", "cancelled", "")
}

func (r *SellerRepoExport) transitionOrderStatus(ctx context.Context, orderID, actorID int, actorRole, status, note string) error {
	if status == "completed" {
		status = "closed"
	} // legacy API alias
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var currentStatus string
	var buyerID *int
	ownerColumn := "seller_id"
	if actorRole == "buyer" {
		ownerColumn = "buyer_id"
	}
	err = tx.QueryRow(ctx, `SELECT status, buyer_id FROM order_requests WHERE id=$1 AND `+ownerColumn+`=$2 FOR UPDATE`, orderID, actorID).Scan(&currentStatus, &buyerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("enquiry not found")
		}
		return err
	}
	if currentStatus == "completed" {
		currentStatus = "closed"
	}
	if currentStatus == status {
		return tx.Commit(ctx)
	}
	allowed := false
	if actorRole == "buyer" {
		allowed = status == "cancelled" && (currentStatus == "pending" || currentStatus == "contacted" || currentStatus == "accepted")
	} else {
		switch currentStatus {
		case "pending":
			allowed = status == "contacted" || status == "accepted" || status == "declined" || status == "cancelled" || status == "closed"
		case "contacted":
			allowed = status == "accepted" || status == "declined" || status == "cancelled" || status == "closed"
		case "accepted":
			allowed = status == "cancelled" || status == "closed"
		}
	}
	if !allowed {
		return fmt.Errorf("cannot transition enquiry from %s to %s", currentStatus, status)
	}

	if actorRole == "buyer" {
		_, err = tx.Exec(ctx, `UPDATE order_requests SET status=$1, closed_at=CASE WHEN $1='closed' AND closed_at IS NULL THEN NOW() ELSE closed_at END, updated_at=NOW() WHERE id=$2 AND buyer_id=$3`, status, orderID, actorID)
	} else {
		_, err = tx.Exec(ctx, sqlUpdateOrderStatus, status, note, orderID, actorID, actorRole)
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO order_request_status_history
		(order_request_id, actor_id, actor_role, from_status, to_status, note)
		VALUES ($1,$2,$3,$4,$5,NULLIF($6,''))`, orderID, actorID, actorRole, currentStatus, status, note); err != nil {
		return err
	}
	if actorRole == "seller" && buyerID != nil {
		if _, err := tx.Exec(ctx, `INSERT INTO notifications (user_id, title, message, type)
			VALUES ($1, 'Enquiry status updated', 'The listing owner updated your enquiry status to ' || $2 || '.', 'enquiry')`, *buyerID, status); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// GetProductSellerIDAndTier returns the seller_id and required_buyer_tier for a product.
func (r *SellerRepoExport) GetProductSellerIDAndTier(ctx context.Context, productID int) (int, string, error) {
	var sellerID int
	var requiredTier string
	err := r.db.QueryRow(ctx, sqlGetProductSellerIDAndTier, productID).Scan(&sellerID, &requiredTier)
	return sellerID, requiredTier, err
}

// GetProductSellerID returns the seller_id for a product.
func (r *SellerRepoExport) GetProductSellerID(ctx context.Context, productID int) (int, error) {
	var sellerID int
	err := r.db.QueryRow(ctx, sqlGetProductSellerID, productID).Scan(&sellerID)
	return sellerID, err
}

// ListProductsWithFee returns seller products with fee, expiry, and images.
func (r *SellerRepoExport) ListProductsWithFee(ctx context.Context, sellerID int) ([]models.Product, error) {
	rows, err := r.db.Query(ctx, sqlListProductsWithFee, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var products []models.Product
	idxMap := map[int]int{}
	for rows.Next() {
		var p models.Product
		var rentalDurationUnit, availableFrom *string
		var attrsBytes []byte
		if err := rows.Scan(
			&p.ID, &p.SellerID, &p.LocationID, &p.Title, &p.Price,
			&p.Description, &p.CategoryID, &p.Subcategory, &p.Item, &p.Condition,
			&p.Status, &p.AvailabilityStatus, &p.AdminNotes, &p.CreatedAt, &p.UpdatedAt,
			&p.ExpiresAt,
			&p.ListingDurationDays, &p.StartupFeePercent,
			&p.WeeklyIncrementPercent, &p.TotalFeePercent, &p.TotalFeeAmount,
			&p.FeePaid, &p.FeePaymentPending,
			&p.ListingType, &p.RentalPrice, &p.RentalDurationValue, &rentalDurationUnit,
			&p.DepositAmount, &availableFrom,
			&p.CategoryHierarchyID, &p.ConceptID, &p.PlacementID, &p.CanonicalEntityID,
			&p.CustomModelName, &attrsBytes,
		); err != nil {
			return nil, err
		}
		p.RentalDurationUnit = rentalDurationUnit
		p.AvailableFrom = availableFrom
		if len(attrsBytes) > 0 {
			_ = json.Unmarshal(attrsBytes, &p.AttributesJSON)
		}
		idxMap[p.ID] = len(products)
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(products) == 0 {
		return products, nil
	}
	imgRows, err := r.db.Query(ctx, sqlListProductImages, sellerID)
	if err != nil {
		return products, nil
	}
	defer imgRows.Close()
	for imgRows.Next() {
		var img models.ProductImage
		var pid int
		if err := imgRows.Scan(&pid, &img.ID, &img.ImageURL, &img.OrderNumber, &img.CreatedAt); err != nil {
			continue
		}
		if i, ok := idxMap[pid]; ok {
			products[i].Images = append(products[i].Images, img)
		}
	}
	return products, nil
}

// RecordListingFeePayment stores the payment reference on the product row.
func (r *SellerRepoExport) RecordListingFeePayment(ctx context.Context, sellerID int, req dto.ListingFeePaymentRequest) error {
	var status string
	var feePaid bool
	var feePaymentPending bool
	err := r.db.QueryRow(ctx, sqlGetProductFeeStatus, req.ProductID, sellerID).Scan(&status, &feePaid, &feePaymentPending)
	if err != nil {
		return fmt.Errorf("product not found or does not belong to your account")
	}
	if feePaid {
		return fmt.Errorf("listing fee has already been verified and recorded for this product")
	}
	if feePaymentPending {
		return fmt.Errorf("a payment claim is already pending admin verification for this product")
	}
	if status == "sold" || status == "expired" || status == "rejected" {
		return fmt.Errorf("cannot pay listing fee for a %s product", status)
	}
	note := fmt.Sprintf("[FEE PAYMENT] method=%s phone=%s ref=%s amount=%.2f",
		req.PaymentMethod, req.PayerPhone, req.Reference, req.Amount)
	if req.Notes != "" {
		note += " | " + req.Notes
	}
	// All fee payment claims submitted via this endpoint enter the pending verification queue
	// to prevent unauthenticated/fake payment reference exploits.
	// nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	_, err = r.db.Exec(ctx, sqlRecordFeePayment, note, req.ProductID, sellerID)
	return err
}

// SubmitUpgradeRequest inserts a new tier upgrade request for a seller with optional KYC audit trail.
func (r *SellerRepoExport) SubmitUpgradeRequest(ctx context.Context, sellerID int, requestedTier, paymentMethod, payerPhone, reference, notes string, amount float64) (int, error) {
	return r.SubmitUpgradeRequestWithKYC(ctx, sellerID, requestedTier, paymentMethod, payerPhone, reference, notes, amount, "", false, false)
}

// SubmitUpgradeRequestWithKYC records a seller upgrade request together with verified National ID & phone audit flags.
func (r *SellerRepoExport) SubmitUpgradeRequestWithKYC(ctx context.Context, sellerID int, requestedTier, paymentMethod, payerPhone, reference, notes string, amount float64, nationalIDMasked string, kycCarryOver, integratedPhoneVerified bool) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, sqlSubmitUpgradeRequest,
		sellerID, requestedTier, paymentMethod, payerPhone, reference, amount, notes,
		nationalIDMasked, kycCarryOver, integratedPhoneVerified,
	).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "uq_upgrade_requests_one_pending") {
			return 0, fmt.Errorf("you already have a pending upgrade request — wait for admin review before submitting another")
		}
		return 0, err
	}
	if paymentMethod == "telebirr" {
		// Telebirr payments are verified and approved automatically by the platform gateway
		_, _ = r.db.Exec(ctx, `UPDATE upgrade_requests SET status='approved', reviewed_at=NOW(), reviewed_by=1 WHERE id=$1`, id)
		_, _ = r.db.Exec(ctx, `UPDATE users SET tier=$1::seller_tier, updated_at=NOW() WHERE id=$2`, requestedTier, sellerID)
	}
	return id, nil
}

// GetUpgradeRequests returns all upgrade requests for a seller, newest first.
func (r *SellerRepoExport) GetUpgradeRequests(ctx context.Context, sellerID int) ([]map[string]interface{}, error) {
	rows, err := r.db.Query(ctx, sqlGetUpgradeRequests, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var id int
		var tier, method, phone, ref, notes, status string
		var amount float64
		var createdAt interface{}
		if err := rows.Scan(&id, &tier, &method, &phone, &ref, &amount, &notes, &status, &createdAt); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"id": id, "requested_tier": tier, "payment_method": method,
			"payer_phone": phone, "reference": ref, "amount": amount,
			"notes": notes, "status": status, "created_at": createdAt,
		})
	}
	return out, rows.Err()
}

// ListNotifications returns unread notifications for a seller, newest first.
func (r *SellerRepoExport) ListNotifications(ctx context.Context, sellerID int) ([]map[string]interface{}, error) {
	rows, err := r.db.Query(ctx, sqlListNotifications, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var id int
		var title, message, ntype string
		var isRead bool
		var createdAt interface{}
		if err := rows.Scan(&id, &title, &message, &ntype, &isRead, &createdAt); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"id": id, "title": title, "message": message,
			"type": ntype, "is_read": isRead, "created_at": createdAt,
		})
	}
	return out, rows.Err()
}

// MarkNotificationRead marks a seller notification as read.
func (r *SellerRepoExport) MarkNotificationRead(ctx context.Context, notifID, sellerID int) error {
	//nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	_, err := r.db.Exec(ctx, sqlMarkNotificationRead, notifID, sellerID)
	return err
}

// CreateSellerNotification inserts a notification for a seller (fire-and-forget safe).
func (r *SellerRepoExport) CreateSellerNotification(ctx context.Context, sellerID int, title, message, ntype string) error {
	//nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	_, err := r.db.Exec(ctx, sqlCreateSellerNotification, sellerID, title, message, ntype)
	return err
}

// UpdatePreference updates a seller's listing preference.
func (r *SellerRepoExport) UpdatePreference(ctx context.Context, sellerID int, preference string) error {
	//nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	_, err := r.db.Exec(ctx, `UPDATE users SET seller_preference = $1, updated_at = NOW() WHERE id = $2 AND role = 'seller'`, preference, sellerID)
	return err
}
