package db

import (
	"database/sql"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
)

func TestScanDatabase_WithPB(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "db_scan_pb_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "state.vscdb")
	db, _ := sql.Open("sqlite", dbPath)
	db.Exec("CREATE TABLE ItemTable (key TEXT PRIMARY KEY, value TEXT)")

	pe := core.ProtobufEncoder{}
	entry := pe.BuildTrajectoryEntry("uuid1", "Title 1", nil, 1000, 2000, nil)
	pbB64 := base64.StdEncoding.EncodeToString(entry)

	db.Exec("INSERT INTO ItemTable (key, value) VALUES (?, ?)", core.PbKey, pbB64)
	db.Close()

	snapshot, err := ScanDatabase(dbPath, "PB_TEST", false)
	if err != nil {
		t.Fatalf("ScanDatabase failed: %v", err)
	}

	if snapshot.ConversationCount != 1 {
		t.Errorf("Expected 1 conversation, got %d", snapshot.ConversationCount)
	}
	if snapshot.TitledCount != 1 {
		t.Errorf("Expected 1 titled conversation, got %d", snapshot.TitledCount)
	}
}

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

	if snapshot.JSONEntryCount != 1 {
		t.Errorf("Expected 1 JSON entry, got %d", snapshot.JSONEntryCount)
	}

	if snapshot.ConversationCount != 0 {
		t.Errorf("Expected 0 PB conversations, got %d", snapshot.ConversationCount)
	}
}
