package models

import (
	"testing"
	"time"
)

func TestAdminScopeRequiresAnExplicitGrant(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		scope AdminScope
		want  bool
	}{
		{
			name:  "unassigned national default is denied",
			scope: AdminScope{AdminID: 1, AdminRole: RoleOperationsAdmin, ScopeType: "national", ScopeRegion: "ALL"},
		},
		{
			name:  "bootstrapped platform owner has national grant",
			scope: AdminScope{AdminID: 1, AdminRole: RolePlatformOwner, ScopeType: "national", ScopeRegion: "ALL"},
			want:  true,
		},
		{
			name:  "explicit regional assignment is usable",
			scope: AdminScope{AdminID: 2, AdminRole: RoleOperationsAdmin, ScopeType: "regional", ScopeRegion: "Oromia", AssignedAt: timePtr(now.Add(-time.Hour))},
			want:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.scope.HasGrant(now); got != tt.want {
				t.Fatalf("HasGrant() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAdminScopeRegionalAndNationalAuthorization(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	assignedAt := now.Add(-time.Hour)
	regional := AdminScope{
		AdminID: 1, AdminRole: RoleOperationsAdmin, ScopeType: "regional", ScopeRegion: "Oromia", AssignedAt: &assignedAt,
	}
	if !regional.AllowsRegion("oromiya", now) {
		t.Fatal("regional scope should accept an alias for its assigned region")
	}
	if regional.AllowsRegion("Amhara", now) {
		t.Fatal("regional scope must deny a different region")
	}
	if regional.AllowsRegion("", now) {
		t.Fatal("regional scope must deny an unresolved region")
	}

	national := AdminScope{AdminID: 2, AdminRole: RoleOperationsAdmin, ScopeType: "national", ScopeRegion: "ALL", AssignedAt: &assignedAt}
	if !national.AllowsRegion("Amhara", now) {
		t.Fatal("explicit national scope should allow any region")
	}
	wrongNationalRegion := national
	wrongNationalRegion.ScopeRegion = "Oromia"
	if wrongNationalRegion.IsNational(now) || wrongNationalRegion.AllowsRegion("Amhara", now) {
		t.Fatal("national scope with a contradictory region value must fail closed")
	}
}

func TestModernEthiopianRegionsRemainDistinct(t *testing.T) {
	if got := NormalizeRegionName("South West Ethiopia Peoples"); got != "South West Ethiopia Peoples" {
		t.Fatalf("South West Ethiopia normalized to %q", got)
	}
	if got := NormalizeRegionName("Southern Nations"); got != "Southern Nations" {
		t.Fatalf("Southern Nations normalized to %q", got)
	}
	if NormalizeRegionName("South West Ethiopia Peoples") == NormalizeRegionName("Southern Nations") {
		t.Fatal("separate region assignments must not resolve to the same jurisdiction")
	}
}

func TestAdminScopeSupportsSingleAndMultipleLocationAssignments(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	assignedAt := now.Add(-time.Hour)
	scope := AdminScope{
		AdminID: 1, AdminRole: RoleOperationsAdmin, ScopeType: "regional", ScopeRegion: "ALL",
		LocationIDs: []int{38, 52}, AssignedAt: &assignedAt,
	}
	if !scope.AllowsLocation(38, nil, "Oromia", now) {
		t.Fatal("single assigned location should be authorized")
	}
	if !scope.AllowsLocation(901, []int{52, 9}, "Amhara", now) {
		t.Fatal("descendant of a second assigned location should be authorized")
	}
	if scope.AllowsLocation(77, []int{8}, "Oromia", now) {
		t.Fatal("explicit location assignments must deny unrelated locations even in the same region")
	}
	if scope.AllowsRegion("Oromia", now) {
		t.Fatal("city assignments must not imply access to the whole region")
	}
}

func TestAdminScopeExpiryAndRevocationDenyAccess(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	assignedAt := now.Add(-2 * time.Hour)
	expiredAt := now.Add(-time.Minute)
	revokedAt := now.Add(-time.Minute)
	base := AdminScope{
		AdminID: 1, AdminRole: RoleOperationsAdmin, ScopeType: "regional", ScopeRegion: "Oromia", AssignedAt: &assignedAt,
	}
	tests := []struct {
		name  string
		scope AdminScope
	}{
		{name: "expired", scope: AdminScope{AdminID: 1, AdminRole: base.AdminRole, ScopeType: base.ScopeType, ScopeRegion: base.ScopeRegion, AssignedAt: &assignedAt, ValidUntil: &expiredAt}},
		{name: "revoked", scope: AdminScope{AdminID: 1, AdminRole: base.AdminRole, ScopeType: base.ScopeType, ScopeRegion: base.ScopeRegion, AssignedAt: &assignedAt, RevokedAt: &revokedAt}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.scope.HasGrant(now) || tt.scope.AllowsRegion("Oromia", now) {
				t.Fatal("expired or revoked assignment must deny access")
			}
		})
	}
}

func timePtr(value time.Time) *time.Time { return &value }
