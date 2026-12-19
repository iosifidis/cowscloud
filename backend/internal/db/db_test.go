package db

import (
	"context"
	"path/filepath"
	"testing"
)

func TestOpenMigrateSeedIdempotency(t *testing.T) {
	t.Setenv("ADMIN_USERNAME", "testadmin")
	t.Setenv("ADMIN_PASSWORD", "test-pass-123")

	dbPath := filepath.Join(t.TempDir(), "nested", "test.db")
	conn, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	// Verify WAL mode and foreign_keys are enabled.
	var journalMode string
	if err := conn.QueryRow(`PRAGMA journal_mode;`).Scan(&journalMode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("expected journal_mode=wal, got %q", journalMode)
	}

	var fkEnabled int
	if err := conn.QueryRow(`PRAGMA foreign_keys;`).Scan(&fkEnabled); err != nil {
		t.Fatalf("query foreign_keys: %v", err)
	}
	if fkEnabled != 1 {
		t.Fatalf("expected foreign_keys=1, got %d", fkEnabled)
	}

	ctx := context.Background()

	// Run migrations twice to verify idempotency.
	if err := Migrate(ctx, conn); err != nil {
		t.Fatalf("first Migrate() error = %v", err)
	}
	if err := Migrate(ctx, conn); err != nil {
		t.Fatalf("second Migrate() error = %v", err)
	}

	expectedTables := []string{
		"users",
		"cows",
		"pedigree",
		"calvings",
		"inseminations",
		"lactations",
		"notes",
		"farm_settings",
	}
	for _, tbl := range expectedTables {
		var name string
		err := conn.QueryRow(
			`SELECT name FROM sqlite_master WHERE type='table' AND name = ?`,
			tbl,
		).Scan(&name)
		if err != nil {
			t.Fatalf("expected table %q to exist: %v", tbl, err)
		}
	}

	// Run Seed twice to verify idempotency.
	if err := Seed(ctx, conn); err != nil {
		t.Fatalf("first Seed() error = %v", err)
	}
	if err := Seed(ctx, conn); err != nil {
		t.Fatalf("second Seed() error = %v", err)
	}

	var userCount int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, "testadmin").Scan(&userCount); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if userCount != 1 {
		t.Fatalf("expected 1 seeded admin user, got %d", userCount)
	}

	var settingsCount int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM farm_settings`).Scan(&settingsCount); err != nil {
		t.Fatalf("count farm_settings: %v", err)
	}
	if settingsCount != len(defaultSettings) {
		t.Fatalf("expected %d farm_settings, got %d", len(defaultSettings), settingsCount)
	}
}
