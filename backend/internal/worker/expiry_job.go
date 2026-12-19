package jobs

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func StartExpiryJob(ctx context.Context, db *pgxpool.Pool, wg ...*sync.WaitGroup) {
	if len(wg) > 0 && wg[0] != nil {
		wg[0].Add(1)
	}
	go func() {
		if len(wg) > 0 && wg[0] != nil {
			defer wg[0].Done()
		}
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[expiry-job] recovered from panic: %v", r) //nolint:gosec // G117: error/value from internal source, not user-controlled input
			}
		}()
		// Run immediately on startup to catch any products that expired while the server was down.
		safeExpire(db)
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				safeExpire(db)
			case <-ctx.Done():
				log.Println("[expiry-job] shutting down") //nolint:gosec // G117: error/value from internal source, not user-controlled input
				return
			}
		}
	}()
}

// safeExpire wraps expire with a recover so a panic in one tick
// doesn't kill the goroutine — the job continues on the next tick.
func safeExpire(db *pgxpool.Pool) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[expiry-job] recovered from panic in expire: %v", r) //nolint:gosec // G117: error/value from internal source, not user-controlled input
		}
	}()
	expire(db)
	expireMembershipTiers(db)
	expireBuyerTiers(db)
	expireSellerTiers(db)
}

func expire(db *pgxpool.Pool) {
	jobID := logJobStart(db, "product_expiry")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	rows, err := db.Query(ctx,
		`UPDATE products
		 SET status = 'expired', updated_at = NOW()
		 WHERE status = 'approved'
		   AND expires_at IS NOT NULL
		   AND expires_at < NOW()
		 RETURNING id, seller_id`)
	if err != nil {
		log.Println("[expiry-job] update error")
		logJobFailed(db, jobID, err.Error())
		return
	}
	defer rows.Close()

	type expiredProduct struct {
		id       int
		sellerID int
	}
	var expired []expiredProduct
	for rows.Next() {
		var p expiredProduct
		if err := rows.Scan(&p.id, &p.sellerID); err == nil {
			expired = append(expired, p)
		}
	}
	if err := rows.Err(); err != nil {
		log.Println("[expiry-job] rows error") //nolint:gosec
		logJobFailed(db, jobID, err.Error())
		return
	}

	if len(expired) == 0 {
		logJobSuccess(db, jobID, 0)
		return
	}
	log.Printf("[expiry-job] expired %d products", len(expired)) //nolint:gosec // G117: error/value from internal source, not user-controlled input

	// Notify each seller — all values bound as $N params.
	for _, p := range expired {
		_, err := db.Exec(ctx, //nolint:gosec // G101/G201/G202: no sensitive data or SQL injection risk here
			`INSERT INTO notifications (user_id, title, message, type)
			 VALUES ($1, $2, $3, 'warning')`,
			p.sellerID,
			"Listing Expired",
			"Your listing has expired. Re-list it to make it visible again.",
		)
		if err != nil {
			log.Printf("[expiry-job] notify seller %d failed", p.sellerID) //nolint:gosec
		}
	}
	logJobSuccess(db, jobID, len(expired))
}

func expireMembershipTiers(db *pgxpool.Pool) {
	jobID := logJobStart(db, "membership_tier_expiry")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	rows, err := db.Query(ctx, `
		UPDATE users
		SET membership_tier = 'normal',
		    tier = 'normal',
		    buyer_tier = 'normal',
		    tier_expires_at = NULL,
		    buyer_tier_expires_at = NULL,
		    updated_at = NOW()
		WHERE membership_expires_at IS NOT NULL
		  AND membership_expires_at <= NOW()
		  AND (COALESCE(membership_tier, 'normal') <> 'normal'
		       OR COALESCE(tier::text, 'normal') <> 'normal'
		       OR COALESCE(buyer_tier::text, 'normal') <> 'normal')
		RETURNING id`)
	if err != nil {
		log.Printf("[expiry-job] membership tier update error: %v", err) //nolint:gosec // G117: internal database error
		logJobFailed(db, jobID, err.Error())
		return
	}
	defer rows.Close()

	var expiredIDs []int
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			expiredIDs = append(expiredIDs, id)
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("[expiry-job] membership tier rows error: %v", err) //nolint:gosec
		logJobFailed(db, jobID, err.Error())
		return
	}

	if len(expiredIDs) > 0 {
		log.Printf("[expiry-job] expired %d memberships", len(expiredIDs)) //nolint:gosec // G117: internal count
		for _, userID := range expiredIDs {
			_, _ = db.Exec(ctx,
				`INSERT INTO notifications (user_id, title, message, type)
				 VALUES ($1, $2, $3, 'warning')`,
				userID,
				"Membership Expired",
				"Your membership has expired and your account has returned to the Normal tier. Renew to regain paid membership benefits.",
			)
		}
	}
	logJobSuccess(db, jobID, len(expiredIDs))
}

