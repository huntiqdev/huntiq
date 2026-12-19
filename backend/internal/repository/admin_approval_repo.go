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
)

type AdminApprovalRepo struct{ db *pgxpool.Pool }

func NewAdminApprovalRepo(db *pgxpool.Pool) *AdminApprovalRepo {
	return &AdminApprovalRepo{db: db}
}

func (r *AdminApprovalRepo) ListPolicies(ctx context.Context) ([]models.AdminApprovalPolicy, error) {
	rows, err := r.db.Query(ctx, `
		SELECT action_key, target_type, request_permission, approval_permission, risk_level,
		       required_approvals, version, active
		FROM admin_approval_policies
		ORDER BY action_key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	policies := make([]models.AdminApprovalPolicy, 0)
	for rows.Next() {
		var policy models.AdminApprovalPolicy
		if err := rows.Scan(&policy.ActionKey, &policy.TargetType, &policy.RequestPermission, &policy.ApprovalPermission,
			&policy.RiskLevel, &policy.RequiredApprovals, &policy.Version, &policy.Active); err != nil {
			return nil, err
		}
		policies = append(policies, policy)
	}
	return policies, rows.Err()
}

func (r *AdminApprovalRepo) GetPolicy(ctx context.Context, actionKey string) (models.AdminApprovalPolicy, error) {
	var policy models.AdminApprovalPolicy
	err := r.db.QueryRow(ctx, `
		SELECT action_key, target_type, request_permission, approval_permission, risk_level,
		       required_approvals, version, active
		FROM admin_approval_policies
		WHERE action_key=$1 AND active=TRUE`, actionKey).Scan(
		&policy.ActionKey, &policy.TargetType, &policy.RequestPermission, &policy.ApprovalPermission,
		&policy.RiskLevel, &policy.RequiredApprovals, &policy.Version,
		&policy.Active,
	)
	return policy, err
}

func (r *AdminApprovalRepo) CreateRequest(ctx context.Context, requesterID int, policy models.AdminApprovalPolicy,
	input models.CreateAdminApprovalRequest, correlationID string) (models.AdminApprovalRequest, error) {
	if input.Evidence == nil {
		input.Evidence = []string{}
	}
	evidence, err := json.Marshal(input.Evidence)
	if err != nil {
		return models.AdminApprovalRequest{}, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return models.AdminApprovalRequest{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO admin_approval_requests
			(action_key, policy_version, requester_admin_id, target_type, target_id,
			 reason, evidence, risk_level, request_permission, approval_permission,
			 required_approvals, correlation_id, idempotency_key)
		SELECT p.action_key, p.version, $2, p.target_type, $3, $4, $5::jsonb, p.risk_level,
		       p.request_permission, p.approval_permission, p.required_approvals,
		       $6, NULLIF($7, '')
		FROM admin_approval_policies p
		WHERE p.action_key=$1 AND p.active=TRUE AND p.version=$8
		  AND p.request_permission=$9 AND p.approval_permission=$10
		  AND p.risk_level=$11 AND p.required_approvals=$12
		ON CONFLICT (requester_admin_id, idempotency_key) DO NOTHING
		RETURNING id`, policy.ActionKey, requesterID, input.TargetID,
		input.Reason, evidence, correlationID, input.IdempotencyKey, policy.Version,
		policy.RequestPermission, policy.ApprovalPermission, policy.RiskLevel,
		policy.RequiredApprovals).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		if input.IdempotencyKey == "" {
			return models.AdminApprovalRequest{}, errors.New("approval policy is unavailable")
		}
		var existingAction, existingTargetType, existingTargetID, existingReason string
		err = tx.QueryRow(ctx, `
			SELECT id, action_key, target_type, target_id, reason
			FROM admin_approval_requests
			WHERE requester_admin_id=$1 AND idempotency_key=$2`, requesterID, input.IdempotencyKey).Scan(
			&id, &existingAction, &existingTargetType, &existingTargetID, &existingReason,
		)
		if err != nil {
			return models.AdminApprovalRequest{}, err
		}
		if existingAction != policy.ActionKey || existingTargetType != policy.TargetType ||
			existingTargetID != input.TargetID || existingReason != input.Reason {
			return models.AdminApprovalRequest{}, errors.New("idempotency key was already used for a different request")
		}
	} else if err != nil {
		return models.AdminApprovalRequest{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return models.AdminApprovalRequest{}, err
	}
	return r.GetRequest(ctx, id)
}

