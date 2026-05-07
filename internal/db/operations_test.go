package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestScanDatabase(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "db_scan_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "state.vscdb")

	// 1. Create a real SQLite database with the expected schema
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("Failed to create test DB: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE ItemTable (
			key TEXT PRIMARY KEY,
			value TEXT
		);
		INSERT INTO ItemTable (key, value) VALUES ('chat.ChatSessionStore.index', '{"entries": {"id1": {}}}');
	`)
	if err != nil {
		db.Close()
		t.Fatalf("Failed to seed test DB: %v", err)
	}
	db.Close()

	// 2. Scan the database using our new function
	snapshot, err := ScanDatabase(dbPath, "TEST", true)
	if err != nil {
		t.Fatalf("ScanDatabase failed: %v", err)
	}

	if snapshot.Label != "TEST" {
		t.Errorf("Expected label TEST, got %s", snapshot.Label)
	}

	if snapshot.SizeBytes == 0 {
		t.Error("Expected non-zero size")
	}

	// PB and JSON counts will be 0 for now as the logic is TODO,
	// but the function should execute without error.
}
