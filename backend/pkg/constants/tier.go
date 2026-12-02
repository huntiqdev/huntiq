package constants

// Tier names
const (
	TierNormal  = "normal"
	TierGold    = "gold"
	TierPremium = "premium"
	TierUltra   = "ultra"
)

// TierRank defines the strict progressive membership hierarchy (0 = lowest, 3 = highest).
var TierRank = map[string]int{
	TierNormal:  0,
	TierGold:    1,
	TierPremium: 2,
	TierUltra:   3,
}

// ValidTiers is a list of all valid membership tiers in ascending order.
var ValidTiers = []string{TierNormal, TierGold, TierPremium, TierUltra}

// ProgressiveOrder lists tiers strictly sequentially for NORMAL -> GOLD -> PREMIUM -> ULTRA.
var ProgressiveOrder = []string{TierNormal, TierGold, TierPremium, TierUltra}

// IsTierValid checks if a tier string is valid.
func IsTierValid(tier string) bool {
	_, exists := TierRank[tier]
	return exists
}

// MeetsRequiredTier checks if userTier meets or exceeds requiredTier.
func MeetsRequiredTier(userTier, requiredTier string) bool {
	if requiredTier == "" || requiredTier == TierNormal {
		return true
	}
	userRank, okUser := TierRank[userTier]
	reqRank, okReq := TierRank[requiredTier]
	if !okUser || !okReq {
		return false
	}
	return userRank >= reqRank
}

// NextProgressiveTier returns the sole allowed next tier in NORMAL -> GOLD -> PREMIUM -> ULTRA.
func NextProgressiveTier(currentTier string) (string, bool) {
	switch currentTier {
	case "", TierNormal:
		return TierGold, true
	case TierGold:
		return TierPremium, true
	case TierPremium:
		return TierUltra, true
	default:
		return "", false
	}
}

// IsValidProgressiveTransition strictly enforces NORMAL -> GOLD -> PREMIUM -> ULTRA with no skipping.
func IsValidProgressiveTransition(currentTier, targetTier string) bool {
	next, ok := NextProgressiveTier(currentTier)
	return ok && next == targetTier
}

// CanUpgradeTo checks if a user can strictly step up to targetTier without skipping tiers.
func CanUpgradeTo(currentTier, targetTier string) bool {
	return IsValidProgressiveTransition(currentTier, targetTier)
}
