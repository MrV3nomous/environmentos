package storage

import (
	"path/filepath"
	"testing"
)

func TestOpenAppliesEmbeddedMigrationsIdempotently(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "environment-os.db")
	first, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	var versionCount int
	if err := first.DB().QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&versionCount); err != nil {
		t.Fatal(err)
	}
	if versionCount != 1 {
		t.Fatalf("expected exactly one initial migration, got %d", versionCount)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if err := second.DB().QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&versionCount); err != nil {
		t.Fatal(err)
	}
	if versionCount != 1 {
		t.Fatalf("reopening the store applied a migration twice: %d", versionCount)
	}
	for _, table := range []string{"projects", "files", "file_terms", "symbols", "edges", "file_imports", "memories", "integrations", "events", "snapshots"} {
		var count int
		if err := second.DB().QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("missing core table %q", table)
		}
	}
}
