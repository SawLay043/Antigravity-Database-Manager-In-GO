package core

const (
	Version      = "8.6.1"
	AppName      = "Agmercium Antigravity IDE DB Manager"
	ToolName     = "Agmercium Antigravity IDE Recovery Tool"
	AgmerciumURL = "https://www.agmercium.com"

	DbFilename      = "state.vscdb"
	StorageFilename = "storage.json"

	MinTitleLength = 5
	MaxTitleLength = 80
	BackupPrefix   = "agmercium_recovery"
	UUIDPattern    = `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`

	PbKey   = "antigravityUnifiedStateSync.trajectorySummaries"
	JsonKey = "chat.ChatSessionStore.index"
)

var TitleArtifactFiles = []string{"task.md", "implementation_plan.md", "walkthrough.md"}
