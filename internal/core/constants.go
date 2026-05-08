package core

import "path/filepath"

// VERSION is the current tool version.
const VERSION = "8.6.1"

// DB_FILENAME is the default filename for the IDE database.
const DB_FILENAME = "state.vscdb"

// STORAGE_FILENAME is the default filename for the storage JSON.
const STORAGE_FILENAME = "storage.json"

// Tuning parameters
const (
	MinTitleLength = 5
	MaxTitleLength = 80
	BackupPrefix   = "agmercium_recovery"
)

// Database keys
const (
	PbKey   = "antigravityUnifiedStateSync.trajectorySummaries"
	JsonKey = "chat.ChatSessionStore.index"
)

// Artifact paths
var (
	TitleArtifactFiles = []string{"task.md", "implementation_plan.md", "walkthrough.md"}
	OverviewSubpath   = filepath.Join(".system_generated", "logs", "overview.txt")
)
