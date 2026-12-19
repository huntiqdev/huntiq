package models

import (
	"strings"
	"time"
)

// AdminScope is the authoritative geographic jurisdiction of an administrator,
// resolved from the authenticated users row (int identity). It is the single
// scope model for backend authorization — there is no parallel UUID hierarchy.
type AdminScope struct {
	AdminID       int        `json:"admin_id"`
	AdminRole     string     `json:"admin_role,omitempty"`
	ScopeType     string     `json:"scope_type"` // 'national' | 'regional'
	ScopeRegion   string     `json:"scope_region"`
	LocationIDs   []int      `json:"location_ids,omitempty"`
	AssignedAt    *time.Time `json:"assigned_at,omitempty"`
	AssignedBy    *int       `json:"assigned_by,omitempty"`
	ParentAdminID *int       `json:"parent_admin_id,omitempty"`
	ValidUntil    *time.Time `json:"scope_valid_until,omitempty"`
	RevokedAt     *time.Time `json:"scope_revoked_at,omitempty"`
}

// AdminLocationAssignment is a durable city/location grant. Revoked and
// expired rows remain available for audit and are never considered active.
type AdminLocationAssignment struct {
	ID         int64      `json:"id"`
	AdminID    int        `json:"admin_id"`
	LocationID int        `json:"location_id"`
	GrantedBy  *int       `json:"granted_by,omitempty"`
	ValidFrom  time.Time  `json:"valid_from"`
	ValidUntil *time.Time `json:"valid_until,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	RevokedBy  *int       `json:"revoked_by,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// CanonicalScopeRegions mirrors the users.scope_region CHECK constraint values.
var CanonicalScopeRegions = []string{
	"ALL",
	"Addis Ababa", "Dire Dawa", "Oromia", "Amhara", "Tigray", "Somali",
	"Afar", "Benishangul-Gumuz", "Southern Nations", "Gambela", "Harari",
	"Sidama", "South West Ethiopia Peoples", "Central Ethiopia", "South Ethiopia",
}

// regionAliases maps canonical scope regions to accepted spelling variants
// (location names and slugs normalize onto these).
var regionAliases = map[string][]string{
	"Addis Ababa":       {"addis ababa", "addis-ababa", "addisababa"},
	"Dire Dawa":         {"dire dawa", "dire-dawa", "diredawa"},
	"Oromia":            {"oromia", "oromiya", "oromiyaa"},
	"Amhara":            {"amhara"},
	"Tigray":            {"tigray", "tigrigna"},
	"Somali":            {"somali", "somali region", "soomaale"},
	"Afar":              {"afar"},
	"Benishangul-Gumuz": {"benishangul-gumuz", "benishangul gumuz", "benishangul", "bns", "bsg"},
	"Southern Nations": {"southern nations", "snnpr", "southern nations nationalities and peoples region",
		"southern nations, nationalities, and peoples' region"},
	"South West Ethiopia Peoples": {"south west ethiopia peoples", "south west ethiopia peoples region", "swepr"},
	"Central Ethiopia":            {"central ethiopia", "central ethiopia region", "cepr"},
	"South Ethiopia":              {"south ethiopia", "south ethiopia region", "ser"},
	"Gambela":                     {"gambela", "gambella"},
	"Harari":                      {"harari", "harrari"},
	"Sidama":                      {"sidama"},
}

// regionAliasIndex maps normalized alias variants (and normalized canonical
// names) back to the canonical CHECK-constraint spelling.
var regionAliasIndex = func() map[string]string {
	idx := map[string]string{}
	for _, canonical := range CanonicalScopeRegions {
		idx[normalizeRegionKey(canonical)] = canonical
	}
	for canonical, variants := range regionAliases {
		for _, v := range variants {
			idx[normalizeRegionKey(v)] = canonical
		}
	}
	return idx
}()

// normalizeRegionKey reduces any region spelling to a comparable key.
func normalizeRegionKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// NormalizeRegionName maps any accepted spelling variant onto the canonical
// users.scope_region vocabulary. Unknown values are returned trimmed as-is so
// callers can detect and reject them via IsCanonicalRegion.
func NormalizeRegionName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if c, ok := regionAliasIndex[normalizeRegionKey(s)]; ok {
		return c
	}
	for _, canonical := range CanonicalScopeRegions {
		if strings.EqualFold(canonical, s) {
			return canonical
		}
	}
	return s
}

// IsCanonicalRegion reports whether s (after normalization) is a valid scope
// region, optionally including the national sentinel "ALL".
func IsCanonicalRegion(s string, includeALL bool) bool {
	c := NormalizeRegionName(s)
	for _, canonical := range CanonicalScopeRegions {
		if canonical == c {
			if canonical == "ALL" {
				return includeALL
			}
			return true
		}
	}
	return false
}

