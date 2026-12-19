package service

import (
	"reflect"
	"testing"
)

func TestNormalizeAdminPermissionSelection(t *testing.T) {
	got, err := normalizeAdminPermissionSelection([]string{" finance ", "dashboard", "finance", "transactions"})
	if err != nil {
		t.Fatalf("normalizeAdminPermissionSelection() error = %v", err)
	}
	want := []string{"dashboard", "finance", "transactions"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalized permissions = %v, want %v", got, want)
	}
}

func TestNormalizeAdminPermissionSelectionRejectsUnknownPermission(t *testing.T) {
	if _, err := normalizeAdminPermissionSelection([]string{"dashboard", "refund:execute"}); err == nil {
		t.Fatal("normalizeAdminPermissionSelection() accepted an unknown permission")
	}
}
