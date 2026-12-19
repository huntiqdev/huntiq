package service

import (
	"testing"

	"github.com/your-org/used-tools-marketplace/internal/config"
)

func TestDevelopmentSimulatorRequiresDevelopmentFlagAndAllowlist(t *testing.T) {
	var disabled PaymentService
	disabled.WithDevelopmentSimulator(false, true, []int{41})
	if disabled.developmentSimulatorEnabled {
		t.Fatal("simulator must stay disabled when backend development mode is false")
	}

	var noAccounts PaymentService
	noAccounts.WithDevelopmentSimulator(true, true, nil)
	if noAccounts.developmentSimulatorEnabled {
		t.Fatal("simulator must stay disabled without an explicit test-account allowlist")
	}

	var enabled PaymentService
	enabled.WithDevelopmentSimulator(true, true, []int{41, 0, -2, 42})
	if !enabled.developmentSimulatorEnabled || len(enabled.developmentTestAccountIDs) != 2 {
		t.Fatalf("simulator config did not retain only positive allowlisted IDs: enabled=%v IDs=%v", enabled.developmentSimulatorEnabled, enabled.developmentTestAccountIDs)
	}
}

func TestMembershipSimulatorAccountRequiresConfiguredTestIdentity(t *testing.T) {
	configured := &config.Config{
		DevMode:                           true,
		EnableDevelopmentPaymentSimulator: true,
		DevelopmentTestAccountIDs:         []int{41},
	}
	if !developmentSimulatorAccountAllowed(configured, 41) {
		t.Fatal("configured test account was not accepted")
	}
	if developmentSimulatorAccountAllowed(configured, 42) {
		t.Fatal("non-allowlisted account was accepted")
	}
	configured.DevMode = false
	if developmentSimulatorAccountAllowed(configured, 41) {
		t.Fatal("production-mode request accepted a test identity")
	}
}