// RegionMatchSets returns (nameVariants, slugVariants) accepted by SQL scope
// filters for the given scope region. Both arrays are safe to pass as text[].
func RegionMatchSets(region string) (names []string, slugs []string) {
	canonical := NormalizeRegionName(region)
	if canonical == "" || canonical == "ALL" {
		return nil, nil
	}
	variants := append([]string{canonical}, regionAliases[canonical]...)
	seen := map[string]bool{}
	for _, v := range variants {
		key := normalizeRegionKey(v)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		names = append(names, v)
		slugs = append(slugs, strings.ToLower(strings.ReplaceAll(v, " ", "-")))
		if i := strings.Index(v, "-"); i > 0 { // "benishangul-gumuz" alias families
			slugs = append(slugs, strings.ToLower(strings.ReplaceAll(v, "-", " ")))
		}
	}
	return names, slugs
}

// Valid reports whether the scope grant is currently usable: not revoked and
// not past its temporary validity window. National scope with no expiry is
// always valid.
func (s AdminScope) Valid(now time.Time) bool {
	if s.RevokedAt != nil && !now.Before(*s.RevokedAt) {
		return false
	}
	if s.ValidUntil != nil && !now.Before(*s.ValidUntil) {
		return false
	}
	return true
}

// RequiresFiltering reports whether data queries must be region-scoped.
// Anything that is not an explicitly valid national scope is filtered
// (fail-closed for unknown/empty/invalid scope types).
func (s AdminScope) RequiresFiltering(now time.Time) bool {
	return !s.IsNational(now)
}

// IsNational reports whether this is a currently valid, unrevoked national grant.
func (s AdminScope) IsNational(now time.Time) bool {
	return s.ScopeType == "national" && s.ScopeRegion == "ALL" && s.Valid(now) && s.HasExplicitAssignment()
}

func (s AdminScope) HasExplicitAssignment() bool {
	return s.AssignedAt != nil || s.AdminRole == RolePlatformOwner || s.AdminRole == LegacyRoleSuper
}

// HasGrant reports whether the resolved scope contains at least one usable
// jurisdiction. An empty regional assignment is an authorization denial.
func (s AdminScope) HasGrant(now time.Time) bool {
	if !s.Valid(now) {
		return false
	}
	if !s.HasExplicitAssignment() {
		return false
	}
	if s.ScopeType == "national" {
		return s.ScopeRegion == "ALL"
	}
	if s.ScopeType != "regional" {
		return false
	}
	if len(s.LocationIDs) > 0 {
		return true
	}
	return s.ScopeRegion != "" && NormalizeRegionName(s.ScopeRegion) != "ALL" && IsCanonicalRegion(s.ScopeRegion, false)
}

// AllowsRegion is the authoritative geographic authorization decision.
// target is the resource's canonical/derived region ("" when unresolvable).
func (s AdminScope) AllowsRegion(target string, now time.Time) bool {
	if !s.Valid(now) || !s.HasExplicitAssignment() {
		return false
	}
	switch s.ScopeType {
	case "national":
		return s.ScopeRegion == "ALL"
	case "regional":
		if len(s.LocationIDs) > 0 {
			return false // explicit location grants take precedence over legacy region scope
		}
		if s.ScopeRegion == "" || s.ScopeRegion == "ALL" {
			// A regional grant must name exactly one region; ALL is reserved
			// for national scope.
			return false
		}
		if target == "" {
			return false // unknown region is never authorized regionally
		}
		return NormalizeRegionName(s.ScopeRegion) == NormalizeRegionName(target)
	default:
		return false
	}
}

// AllowsLocation authorizes a location node when the caller supplies its
// ancestry (including the node itself). Explicit city/location grants take
// precedence over the legacy single-region assignment.
func (s AdminScope) AllowsLocation(targetID int, ancestorIDs []int, targetRegion string, now time.Time) bool {
	if !s.Valid(now) || !s.HasExplicitAssignment() {
		return false
	}
	if s.ScopeType == "national" {
		return s.ScopeRegion == "ALL"
	}
	if s.ScopeType != "regional" {
		return false
	}
	if len(s.LocationIDs) > 0 {
		for _, assignedID := range s.LocationIDs {
			if assignedID == targetID {
				return true
			}
			for _, ancestorID := range ancestorIDs {
				if assignedID == ancestorID {
					return true
				}
			}
		}
		return false
	}
	return s.AllowsRegion(targetRegion, now)
}
