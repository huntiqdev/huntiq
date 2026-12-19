package models

import "time"

type AdminApprovalPolicy struct {
	ActionKey          string `json:"action_key"`
	TargetType         string `json:"target_type"`
	RequestPermission  string `json:"request_permission"`
	ApprovalPermission string `json:"approval_permission"`
	RiskLevel          string `json:"risk_level"`
	RequiredApprovals  int    `json:"required_approvals"`
	Version            int    `json:"policy_version"`
	Active             bool   `json:"active"`
	CanRequest         bool   `json:"can_request"`
	CanApprove         bool   `json:"can_approve"`
}

type AdminApprovalRequest struct {
	ID                 int64          `json:"id"`
	ActionKey          string         `json:"action_key"`
	PolicyVersion      int            `json:"policy_version"`
	RequesterAdminID   int            `json:"requester_admin_id"`
	TargetType         string         `json:"target_type"`
	TargetID           string         `json:"target_id"`
	Reason             string         `json:"reason"`
	Evidence           []string       `json:"evidence"`
	RiskLevel          string         `json:"risk_level"`
	ApprovalPermission string         `json:"approval_permission"`
	RequiredApprovals  int            `json:"required_approvals"`
	ApprovalCount      int            `json:"approval_count"`
	Status             string         `json:"status"`
	CorrelationID      string         `json:"correlation_id"`
	CreatedAt          time.Time      `json:"created_at"`
	ResolvedAt         *time.Time     `json:"resolved_at,omitempty"`
	Decisions          []ApprovalVote `json:"decisions,omitempty"`
}

type ApprovalVote struct {
	ApproverAdminID int       `json:"approver_admin_id"`
	Decision        string    `json:"decision"`
	Reason          string    `json:"reason"`
	CreatedAt       time.Time `json:"created_at"`
}

type CreateAdminApprovalRequest struct {
	ActionKey      string   `json:"action_key"`
	TargetID       string   `json:"target_id"`
	Reason         string   `json:"reason"`
	Evidence       []string `json:"evidence"`
	IdempotencyKey string   `json:"idempotency_key"`
}