func (r *AdminApprovalRepo) ListRequests(ctx context.Context, adminID int, actionKeys []string, status string, limit int) ([]models.AdminApprovalRequest, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := r.db.Query(ctx, `
		SELECT r.id, r.action_key, r.policy_version, r.requester_admin_id,
		       r.target_type, r.target_id, r.reason, r.evidence::text, r.risk_level,
		       r.approval_permission, r.required_approvals, r.approval_count,
		       r.status, r.correlation_id, r.created_at, r.resolved_at,
	       COALESCE((SELECT jsonb_agg(jsonb_build_object(
	           'approver_admin_id', d.approver_admin_id, 'decision', d.decision,
	           'reason', d.reason, 'created_at', d.created_at) ORDER BY d.created_at)
	           FROM admin_approval_decisions d WHERE d.request_id=r.id), '[]'::jsonb)::text
		FROM admin_approval_requests r
		WHERE (r.requester_admin_id=$1 OR r.action_key = ANY($2::text[]))
		  AND ($3='' OR r.status=$3)
		ORDER BY r.created_at DESC, r.id DESC
		LIMIT $4`, adminID, actionKeys, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	requests := make([]models.AdminApprovalRequest, 0)
	for rows.Next() {
		request, err := scanApprovalRequest(rows)
		if err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, rows.Err()
}

func (r *AdminApprovalRepo) GetRequest(ctx context.Context, id int64) (models.AdminApprovalRequest, error) {
	row := r.db.QueryRow(ctx, `
		SELECT r.id, r.action_key, r.policy_version, r.requester_admin_id,
		       r.target_type, r.target_id, r.reason, r.evidence::text, r.risk_level,
		       r.approval_permission, r.required_approvals, r.approval_count,
		       r.status, r.correlation_id, r.created_at, r.resolved_at,
	       COALESCE((SELECT jsonb_agg(jsonb_build_object(
	           'approver_admin_id', d.approver_admin_id, 'decision', d.decision,
	           'reason', d.reason, 'created_at', d.created_at) ORDER BY d.created_at)
	           FROM admin_approval_decisions d WHERE d.request_id=r.id), '[]'::jsonb)::text
		FROM admin_approval_requests r
		WHERE r.id=$1`, id)
	return scanApprovalRequest(row)
}

func (r *AdminApprovalRepo) RecordDecision(ctx context.Context, requestID int64, approverID int, decision, reason string) (models.AdminApprovalRequest, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return models.AdminApprovalRequest{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var requesterID int
	var status string
	var requiredApprovals int
	err = tx.QueryRow(ctx, `
		SELECT requester_admin_id, status, required_approvals
		FROM admin_approval_requests WHERE id=$1 FOR UPDATE`, requestID).Scan(
		&requesterID, &status, &requiredApprovals,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.AdminApprovalRequest{}, errors.New("approval request not found")
	}
	if err != nil {
		return models.AdminApprovalRequest{}, err
	}
	if requesterID == approverID {
		return models.AdminApprovalRequest{}, errors.New("requesters cannot decide their own approval requests")
	}
	if status != "pending" {
		return models.AdminApprovalRequest{}, errors.New("approval request is no longer pending")
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO admin_approval_decisions(request_id, approver_admin_id, decision, reason)
		VALUES ($1, $2, $3, $4)`, requestID, approverID, decision, reason); err != nil {
		if strings.Contains(err.Error(), "admin_approval_decisions_request_id_approver_admin_id_key") {
			return models.AdminApprovalRequest{}, errors.New("administrator has already decided this request")
		}
		return models.AdminApprovalRequest{}, err
	}

	if decision == "reject" {
		_, err = tx.Exec(ctx, `
			UPDATE admin_approval_requests SET status='rejected', resolved_at=NOW(),
				result=jsonb_build_object('outcome', 'rejected') WHERE id=$1`, requestID)
	} else {
		_, err = tx.Exec(ctx, `
			UPDATE admin_approval_requests
			SET approval_count=(SELECT COUNT(*) FROM admin_approval_decisions
				WHERE request_id=$1 AND decision='approve'),
				status=CASE WHEN (SELECT COUNT(*) FROM admin_approval_decisions
					WHERE request_id=$1 AND decision='approve') >= $2 THEN 'approved' ELSE 'pending' END,
				resolved_at=CASE WHEN (SELECT COUNT(*) FROM admin_approval_decisions
					WHERE request_id=$1 AND decision='approve') >= $2 THEN NOW() ELSE NULL END,
				result=CASE WHEN (SELECT COUNT(*) FROM admin_approval_decisions
					WHERE request_id=$1 AND decision='approve') >= $2
					THEN jsonb_build_object('outcome', 'approved') ELSE '{}'::jsonb END
			WHERE id=$1`, requestID, requiredApprovals)
	}
	if err != nil {
		return models.AdminApprovalRequest{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return models.AdminApprovalRequest{}, err
	}
	return r.GetRequest(ctx, requestID)
}

type approvalRequestScanner interface {
	Scan(dest ...any) error
}

func scanApprovalRequest(row approvalRequestScanner) (models.AdminApprovalRequest, error) {
	var request models.AdminApprovalRequest
	var evidenceJSON, decisionsJSON string
	err := row.Scan(&request.ID, &request.ActionKey, &request.PolicyVersion,
		&request.RequesterAdminID, &request.TargetType, &request.TargetID, &request.Reason,
		&evidenceJSON, &request.RiskLevel, &request.ApprovalPermission,
		&request.RequiredApprovals, &request.ApprovalCount, &request.Status,
		&request.CorrelationID, &request.CreatedAt, &request.ResolvedAt, &decisionsJSON)
	if err != nil {
		return models.AdminApprovalRequest{}, err
	}
	if err := json.Unmarshal([]byte(evidenceJSON), &request.Evidence); err != nil {
		return models.AdminApprovalRequest{}, fmt.Errorf("decode approval evidence: %w", err)
	}
	if err := json.Unmarshal([]byte(decisionsJSON), &request.Decisions); err != nil {
		return models.AdminApprovalRequest{}, fmt.Errorf("decode approval decisions: %w", err)
	}
	return request, nil
}
