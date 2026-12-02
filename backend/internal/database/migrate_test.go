package database

import "testing"

func TestMigrationsDirectorySequentialAndValid(t *testing.T) {
	dir := LocateMigrationsDir("")
	res, err := ValidateMigrationsDirectory(dir)
	if err != nil {
		t.Fatalf("ValidateMigrationsDirectory(%q) error: %v", dir, err)
	}
	if !res.Valid {
		t.Fatalf("migrations validation failed: %v", res.Errors)
	}
	if res.TotalFiles < 64 {
		t.Fatalf("expected at least 64 migration files (including 064), got %d", res.TotalFiles)
	}
}
