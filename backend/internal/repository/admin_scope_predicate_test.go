package repository

import (
	"strings"
	"testing"
	"time"

	"github.com/your-org/used-tools-marketplace/internal/models"
)

func TestProductScopePredicateUsesOnlyExplicitLocationAssignments(t *testing.T) {
	now := time.Now()
	scope := models.AdminScope{
		AdminID: 41, AdminRole: models.RoleOperationsAdmin, ScopeType: "regional",
		ScopeRegion: "Oromia", LocationIDs: []int{8, 13}, AssignedAt: &now,
	}
	predicate, args := productScopePredicate(scope, "p", 1)
	if !strings.Contains(predicate, "assignment.location_id IN") {
		t.Fatalf("city scope predicate lacks hierarchy assignment check: %s", predicate)
	}
	if strings.Contains(predicate, "ancestor.location_type='region'") {
		t.Fatalf("city scope unexpectedly includes a whole-region fallback: %s", predicate)
	}
	if len(args) != 1 || args[0] != scope.AdminID {
		t.Fatalf("city scope query args = %#v, want only admin id %d", args, scope.AdminID)
	}
}

func TestProductScopePredicateForRegionBindsLiveScope(t *testing.T) {
	now := time.Now()
	scope := models.AdminScope{
		AdminID: 41, AdminRole: models.RoleOperationsAdmin, ScopeType: "regional",
		ScopeRegion: "Oromia", AssignedAt: &now,
	}
	predicate, args := productScopePredicate(scope, "p", 2)
	if !strings.Contains(predicate, "admin_scope.scope_region=$3") || !strings.Contains(predicate, "get_location_ancestors(p.location_hierarchy_id)") {
		t.Fatalf("regional predicate does not bind the live region and product hierarchy: %s", predicate)
	}
	if len(args) != 4 || args[0] != scope.AdminID || args[1] != "Oromia" {
		t.Fatalf("regional query args = %#v; expected admin id and canonical region first", args)
	}
}
