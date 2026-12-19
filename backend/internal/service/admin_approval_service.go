package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
)

var ErrApprovalPermissionDenied = errors.New("required approval permission is not granted")

type AdminApprovalService struct {
	repo            *repository.AdminApprovalRepo
	permissionCheck func(context.Context, int, string) (bool, error)
}

func NewAdminApprovalService(repo *repository.AdminApprovalRepo,
	permissionCheck func(context.Context, int, string) (bool, error)) *AdminApprovalService {
	return &AdminApprovalService{repo: repo, permissionCheck: permissionCheck}
}

func (s *AdminApprovalService) Create(ctx context.Context, requesterID int, input models.CreateAdminApprovalRequest) (models.AdminApprovalRequest, error) {
	input.ActionKey = strings.TrimSpace(input.ActionKey)
	input.TargetID = strings.TrimSpace(input.TargetID)
	input.Reason = strings.TrimSpace(input.Reason)
	input.IdempotencyKey = strings.TrimSpace(input.IdempotencyKey)
	if input.ActionKey == "" || len(input.TargetID) == 0 || len(input.TargetID) > 160 ||
		len(input.Reason) < 5 || len(input.Reason) > 2000 {
		return models.AdminApprovalRequest{}, errors.New("action, target, and a 5 to 2000 character reason are required")
	}
	if len(input.IdempotencyKey) < 8 || len(input.IdempotencyKey) > 100 {
		return models.AdminApprovalRequest{}, errors.New("idempotency_key must contain 8 to 100 characters")
	}
	if len(input.Evidence) > 10 {
		return models.AdminApprovalRequest{}, errors.New("no more than 10 evidence references are allowed")
	}
	for _, reference := range input.Evidence {
		if strings.TrimSpace(reference) == "" || len(reference) > 500 {
			return models.AdminApprovalRequest{}, errors.New("evidence references must contain 1 to 500 characters")
		}
	}

	policy, err := s.repo.GetPolicy(ctx, input.ActionKey)
	if err != nil {
		return models.AdminApprovalRequest{}, errors.New("approval action is not available")
	}
	allowed, err := s.hasPermission(ctx, requesterID, policy.RequestPermission)
	if err != nil {
		return models.AdminApprovalRequest{}, err
	}
	if !allowed {
		return models.AdminApprovalRequest{}, ErrApprovalPermissionDenied
	}
	correlationID, err := newApprovalCorrelationID()
	if err != nil {
		return models.AdminApprovalRequest{}, fmt.Errorf("create approval correlation id: %w", err)
	}
	return s.repo.CreateRequest(ctx, requesterID, policy, input, correlationID)
}

func (s *AdminApprovalService) List(ctx context.Context, adminID int, status string, limit int) ([]models.AdminApprovalRequest, error) {
	if status != "" && status != "pending" && status != "approved" && status != "rejected" && status != "cancelled" && status != "consumed" {
		return nil, errors.New("invalid approval status")
	}
	policies, err := s.repo.ListPolicies(ctx)
	if err != nil {
		return nil, err
	}
	visibleActions := make([]string, 0, len(policies))
	for _, policy := range policies {
		canApprove, err := s.hasPermission(ctx, adminID, policy.ApprovalPermission)
		if err != nil {
			return nil, err
		}
		// Request permission permits submitting a case, not browsing other
		// requesters' evidence. Requesters always see their own records below.
		if canApprove {
			visibleActions = append(visibleActions, policy.ActionKey)
		}
	}
	return s.repo.ListRequests(ctx, adminID, visibleActions, status, limit)
}

func (s *AdminApprovalService) Policies(ctx context.Context, adminID int) ([]models.AdminApprovalPolicy, error) {
	policies, err := s.repo.ListPolicies(ctx)
	if err != nil {
		return nil, err
	}
	available := make([]models.AdminApprovalPolicy, 0, len(policies))
	for _, policy := range policies {
		if !policy.Active {
			continue
		}
		policy.CanRequest, err = s.hasPermission(ctx, adminID, policy.RequestPermission)
		if err != nil {
			return nil, err
		}
		policy.CanApprove, err = s.hasPermission(ctx, adminID, policy.ApprovalPermission)
		if err != nil {
			return nil, err
		}
		if policy.CanRequest || policy.CanApprove {
			available = append(available, policy)
		}
	}
	return available, nil
}

func (s *AdminApprovalService) Decide(ctx context.Context, requestID int64, approverID int, decision, reason string) (models.AdminApprovalRequest, error) {
	decision = strings.TrimSpace(decision)
	reason = strings.TrimSpace(reason)
	if decision != "approve" && decision != "reject" {
		return models.AdminApprovalRequest{}, errors.New("decision must be approve or reject")
	}
	if len(reason) < 5 || len(reason) > 2000 {
		return models.AdminApprovalRequest{}, errors.New("decision reason must contain 5 to 2000 characters")
	}
	request, err := s.repo.GetRequest(ctx, requestID)
	if err != nil {
		return models.AdminApprovalRequest{}, err
	}
	allowed, err := s.hasPermission(ctx, approverID, request.ApprovalPermission)
	if err != nil {
		return models.AdminApprovalRequest{}, err
	}
	if !allowed {
		return models.AdminApprovalRequest{}, ErrApprovalPermissionDenied
	}
	return s.repo.RecordDecision(ctx, requestID, approverID, decision, reason)
}

func (s *AdminApprovalService) hasPermission(ctx context.Context, adminID int, permission string) (bool, error) {
	if s.permissionCheck == nil {
		return false, errors.New("approval permission authority unavailable")
	}
	return s.permissionCheck(ctx, adminID, permission)
}

func newApprovalCorrelationID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}
