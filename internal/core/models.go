package core

import "time"

// ConversationEntry represents a single conversation extracted from a database.
type ConversationEntry struct {
	UUID          string `json:"uuid"`
	Title         string `json:"title"`
	WorkspaceURI  string `json:"workspace_uri"`
	HasTimestamps bool   `json:"has_timestamps"`
	ModifiedEpoch int64  `json:"modified_epoch"`
	JSONSynced    bool   `json:"json_synced"`
	IsStale       bool   `json:"is_stale"`
}

// DatabaseSnapshot is an immutable representation of a scanned SQLite database file's metadata.
type DatabaseSnapshot struct {
	Path              string    `json:"path"`
	Label             string    `json:"label"`
	SizeBytes         int64     `json:"size_bytes"`
	ModifiedAt        time.Time `json:"modified_at"`
	ConversationCount int       `json:"conversation_count"`
	ConversationUUIDs []string  `json:"conversation_uuids"`
	TitledCount       int       `json:"titled_count"`
	WorkspaceCount    int       `json:"workspace_count"`
	JSONEntryCount    int       `json:"json_entry_count"`
	IsCurrent         bool      `json:"is_current"`
	Error             string    `json:"error,omitempty"`
}

// RecoveryResult is the result of the full recovery pipeline.
type RecoveryResult struct {
	Success              bool   `json:"success"`
	ConversationsRebuilt int    `json:"conversations_rebuilt"`
	WorkspacesMapped     int    `json:"workspaces_mapped"`
	TimestampsInjected   int    `json:"timestamps_injected"`
	JSONAdded            int    `json:"json_added"`
	JSONPatched          int    `json:"json_patched"`
	JSONDeleted          int    `json:"json_deleted"`
	BackupPath           string `json:"backup_path"`
	Error                string `json:"error,omitempty"`
}
