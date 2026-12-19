package service

import (
	"context"
	"errors"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
)

type ContactPrivacyService struct {
	repo *repository.ContactPrivacyRepo
}

func NewContactPrivacyService(repo *repository.ContactPrivacyRepo) *ContactPrivacyService {
	return &ContactPrivacyService{repo: repo}
}

func (s *ContactPrivacyService) GetPreferences(ctx context.Context, userID int) (*models.ContactPreferences, error) {
	return s.repo.GetPreferences(ctx, userID)
}

func (s *ContactPrivacyService) SetPreferences(ctx context.Context, userID int, prefs models.ContactPreferences, ip string) error {
	switch prefs.PhoneVisibility {
	case "private", "approval", "public":
	default:
		return errors.New("phone_visibility must be private, approval, or public")
	}
	return s.repo.SetPreferences(ctx, userID, prefs, ip)
}

func (s *ContactPrivacyService) RequestPhone(ctx context.Context, ownerID, requesterID int, productID *int, ip string) (*models.ContactRequest, error) {
	return s.repo.CreatePhoneRequest(ctx, ownerID, requesterID, productID, ip)
}

func (s *ContactPrivacyService) Incoming(ctx context.Context, ownerID, limit int) ([]models.ContactRequest, error) {
	return s.repo.ListIncoming(ctx, ownerID, limit)
}

func (s *ContactPrivacyService) Mine(ctx context.Context, requesterID, limit int) ([]models.ContactRequest, error) {
	return s.repo.ListMine(ctx, requesterID, limit)
}

func (s *ContactPrivacyService) Resolve(ctx context.Context, ownerID int, requestID int64, decision, ip string) error {
	return s.repo.ResolveRequest(ctx, ownerID, requestID, decision, ip)
}

func (s *ContactPrivacyService) PhoneForRequest(ctx context.Context, requesterID int, requestID int64, ip string) (string, error) {
	return s.repo.PhoneForRequest(ctx, requesterID, requestID, ip)
}
