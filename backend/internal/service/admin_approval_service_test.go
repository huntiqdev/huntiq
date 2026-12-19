package service

import (
	"encoding/hex"
	"testing"
)

func TestNewApprovalCorrelationIDIsUniqueRandomHex(t *testing.T) {
	first, err := newApprovalCorrelationID()
	if err != nil {
		t.Fatalf("newApprovalCorrelationID() error = %v", err)
	}
	second, err := newApprovalCorrelationID()
	if err != nil {
		t.Fatalf("newApprovalCorrelationID() second error = %v", err)
	}
	if len(first) != 32 || first == second {
		t.Fatalf("correlation IDs = %q and %q; want distinct 32 character IDs", first, second)
	}
	if _, err := hex.DecodeString(first); err != nil {
		t.Fatalf("correlation ID is not hex: %v", err)
	}
}
