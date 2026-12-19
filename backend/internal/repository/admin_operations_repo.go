package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

func (r *AdminRepo) GetOperationsHealth(ctx context.Context) (*models.OperationsHealth, error) {
	var h models.OperationsHealth
	err := r.db.QueryRow(ctx, `SELECT * FROM operations_health LIMIT 1`).Scan( //nolint:gosec
		&h.TotalJobs24h, &h.FailedJobs24h, &h.StuckJobs,
		&h.InactiveUsers, &h.StalePendingProducts, &h.ExpiredOTPs, &h.StaleUpgradeRequests,
		&h.DatabaseSize, &h.ProductsTableSize, &h.UsersTableSize)
	if err != nil {
		return nil, err
	}
	return &h, nil
}

// ListJobStatusSummary returns job execution statistics
func (r *AdminRepo) ListJobStatusSummary(ctx context.Context) ([]models.JobStatusSummary, error) {
	rows, err := r.db.Query(ctx, `SELECT * FROM job_status_summary`) //nolint:gosec
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []models.JobStatusSummary
	for rows.Next() {
		var j models.JobStatusSummary
		if err := rows.Scan(&j.JobName, &j.TotalRuns, &j.SuccessfulRuns, &j.FailedRuns,
			&j.CurrentlyRunning, &j.LastRunAt, &j.LastSuccessAt, &j.LastFailureAt,
			&j.AvgDurationMS, &j.TotalRecordsProcessed); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

// ListRecentFailedJobs returns recent failed job executions
func (r *AdminRepo) ListRecentFailedJobs(ctx context.Context, limit int) ([]models.JobExecutionLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := r.db.Query(ctx, `SELECT * FROM recent_failed_jobs LIMIT $1`, limit) //nolint:gosec
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []models.JobExecutionLog
	for rows.Next() {
		var j models.JobExecutionLog
		if err := rows.Scan(&j.ID, &j.JobName, &j.StartedAt, &j.CompletedAt,
			&j.DurationMS, &j.RecordsProcessed, &j.ErrorMessage, &j.CreatedAt); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

// ── Seller Verification (Role 08) ─────────────────────────────────────────────

// ListVerificationDocuments returns seller verification documents with pagination
func (r *AdminRepo) ListVerificationDocuments(ctx context.Context, status string, page, limit int) ([]models.SellerVerificationDocument, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	var wb strings.Builder
	wb.WriteString("1=1")
	args := []interface{}{}

	if status != "" && status != "all" {
		args = appendCond(&wb, args, " AND d.status=", status)
	}
	whereStr := "d.verification_kind = 'seller_document' AND " + wb.String()

	var total int
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM identity_verifications d WHERE `+whereStr, args...).Scan(&total) //nolint:gosec

	i := len(args) + 1
	args = append(args, limit, offset)
	rows, err := r.db.Query(ctx, //nolint:gosec
		`SELECT d.id::int, d.user_id, COALESCE(d.document_type, d.credential_type), COALESCE(d.file_url,''), COALESCE(d.file_name,''),
		        COALESCE(d.file_size_bytes, 0), d.status::text, d.reviewed_by, d.verified_at,
		        COALESCE(d.reject_reason,''), COALESCE(d.notes,''), d.created_at, d.updated_at,
		        u.name AS seller_name, COALESCE(r.name,'') AS reviewer_name
		 FROM identity_verifications d
		 JOIN users u ON u.id = d.user_id
		 LEFT JOIN users r ON r.id = d.reviewed_by
		 WHERE `+whereStr+`
		 ORDER BY d.created_at DESC
		 LIMIT $`+strconv.Itoa(i)+` OFFSET $`+strconv.Itoa(i+1),
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var docs []models.SellerVerificationDocument
	for rows.Next() {
		var d models.SellerVerificationDocument
		if err := rows.Scan(&d.ID, &d.SellerID, &d.DocumentType, &d.FileURL, &d.FileName,
			&d.FileSizeBytes, &d.Status, &d.ReviewedBy, &d.ReviewedAt,
			&d.RejectReason, &d.Notes, &d.CreatedAt, &d.UpdatedAt,
			&d.SellerName, &d.ReviewerName); err != nil {
			return nil, 0, err
		}
		docs = append(docs, d)
	}
	return docs, total, rows.Err()
}

// ReviewVerificationDocument approves or rejects a verification document
func (r *AdminRepo) ReviewVerificationDocument(ctx context.Context, docID, adminID int, status, reason, notes string) error {
	if status != "approved" && status != "rejected" {
		return fmt.Errorf("status must be approved or rejected")
	}
	mappedStatus := status
	if status == "approved" {
		mappedStatus = "verified"
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var sellerID int
	err = tx.QueryRow(ctx, //nolint:gosec
		`UPDATE identity_verifications
		 SET status=$1::identity_verification_status, reviewed_by=$2,
		     verified_at=CASE WHEN $1 = 'verified' THEN NOW() ELSE NULL END,
		     reject_reason=$3, notes=$4, updated_at=NOW()
		 WHERE id=$5 AND verification_kind='seller_document' AND status='pending'
		 RETURNING user_id`,
		mappedStatus, adminID, reason, notes, docID).Scan(&sellerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("document not found or already reviewed")
		}
		return err
	}

	if status == "approved" && sellerID > 0 {
		userTag, err := tx.Exec(ctx, `UPDATE users SET identity_verified=true, updated_at=NOW() WHERE id=$1`, sellerID)
		if err != nil {
			return fmt.Errorf("mark seller identity verified: %w", err)
		}
		if userTag.RowsAffected() == 0 {
			return fmt.Errorf("seller account not found")
		}
	}
	return tx.Commit(ctx)
}

// ── Trust & Safety (Role 21) ──────────────────────────────────────────────────

// ListAbuseReports returns abuse reports with pagination and filtering
func (r *AdminRepo) ListAbuseReports(ctx context.Context, f models.AbuseReportFilter) ([]models.AbuseReport, int, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 50
	}
	if f.Page < 1 {
		f.Page = 1
	}
	offset := (f.Page - 1) * f.Limit

	var wb strings.Builder
	wb.WriteString("1=1")
	args := []interface{}{}

	if f.Status != "" && f.Status != "all" {
		args = appendCond(&wb, args, " AND a.status=", f.Status)
	}
	if f.Priority != "" && f.Priority != "all" {
		args = appendCond(&wb, args, " AND a.priority=", f.Priority)
	}
	if f.Reason != "" && f.Reason != "all" {
		args = appendCond(&wb, args, " AND a.reason=", f.Reason)
	}
	if f.ReportedUserID > 0 {
		args = appendCond(&wb, args, " AND a.reported_user_id=", f.ReportedUserID)
	}
	whereStr := strings.ReplaceAll(wb.String(), "a.reported_user_id=", "a.subject_user_id=")
	whereStr = "a.case_type = 'abuse_report' AND " + whereStr

	var total int
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM moderation_cases a WHERE `+whereStr, args...).Scan(&total) //nolint:gosec

	i := len(args) + 1
	args = append(args, f.Limit, offset)
	rows, err := r.db.Query(ctx, //nolint:gosec
		`SELECT a.id::int, a.reporter_id, COALESCE(a.payload->>'reporter_role',''), a.subject_user_id, a.product_id,
		        a.reason, a.description, a.evidence_urls, a.status, a.priority,
		        a.reviewed_by, a.reviewed_at, a.action_taken, a.decision,
		        a.created_at, a.updated_at,
		        COALESCE(rep.name,'Anonymous') AS reporter_name,
		        COALESCE(ru.name,'') AS reported_user_name,
		        COALESCE(p.title,'') AS reported_product_title,
		        COALESCE(rev.name,'') AS reviewer_name
		 FROM moderation_cases a
		 LEFT JOIN users rep ON rep.id = a.reporter_id
		 LEFT JOIN users ru ON ru.id = a.subject_user_id
		 LEFT JOIN products p ON p.id = a.product_id
		 LEFT JOIN users rev ON rev.id = a.reviewed_by
		 WHERE `+whereStr+`
		 ORDER BY a.priority DESC, a.created_at DESC
		 LIMIT $`+strconv.Itoa(i)+` OFFSET $`+strconv.Itoa(i+1),
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reports []models.AbuseReport
	for rows.Next() {
		var a models.AbuseReport
		if err := rows.Scan(&a.ID, &a.ReporterID, &a.ReporterRole, &a.ReportedUserID, &a.ReportedProductID,
			&a.Reason, &a.Description, &a.EvidenceURLs, &a.Status, &a.Priority,
			&a.ReviewedBy, &a.ReviewedAt, &a.ActionTaken, &a.ResolutionNotes,
			&a.CreatedAt, &a.UpdatedAt,
			&a.ReporterName, &a.ReportedUserName, &a.ReportedProductTitle, &a.ReviewerName); err != nil {
			return nil, 0, err
		}
		reports = append(reports, a)
	}
	return reports, total, rows.Err()
}

// ReviewAbuseReport updates the status and resolution of an abuse report and returns reported_user_id if any
func (r *AdminRepo) ReviewAbuseReport(ctx context.Context, reportID, adminID int, status, actionTaken, notes string) (*int, error) {
	validStatus := map[string]bool{"investigating": true, "resolved": true, "dismissed": true}
	if !validStatus[status] {
		return nil, fmt.Errorf("invalid status: must be investigating, resolved, or dismissed")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var reportedUserID *int
	var reportedProductID *int
	err = tx.QueryRow(ctx, //nolint:gosec
		`UPDATE moderation_cases
		 SET status=$1, reviewed_by=$2, reviewed_at=NOW(), action_taken=$3, decision=$4, updated_at=NOW()
		 WHERE id=$5 AND case_type='abuse_report'
		 RETURNING subject_user_id, product_id`,
		status, adminID, actionTaken, notes, reportID).Scan(&reportedUserID, &reportedProductID)
	if err != nil {
		return nil, err
	}

	// If action is removed or content_removed, reject the reported product to hide from marketplace
	if (actionTaken == "removed" || actionTaken == "content_removed") && reportedProductID != nil && *reportedProductID > 0 {
		_, _ = tx.Exec(ctx, `UPDATE products SET status='rejected', rejection_reason=$1, updated_at=NOW() WHERE id=$2`, notes, *reportedProductID)
	}

	// If action is suspended, atomically deactivate user and suspend capabilities
	if actionTaken == "suspended" && reportedUserID != nil && *reportedUserID > 0 {
		reason := "Account suspended via abuse report #" + strconv.Itoa(reportID)
		if notes != "" {
			reason += ": " + notes
		}
		_, err = tx.Exec(ctx,
			`UPDATE users 
			 SET is_active=FALSE, is_banned=FALSE, referral_suspended=TRUE, deactivation_reason=$1, updated_at=NOW() 
			 WHERE id=$2`,
			reason, *reportedUserID)
		if err != nil {
			return nil, fmt.Errorf("failed to suspend user: %w", err)
		}
		_, err = tx.Exec(ctx,
			`UPDATE user_capabilities 
			 SET status='suspended', 
			     metadata=jsonb_set(COALESCE(metadata, '{}'::jsonb), '{suspend_reason}', to_jsonb($2::text)) 
			 WHERE user_id=$1`,
			*reportedUserID, reason)
		if err != nil {
			return nil, fmt.Errorf("failed to suspend user capabilities: %w", err)
		}
	}

	// If action is banned, atomically ban user and revoke capabilities
	if actionTaken == "banned" && reportedUserID != nil && *reportedUserID > 0 {
		reason := "Account banned via abuse report #" + strconv.Itoa(reportID)
		if notes != "" {
			reason += ": " + notes
		}
		_, err = tx.Exec(ctx,
			`UPDATE users 
			 SET is_banned=TRUE, is_active=FALSE, referral_suspended=TRUE, referral_permanently_blocked=TRUE, referral_block_reason=$1, deactivation_reason=$1, updated_at=NOW() 
			 WHERE id=$2`,
			reason, *reportedUserID)
		if err != nil {
			return nil, fmt.Errorf("failed to ban user: %w", err)
		}
		_, err = tx.Exec(ctx,
			`UPDATE user_capabilities 
			 SET status='revoked', 
			     metadata=jsonb_set(COALESCE(metadata, '{}'::jsonb), '{ban_reason}', to_jsonb($2::text)) 
			 WHERE user_id=$1`,
			*reportedUserID, reason)
		if err != nil {
			return nil, fmt.Errorf("failed to revoke user capabilities: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return reportedUserID, nil
}

// UpdateAbuseReportPriority changes the priority of an abuse report
func (r *AdminRepo) UpdateAbuseReportPriority(ctx context.Context, reportID int, priority string) error {
	validPriority := map[string]bool{"low": true, "normal": true, "high": true, "critical": true}
	if !validPriority[priority] {
		return fmt.Errorf("invalid priority")
	}

	_, err := r.db.Exec(ctx, //nolint:gosec
		`UPDATE moderation_cases SET priority=$1, updated_at=NOW() WHERE id=$2 AND case_type='abuse_report'`,
		priority, reportID)
	return err
}

// ── Refund Management (Role 20) ───────────────────────────────────────────────

// ListRefundRequests returns refund requests with pagination and filtering
func (r *AdminRepo) ListRefundRequests(ctx context.Context, f models.RefundRequestFilter) ([]models.RefundRequest, int, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 50
	}
	if f.Page < 1 {
		f.Page = 1
	}
	offset := (f.Page - 1) * f.Limit

	var wb strings.Builder
	wb.WriteString("r.case_type='refund_request'")
	args := []interface{}{}

	if f.Status != "" && f.Status != "all" {
		args = appendCond(&wb, args, " AND r.status=", f.Status)
	}
	if f.RequesterRole != "" && f.RequesterRole != "all" {
		args = appendCond(&wb, args, " AND r.payload->>'requester_role'=", f.RequesterRole)
	}
	whereStr := wb.String()

	var total int
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM moderation_cases r WHERE `+whereStr, args...).Scan(&total) //nolint:gosec

	i := len(args) + 1
	args = append(args, f.Limit, offset)
	rows, err := r.db.Query(ctx, //nolint:gosec
		`SELECT r.id::int, r.transaction_id, r.product_id, COALESCE(r.reporter_id, 0), COALESCE(r.payload->>'requester_role',''),
		        COALESCE(r.amount, 0), r.reason, r.description, r.evidence_urls, r.status,
		        r.reviewed_by, r.reviewed_at, r.decision,
		        COALESCE(r.payload->>'refund_reference',''), r.resolved_at, r.created_at, r.updated_at,
		        COALESCE(u.name,'') AS requester_name,
		        COALESCE(p.title,'') AS product_title,
		        COALESCE(rev.name,'') AS reviewer_name
		 FROM moderation_cases r
		 LEFT JOIN users u ON u.id = r.reporter_id
		 LEFT JOIN products p ON p.id = r.product_id
		 LEFT JOIN users rev ON rev.id = r.reviewed_by
		 WHERE `+whereStr+`
		 ORDER BY r.created_at DESC
		 LIMIT $`+strconv.Itoa(i)+` OFFSET $`+strconv.Itoa(i+1),
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var refunds []models.RefundRequest
	for rows.Next() {
		var rf models.RefundRequest
		if err := rows.Scan(&rf.ID, &rf.TransactionID, &rf.ProductID, &rf.RequesterID, &rf.RequesterRole,
			&rf.Amount, &rf.Reason, &rf.Description, &rf.EvidenceURLs, &rf.Status,
			&rf.ReviewedBy, &rf.ReviewedAt, &rf.RejectReason,
			&rf.RefundReference, &rf.ProcessedAt, &rf.CreatedAt, &rf.UpdatedAt,
			&rf.RequesterName, &rf.ProductTitle, &rf.ReviewerName); err != nil {
			return nil, 0, err
		}
		refunds = append(refunds, rf)
	}
	return refunds, total, rows.Err()
}

// ReviewRefundRequest approves or rejects a refund request
func (r *AdminRepo) ReviewRefundRequest(ctx context.Context, refundID, adminID int, approved bool, reason string) error {
	status := "approved"
	if !approved {
		status = "rejected"
	}

	var requesterID int
	err := r.db.QueryRow(ctx, `SELECT COALESCE(reporter_id, 0) FROM moderation_cases WHERE id=$1 AND case_type='refund_request'`, refundID).Scan(&requesterID)
	if err != nil {
		return fmt.Errorf("refund request not found")
	}
	if requesterID == adminID {
		return errors.New("maker-checker separation: administrator cannot review their own refund request")
	}

	tag, err := r.db.Exec(ctx, //nolint:gosec
		`UPDATE moderation_cases
		 SET status=$1, reviewed_by=$2, reviewed_at=NOW(), decision=$3, updated_at=NOW()
		 WHERE id=$4 AND case_type='refund_request' AND status='pending'`,
		status, adminID, reason, refundID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("refund request not found or already processed")
	}
	return nil
}

// MarkRefundProcessed marks a refund as processed with reference
func (r *AdminRepo) MarkRefundProcessed(ctx context.Context, refundID int, reference string, approvalID int64, adminID int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var actionKey, targetType, targetID, status string
	var requiredApprovals, approvalCount int
	err = tx.QueryRow(ctx, `
		SELECT action_key, target_type, target_id, status, required_approvals, approval_count
		FROM admin_approval_requests WHERE id=$1 FOR UPDATE`, approvalID).Scan(
		&actionKey, &targetType, &targetID, &status, &requiredApprovals, &approvalCount)
	if err != nil {
		return fmt.Errorf("approved refund authorization not found")
	}
	if actionKey != "finance.refund.execute" || targetType != "refund_request" ||
		targetID != strconv.Itoa(refundID) || status != "approved" || approvalCount < requiredApprovals {
		return fmt.Errorf("approval request does not authorize this refund")
	}

	tag, err := tx.Exec(ctx, `
		UPDATE moderation_cases
		SET status='processed',
		    payload=jsonb_set(COALESCE(payload, '{}'::jsonb), '{refund_reference}', to_jsonb($1::text)),
		    resolved_at=NOW(), updated_at=NOW()
		WHERE id=$2 AND case_type='refund_request' AND status='approved'`, reference, refundID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("refund request not found or not approved")
	}
	if _, err := tx.Exec(ctx, `
		UPDATE admin_approval_requests
		SET status='consumed', resolved_at=NOW(),
		    result=jsonb_build_object('outcome','consumed','executed_by', $2,
		                             'refund_id', $3, 'provider_reference', $4)
		WHERE id=$1 AND status='approved'`, approvalID, adminID, refundID, reference); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ── Account Appeals (Role 30) ─────────────────────────────────────────────────

// ListAccountAppeals returns account appeals with pagination and filtering
func (r *AdminRepo) ListAccountAppeals(ctx context.Context, f models.AccountAppealFilter) ([]models.AccountAppeal, int, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 50
	}
	if f.Page < 1 {
		f.Page = 1
	}
	offset := (f.Page - 1) * f.Limit

	var wb strings.Builder
	wb.WriteString("1=1")
	args := []interface{}{}

	if f.Status != "" && f.Status != "all" {
		args = appendCond(&wb, args, " AND a.status=", f.Status)
	}
	if f.AppealType != "" && f.AppealType != "all" {
		args = appendCond(&wb, args, " AND a.payload->>'appeal_type'=", f.AppealType)
	}
	if f.UserID > 0 {
		args = appendCond(&wb, args, " AND a.subject_user_id=", f.UserID)
	}
	whereStr := "a.case_type='account_appeal' AND " + wb.String()

	var total int
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM moderation_cases a WHERE `+whereStr, args...).Scan(&total) //nolint:gosec

	i := len(args) + 1
	args = append(args, f.Limit, offset)
	rows, err := r.db.Query(ctx, //nolint:gosec
		`SELECT a.id::int, COALESCE(a.subject_user_id, 0), COALESCE(a.payload->>'appeal_type',''), a.product_id, a.related_entity_id::int,
		        a.reason, a.evidence_urls, a.status, a.reviewed_by, a.reviewed_at,
		        a.decision, a.action_taken, a.created_at, a.updated_at,
		        u.name AS user_name,
		        COALESCE(rev.name,'') AS reviewer_name,
		        COALESCE(p.title,'') AS product_title
		 FROM moderation_cases a
		 JOIN users u ON u.id = a.subject_user_id
		 LEFT JOIN users rev ON rev.id = a.reviewed_by
		 LEFT JOIN products p ON p.id = a.product_id
		 WHERE `+whereStr+`
		 ORDER BY a.created_at DESC
		 LIMIT $`+strconv.Itoa(i)+` OFFSET $`+strconv.Itoa(i+1),
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var appeals []models.AccountAppeal
	for rows.Next() {
		var ap models.AccountAppeal
		if err := rows.Scan(&ap.ID, &ap.UserID, &ap.AppealType, &ap.RelatedProductID, &ap.RelatedDocumentID,
			&ap.Reason, &ap.EvidenceURLs, &ap.Status, &ap.ReviewedBy, &ap.ReviewedAt,
			&ap.Decision, &ap.ActionTaken, &ap.CreatedAt, &ap.UpdatedAt,
			&ap.UserName, &ap.ReviewerName, &ap.ProductTitle); err != nil {
			return nil, 0, err
		}
		appeals = append(appeals, ap)
	}
	return appeals, total, rows.Err()
}

// ReviewAccountAppeal approves or rejects an account appeal
func (r *AdminRepo) ReviewAccountAppeal(ctx context.Context, appealID, adminID int, approved bool, decision, actionTaken string) error {
	status := "approved"
	if !approved {
		status = "rejected"
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID int
	var appealType string
	var relatedProductID *int
	var currentStatus string
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(subject_user_id, 0), COALESCE(payload->>'appeal_type',''), product_id, status
		FROM moderation_cases
		WHERE id=$1 AND case_type='account_appeal'
		FOR UPDATE
	`, appealID).Scan(&userID, &appealType, &relatedProductID, &currentStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("appeal not found")
		}
		return err
	}
	if currentStatus != "pending" && currentStatus != "under_review" {
		return fmt.Errorf("appeal not found or already reviewed")
	}
	if _, err := tx.Exec(ctx, `
		UPDATE moderation_cases
		SET status=$1, reviewed_by=$2, reviewed_at=NOW(), decision=$3,
		    action_taken=$4, updated_at=NOW()
		WHERE id=$5 AND status IN ('pending', 'under_review')
	`, status, adminID, decision, actionTaken, appealID); err != nil {
		return err
	}

	if approved {
		if appealType == "ban" || appealType == "deactivation" || actionTaken == "unban" || actionTaken == "reinstated" {
			if userID <= 0 {
				return fmt.Errorf("appeal has no associated account")
			}
			userTag, err := tx.Exec(ctx, `UPDATE users SET is_banned=false, is_active=true, deactivation_reason=NULL, updated_at=NOW() WHERE id=$1`, userID)
			if err != nil {
				return fmt.Errorf("reinstate appealed account: %w", err)
			}
			if userTag.RowsAffected() == 0 {
				return fmt.Errorf("appealed account not found")
			}
			if _, err := tx.Exec(ctx, `UPDATE user_capabilities SET status='active' WHERE user_id=$1 AND status IN ('suspended', 'revoked')`, userID); err != nil {
				return fmt.Errorf("restore account capabilities: %w", err)
			}
		}
		if appealType == "listing_rejection" && relatedProductID != nil && *relatedProductID > 0 {
			productTag, err := tx.Exec(ctx, `UPDATE products SET status='approved', rejection_reason=NULL, updated_at=NOW() WHERE id=$1 AND status='rejected'`, *relatedProductID)
			if err != nil {
				return fmt.Errorf("restore appealed listing: %w", err)
			}
			if productTag.RowsAffected() == 0 {
				return fmt.Errorf("rejected listing not found")
			}
		}
	}
	return tx.Commit(ctx)
}

// UpdateAppealStatus changes the status of an appeal (e.g. to under_review)
func (r *AdminRepo) UpdateAppealStatus(ctx context.Context, appealID int, status string) error {
	validStatus := map[string]bool{"pending": true, "under_review": true}
	if !validStatus[status] {
		return fmt.Errorf("invalid status")
	}

	tag, err := r.db.Exec(ctx, //nolint:gosec
		`UPDATE moderation_cases SET status=$1, updated_at=NOW()
		 WHERE id=$2 AND case_type='account_appeal' AND status IN ('pending', 'under_review')`,
		status, appealID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("appeal not found or already decided")
	}
	return nil
}

// CreateVerificationDocument allows a seller to submit an identity/business document
func (r *AdminRepo) CreateVerificationDocument(ctx context.Context, doc *models.SellerVerificationDocument) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO identity_verifications (verification_kind, user_id, provider_code, credential_type, document_type, file_url, file_name, file_size_bytes, status)
		 VALUES ('seller_document', $1, 'manual', $2, $2, $3, $4, $5, 'pending')
		 RETURNING id::int`,
		doc.SellerID, doc.DocumentType, doc.FileURL, doc.FileName, doc.FileSizeBytes,
	).Scan(&id)
	return id, err
}

// ListSellerVerificationDocuments returns all documents uploaded by a specific seller
func (r *AdminRepo) ListSellerVerificationDocuments(ctx context.Context, sellerID int) ([]models.SellerVerificationDocument, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id::int, user_id, COALESCE(document_type, credential_type), COALESCE(file_url,''), COALESCE(file_name,''),
		        COALESCE(file_size_bytes, 0), status::text, reviewed_by, verified_at,
		        COALESCE(reject_reason,''), COALESCE(notes,''), created_at, updated_at
		 FROM identity_verifications
		 WHERE verification_kind = 'seller_document' AND user_id = $1
		 ORDER BY created_at DESC`,
		sellerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []models.SellerVerificationDocument
	for rows.Next() {
		var d models.SellerVerificationDocument
		if err := rows.Scan(
			&d.ID, &d.SellerID, &d.DocumentType, &d.FileURL, &d.FileName,
			&d.FileSizeBytes, &d.Status, &d.ReviewedBy, &d.ReviewedAt,
			&d.RejectReason, &d.Notes, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}

// CreateAbuseReport allows buyers or sellers to report abuse/fraud
func (r *AdminRepo) CreateAbuseReport(ctx context.Context, report *models.AbuseReport) (int, error) {
	priority := report.Priority
	if priority == "" {
		priority = "normal"
	}
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO moderation_cases (case_type, reporter_id, subject_user_id, product_id, reason, description, evidence_urls, priority, payload, status)
		 VALUES ('abuse_report', $1, $2, $3, $4, $5, $6, $7, $8, 'pending')
		 RETURNING id::int`,
		report.ReporterID, report.ReportedUserID, report.ReportedProductID,
		report.Reason, report.Description, report.EvidenceURLs, priority,
		MarshalJSONB(map[string]interface{}{"reporter_role": report.ReporterRole}),
	).Scan(&id)
	return id, err
}

// CreateRefundRequest allows buyers/sellers to submit a refund/dispute request
func (r *AdminRepo) CreateRefundRequest(ctx context.Context, req *models.RefundRequest) (int, error) {
	if req.Amount <= 0 {
		return 0, fmt.Errorf("refund amount must be greater than zero")
	}
	if req.Reason == "" {
		return 0, fmt.Errorf("reason is required")
	}

	// If transaction_id is provided, validate ownership, status, and maximum amount
	if req.TransactionID != nil && *req.TransactionID > 0 {
		var txSellerID int
		var txBuyerPhone string
		var txAmount float64
		var txProductID int
		err := r.db.QueryRow(ctx, `
			SELECT seller_id, buyer_phone, amount, product_id 
			FROM transactions 
			WHERE id = $1 AND tx_scope = 'platform'`, *req.TransactionID).Scan(&txSellerID, &txBuyerPhone, &txAmount, &txProductID)
		if err != nil {
			return 0, fmt.Errorf("transaction not found")
		}

		// Verify authorization against transaction parties
		switch req.RequesterRole {
		case "seller":
			if txSellerID != req.RequesterID {
				return 0, fmt.Errorf("you are not authorized to request a refund for this transaction")
			}
		case "buyer":
			var requesterPhone string
			_ = r.db.QueryRow(ctx, `SELECT phone FROM users WHERE id = $1`, req.RequesterID).Scan(&requesterPhone)
			if requesterPhone == "" || requesterPhone != txBuyerPhone {
				return 0, fmt.Errorf("you are not authorized to request a refund for this transaction")
			}
		}

		if req.Amount > txAmount {
			return 0, fmt.Errorf("refund amount (ETB %.2f) cannot exceed transaction amount (ETB %.2f)", req.Amount, txAmount)
		}

		// Prevent duplicate pending or processed refund requests for the same transaction
		var hasExisting bool
		_ = r.db.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM moderation_cases
				WHERE case_type = 'refund_request' AND transaction_id = $1 AND status IN ('pending', 'approved', 'processed')
			)`, *req.TransactionID).Scan(&hasExisting)
		if hasExisting {
			return 0, fmt.Errorf("a refund request has already been submitted for this transaction")
		}

		if req.ProductID == nil && txProductID > 0 {
			req.ProductID = &txProductID
		}
	}

	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO moderation_cases (case_type, transaction_id, product_id, reporter_id, amount, reason, description, evidence_urls, payload, status)
		 VALUES ('refund_request', $1, $2, $3, $4, $5, $6, $7, $8, 'pending')
		 RETURNING id::int`,
		req.TransactionID, req.ProductID, req.RequesterID,
		req.Amount, req.Reason, req.Description, req.EvidenceURLs,
		MarshalJSONB(map[string]interface{}{"requester_role": req.RequesterRole}),
	).Scan(&id)
	return id, err
}

// CreateAccountAppeal allows a user to appeal an account ban or action
func (r *AdminRepo) CreateAccountAppeal(ctx context.Context, appeal *models.AccountAppeal) (int, error) {
	// Verify user exists in database
	var userExists bool
	_ = r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1)`, appeal.UserID).Scan(&userExists)
	if !userExists {
		return 0, fmt.Errorf("user not found")
	}

	// Prevent duplicate pending appeal spam
	var duplicatePending bool
	_ = r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM moderation_cases WHERE case_type='account_appeal' AND subject_user_id=$1 AND payload->>'appeal_type'=$2 AND status='pending')`,
		appeal.UserID, appeal.AppealType).Scan(&duplicatePending)
	if duplicatePending {
		return 0, fmt.Errorf("an appeal of this type is already pending review")
	}

	var relDocID *int64
	if appeal.RelatedDocumentID != nil {
		v := int64(*appeal.RelatedDocumentID)
		relDocID = &v
	}
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO moderation_cases (case_type, subject_user_id, product_id, related_entity_type, related_entity_id, reason, evidence_urls, payload, status)
		 VALUES ('account_appeal', $1, $2, CASE WHEN $3::bigint IS NOT NULL THEN 'identity_verification' END, $3, $4, $5, $6, 'pending')
		 RETURNING id::int`,
		appeal.UserID, appeal.RelatedProductID, relDocID,
		appeal.Reason, appeal.EvidenceURLs, MarshalJSONB(map[string]interface{}{"appeal_type": appeal.AppealType}),
	).Scan(&id)
	return id, err
}
