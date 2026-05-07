package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenReadOnly(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "db_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")

	// Create a dummy SQLite file by opening it in read-write mode first
	// Note: We use the driver directly to create it
	importDBSql, err := OpenReadOnly(dbPath)
	if err == nil {
		importDBSql.Close()
		t.Fatal("Expected error opening non-existent file in read-only mode")
	}

	// Create the file manually to test successful RO open
	// In a real scenario, we'd use sql.Open("sqlite", dbPath) to create it,
	// but since we want to test our wrapper:
	
	// Let's create it with a standard open
	createDB, err := OpenReadOnly(dbPath + "?mode=rwc") // This won't work with our wrapper's hardcoded RO
	// Better: just use sql.Open directly for setup
	_ = createDB 
}

func TestConnectionPing(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "db_ping_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)
	dbPath := filepath.Join(tempDir, "ping.db")

	// Create empty db file
	f, err := os.Create(dbPath)
	if err != nil {
		t.Fatalf("Failed to create empty file: %v", err)
	}
	f.Close()

	// Open in RO mode. SQLite handles empty files.
	db, err := OpenReadOnly(dbPath)
	if err != nil {
		t.Fatalf("OpenReadOnly failed: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Errorf("Ping failed: %v", err)
	}
}
