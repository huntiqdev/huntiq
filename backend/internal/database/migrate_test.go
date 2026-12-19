package database

import "testing"

func TestMigrationDirectoryHasUniqueContiguousVersions(t *testing.T) {
	dir := LocateMigrationsDir("migrations")
	result, err := ValidateMigrationsDirectory(dir)
	if err != nil {
		t.Fatalf("ValidateMigrationsDirectory() error = %v", err)
	}
	if !result.Valid {
		t.Fatalf("migration sequence is invalid: %v", result.Errors)
	}
	if result.TotalFiles < 70 {
		t.Fatalf("migration count = %d, want at least 70", result.TotalFiles)
	}
}

func TestMigrationFilenameValidationRejectsCollisionAndGap(t *testing.T) {
	result := ValidateMigrationFilenames([]string{
		"001_schema.sql",
		"002_first.sql",
		"002_second.sql",
		"004_fourth.sql",
	})
	if result.Valid {
		t.Fatal("duplicate and missing versions should fail validation")
	}
	if len(result.Errors) < 2 {
		t.Fatalf("validation errors = %v, want duplicate and gap errors", result.Errors)
	}
}
