package models

import "testing"

func TestGovernanceAndOperationalRoleDefaultsExcludeFinancialExecution(t *testing.T) {
	for role, permissions := range map[string]map[string]bool{
		RolePlatformOwner:       RoleDomainPermissions[RolePlatformOwner],
		RolePlatformAdmin:       RoleDomainPermissions[RolePlatformAdmin],
		RoleOperationsAdmin:     RoleDomainPermissions[RoleOperationsAdmin],
		RoleCustomerSupportLead: RoleDomainPermissions[RoleCustomerSupportLead],
		RoleSupportAgent:        RoleDomainPermissions[RoleSupportAgent],
	} {
		for _, permission := range []string{"finance", "finance:manage", "profit", "transactions", "refunds", "withdrawals"} {
			if permissions[permission] {
				t.Errorf("role %q has default financial permission %q", role, permission)
			}
		}
	}
}

func TestFinanceSupportRoleCannotProcessRefundsOrMembershipChangesByDefault(t *testing.T) {
	permissions := RoleDomainPermissions[RoleFinanceSupportAgent]
	for _, permission := range []string{"refunds", "seller_upgrades", "buyer_upgrades", "finance:manage"} {
		if permissions[permission] {
			t.Errorf("finance support role has default permission %q", permission)
		}
	}
	if !permissions["transactions"] {
		t.Error("finance support role should retain transaction-status visibility")
	}
}

func TestFinanceRoleRetainsExplicitFinanceResponsibilities(t *testing.T) {
	permissions := RoleDomainPermissions[RoleFinanceDirector]
	for _, permission := range []string{"finance", "finance:manage", "profit", "transactions"} {
		if !permissions[permission] {
			t.Errorf("finance director is missing default permission %q", permission)
		}
	}
}

func TestSupportCanRequestRefundReviewWithoutApprovalAuthority(t *testing.T) {
	for _, role := range []string{RoleSupportAgent, RoleCustomerSupportLead, RoleDisputeRefundOfficer} {
		permissions := RoleDomainPermissions[role]
		if !permissions["finance.refunds.request"] {
			t.Errorf("role %q should be able to request refund review", role)
		}
		if permissions["finance.refunds.approve"] || permissions["admin.approvals.decide"] {
			t.Errorf("role %q must not approve refund requests by default", role)
		}
	}
}

func TestApprovalAuthorityIsGrantedToSeparateFinanceAndGovernanceRoles(t *testing.T) {
	for _, role := range []string{RoleFinanceDirector, RoleTransactionAuditor} {
		permissions := RoleDomainPermissions[role]
		if !permissions["finance.refunds.approve"] || !permissions["admin.approvals.decide"] {
			t.Errorf("role %q is missing its explicit approval permissions", role)
		}
	}
	if RoleDomainPermissions[RolePlatformOwner]["admin.approvals.decide"] {
		t.Error("platform owner must not receive implicit approval decision authority")
	}
}

func TestApprovalPermissionRegistryContainsNoDuplicateKeys(t *testing.T) {
	seen := make(map[string]struct{}, len(AllAdminPermissions))
	for _, permission := range AllAdminPermissions {
		if _, exists := seen[permission]; exists {
			t.Errorf("duplicate permission key %q", permission)
		}
		seen[permission] = struct{}{}
	}
}