func expireBuyerTiers(db *pgxpool.Pool) {
	jobID := logJobStart(db, "buyer_tier_expiry")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Reset expired buyer tiers back to 'normal' (NOT NULL column — cannot set NULL).
	// Also notify each affected buyer so they know their tier has lapsed.
	rows, err := db.Query(ctx, //nolint:gosec // G101/G201/G202: no sensitive data or SQL injection risk here
		`UPDATE users
		 SET buyer_tier = 'normal', buyer_tier_expires_at = NULL, updated_at = NOW()
		 WHERE buyer_tier != 'normal'
		   AND buyer_tier_expires_at IS NOT NULL
		   AND buyer_tier_expires_at < NOW()
		 RETURNING id`)
	if err != nil {
		log.Printf("[expiry-job] buyer tier update error: %v", err) //nolint:gosec // G117: error/value from internal source, not user-controlled input
		logJobFailed(db, jobID, err.Error())
		return
	}
	defer rows.Close()

	var expiredIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err == nil {
			expiredIDs = append(expiredIDs, id)
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("[expiry-job] buyer tier rows error: %v", err) //nolint:gosec
		logJobFailed(db, jobID, err.Error())
		return
	}

	count := len(expiredIDs)
	if count > 0 {
		log.Printf("[expiry-job] expired %d buyer tiers", count) //nolint:gosec // G117: error/value from internal source, not user-controlled input
		// Notify each buyer whose tier has lapsed.
		notifyCtx, notifyCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer notifyCancel()
		for _, uid := range expiredIDs {
			_, _ = db.Exec(notifyCtx, //nolint:gosec
				`INSERT INTO notifications (user_id, title, message, type)
				 VALUES ($1, $2, $3, 'warning')`,
				uid,
				"Buyer Membership Expired",
				"Your buyer membership has expired and has been reset to Normal tier. Renew to regain access.",
			)
		}
	}
	logJobSuccess(db, jobID, count)
}

func expireSellerTiers(db *pgxpool.Pool) {
	jobID := logJobStart(db, "seller_tier_expiry")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	rows, err := db.Query(ctx,
		`UPDATE users
		 SET tier = 'normal', tier_expires_at = NULL, updated_at = NOW()
		 WHERE tier != 'normal'
		   AND tier_expires_at IS NOT NULL
		   AND tier_expires_at < NOW()
		 RETURNING id`)
	if err != nil {
		log.Printf("[expiry-job] seller tier update error: %v", err)
		logJobFailed(db, jobID, err.Error())
		return
	}
	defer rows.Close()

	var expiredIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err == nil {
			expiredIDs = append(expiredIDs, id)
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("[expiry-job] seller tier rows error: %v", err)
		logJobFailed(db, jobID, err.Error())
		return
	}

	count := len(expiredIDs)
	if count > 0 {
		log.Printf("[expiry-job] expired %d seller tiers", count)
		notifyCtx, notifyCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer notifyCancel()
		for _, uid := range expiredIDs {
			_, _ = db.Exec(notifyCtx,
				`INSERT INTO notifications (user_id, title, message, type)
				 VALUES ($1, $2, $3, 'warning')`,
				uid,
				"Seller Membership Expired",
				"Your seller subscription tier has expired and has been reset to Normal tier. Renew to regain priority placement and higher limits.",
			)
		}
	}
	logJobSuccess(db, jobID, count)
}
