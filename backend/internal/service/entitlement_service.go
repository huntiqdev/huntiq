package service

import (
	"context"
	"sync"
	"time"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/pkg/constants"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
)

type cachedEntitlementMap struct {
	plans        []models.MembershipPlan
	byTier       map[string][]models.MembershipEntitlement
	loadedAt     time.Time
}

type EntitlementService struct {
	repo  *repository.EntitlementRepo
	mu    sync.RWMutex
	cache *cachedEntitlementMap
	ttl   time.Duration
}

func NewEntitlementService(repo *repository.EntitlementRepo) *EntitlementService {
	return &EntitlementService{
		repo: repo,
		ttl:  20 * time.Second,
	}
}

func (s *EntitlementService) InvalidateCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache = nil
}

func (s *EntitlementService) loadCache(ctx context.Context) (*cachedEntitlementMap, error) {
	s.mu.RLock()
	if s.cache != nil && time.Since(s.cache.loadedAt) < s.ttl {
		c := s.cache
		s.mu.RUnlock()
		return c, nil
	}
	s.mu.RUnlock()

	plans, err := s.repo.ListPlans(ctx, false)
	if err != nil {
		return nil, err
	}
	allEnts, err := s.repo.ListEntitlements(ctx, "")
	if err != nil {
		return nil, err
	}

	byTier := make(map[string][]models.MembershipEntitlement)
	for _, e := range allEnts {
		byTier[e.TierCode] = append(byTier[e.TierCode], e)
	}

	c := &cachedEntitlementMap{
		plans:    plans,
		byTier:   byTier,
		loadedAt: time.Now(),
	}
	s.mu.Lock()
	s.cache = c
	s.mu.Unlock()
	return c, nil
}

type PlanWithEntitlements struct {
	Plan         models.MembershipPlan  `json:"plan"`
	Entitlements map[string]interface{} `json:"entitlements"`
}

func (s *EntitlementService) GetPlansCatalog(ctx context.Context) ([]PlanWithEntitlements, error) {
	c, err := s.loadCache(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PlanWithEntitlements, 0, len(c.plans))
	for _, p := range c.plans {
		if !p.IsActive {
			continue
		}
		m := make(map[string]interface{})
		for _, e := range c.byTier[p.TierCode] {
			switch {
			case e.BoolValue != nil:
				m[e.FeatureKey] = *e.BoolValue
			case e.IntValue != nil:
				m[e.FeatureKey] = *e.IntValue
			case e.NumericValue != nil:
				m[e.FeatureKey] = *e.NumericValue
			case e.TextValue != nil:
				m[e.FeatureKey] = *e.TextValue
			}
		}
		out = append(out, PlanWithEntitlements{
			Plan:         p,
			Entitlements: m,
		})
	}
	return out, nil
}

func (s *EntitlementService) GetTierEntitlements(ctx context.Context, tier string) (map[string]int, map[string]float64, map[string]bool, map[string]interface{}, error) {
	c, err := s.loadCache(ctx)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	limits := map[string]int{}
	rates := map[string]float64{}
	features := map[string]bool{}
	raw := map[string]interface{}{}

	for _, e := range c.byTier[tier] {
		if e.BoolValue != nil {
			features[e.FeatureKey] = *e.BoolValue
			raw[e.FeatureKey] = *e.BoolValue
		}
		if e.IntValue != nil {
			limits[e.FeatureKey] = *e.IntValue
			raw[e.FeatureKey] = *e.IntValue
		}
		if e.NumericValue != nil {
			rates[e.FeatureKey] = *e.NumericValue
			raw[e.FeatureKey] = *e.NumericValue
		}
		if e.TextValue != nil {
			raw[e.FeatureKey] = *e.TextValue
		}
	}
	return limits, rates, features, raw, nil
}

func (s *EntitlementService) GetUserEntitlements(ctx context.Context, userID int) (*models.AccountEntitlements, error) {
	snap, err := s.repo.GetUserSnapshot(ctx, userID)
	if err != nil {
		return nil, err
	}
	limits, rates, features, raw, err := s.GetTierEntitlements(ctx, snap.MembershipTier)
	if err != nil {
		return nil, err
	}
	var nextPtr *string
	if next, ok := constants.NextProgressiveTier(snap.MembershipTier); ok {
		n := next
		nextPtr = &n
	}
	return &models.AccountEntitlements{
		UserID:                     snap.UserID,
		MembershipTier:             snap.MembershipTier,
		TierRank:                   constants.TierRank[snap.MembershipTier],
		NextProgressiveTier:        nextPtr,
		DisplayName:                snap.DisplayName,
		LegalName:                  snap.LegalName,
		LegalNameVerifiedAt:        snap.LegalNameVerifiedAt,
		IdentityVerificationStatus: snap.IdentityVerificationStatus,
		ShowMembershipBadge:        snap.ShowMembershipBadge,
		Capabilities:               snap.Capabilities,
		Limits:                     limits,
		Rates:                      rates,
		Features:                   features,
		RawEntitlements:            raw,
	}, nil
}

func (s *EntitlementService) HasFeature(ctx context.Context, userID int, featureKey string) (bool, string, error) {
	ent, err := s.GetUserEntitlements(ctx, userID)
	if err != nil {
		return false, "normal", err
	}
	return ent.Features[featureKey], ent.MembershipTier, nil
}

func (s *EntitlementService) RequireFeature(ctx context.Context, userID int, featureKey, minTierLabel string) error {
	allowed, _, err := s.HasFeature(ctx, userID, featureKey)
	if err != nil {
		return err
	}
	if !allowed {
		return apperrors.EntitlementDenied(featureKey, minTierLabel)
	}
	return nil
}

func (s *EntitlementService) GetIntLimitForTier(ctx context.Context, tier, key string, fallback int) int {
	limits, _, _, _, err := s.GetTierEntitlements(ctx, tier)
	if err != nil {
		return fallback
	}
	if v, ok := limits[key]; ok {
		return v
	}
	return fallback
}

func (s *EntitlementService) GetRateForTier(ctx context.Context, tier, key string, fallback float64) float64 {
	_, rates, _, _, err := s.GetTierEntitlements(ctx, tier)
	if err != nil {
		return fallback
	}
	if v, ok := rates[key]; ok {
		return v
	}
	return fallback
}

func (s *EntitlementService) GetPlanPricingETB(ctx context.Context, targetTier string) (float64, error) {
	p, err := s.repo.GetPlan(ctx, targetTier)
	if err != nil {
		return 0, err
	}
	return p.MonthlyPriceETB, nil
}
