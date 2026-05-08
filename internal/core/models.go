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

// MergeDiff is the result of comparing two database snapshots for merge analysis.
type MergeDiff struct {
	SourceOnly        []string               `json:"source_only"`
	TargetOnly        []string               `json:"target_only"`
	Shared            []string               `json:"shared"`
	SourceTotal       int                    `json:"source_total"`
	TargetTotal       int                    `json:"target_total"`
	SourceOnlyEntries []ConversationEntry    `json:"source_only_entries"`
	SharedEntries     [][2]ConversationEntry `json:"shared_entries"` // [source, target]
}

// MergeResult is the result of a merge operation.
type MergeResult struct {
	Success    bool   `json:"success"`
	Added      int    `json:"added"`
	Updated    int    `json:"updated"`
	Skipped    int    `json:"skipped"`
	BackupPath string `json:"backup_path"`
	Error      string `json:"error,omitempty"`
}

// RestoreResult is the result of a backup restore operation.
type RestoreResult struct {
	Success            bool   `json:"success"`
	SafetySnapshotPath string `json:"safety_snapshot_path"`
	Error              string `json:"error,omitempty"`
}

// RepairResult is the result of an autonomous database repair operation.
type RepairResult struct {
	Success               bool   `json:"success"`
	EntriesScanned        int    `json:"entries_scanned"`
	EntriesRepaired       int    `json:"entries_repaired"`
	EntriesPreserved      int    `json:"entries_preserved"`
	GhostBytesStripped    int    `json:"ghost_bytes_stripped"`
	DoubleWrapsFixed      int    `json:"double_wraps_fixed"`
	UUIDMismatchesFixed   int    `json:"uuid_mismatches_fixed"`
	BackupPath            string `json:"backup_path"`
	Error                 string `json:"error,omitempty"`
}

// StorageEntry represents a single key-value pair in storage.json, potentially flattened.
type StorageEntry struct {
	Key          string      `json:"key"`
	Value        interface{} `json:"value,omitempty"`
	ValueType    string      `json:"value_type"`    // string, number, bool, object, array, null
	ValuePreview string      `json:"value_preview"` // truncated string or type summary
}
