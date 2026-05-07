package db

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
)

// ScanDatabase connects to the given SQLite database in read-only mode,
// extracts core metrics and returns a DatabaseSnapshot.
func ScanDatabase(dbPath string, label string, isCurrent bool) (core.DatabaseSnapshot, error) {
	snapshot := core.DatabaseSnapshot{
		Path:      dbPath,
		Label:     label,
		IsCurrent: isCurrent,
	}

	info, err := os.Stat(dbPath)
	if err != nil {
		if os.IsNotExist(err) {
			snapshot.Error = "File not found"
			return snapshot, nil
		}
		return snapshot, fmt.Errorf("stat error: %w", err)
	}

	snapshot.SizeBytes = info.Size()
	snapshot.ModifiedAt = info.ModTime()

	db, err := OpenReadOnly(dbPath)
	if err != nil {
		snapshot.Error = fmt.Sprintf("DB error: %v", err)
		return snapshot, nil
	}
	defer db.Close()

	// 1. Get Conversation counts from PB_KEY
	pbCount, titledCount, wsCount, err := getPBMetrics(db)
	if err != nil {
		snapshot.Error = fmt.Sprintf("PB scan error: %v", err)
	} else {
		snapshot.ConversationCount = pbCount
		snapshot.TitledCount = titledCount
		snapshot.WorkspaceCount = wsCount
	}

	// 2. Get JSON entry count from JSON_KEY
	jsonCount, err := getJSONCount(db)
	if err != nil && snapshot.Error == "" {
		snapshot.Error = fmt.Sprintf("JSON scan error: %v", err)
	} else {
		snapshot.JSONEntryCount = jsonCount
	}

	return snapshot, nil
}

func getPBMetrics(db *sql.DB) (int, int, int, error) {
	var pbPayload string
	err := db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.PbKey).Scan(&pbPayload)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, 0, 0, nil
		}
		return 0, 0, 0, err
	}

	if pbPayload == "" {
		return 0, 0, 0, nil
	}

	_, err = base64.StdEncoding.DecodeString(pbPayload)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("base64 decode error: %w", err)
	}

	// TODO: Port extract_existing_metadata and extract_workspace_count (requires Protobuf decoder)
	// For now, return 0 or placeholder if decoder is not yet implemented.
	// This will be completed in a later track/task.
	return 0, 0, 0, nil
}

func getJSONCount(db *sql.DB) (int, error) {
	var jsonPayload string
	err := db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", core.JsonKey).Scan(&jsonPayload)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}

	if jsonPayload == "" {
		return 0, nil
	}

	// TODO: Implement JSON parsing of ChatSessionStore.index
	return 0, nil
}
