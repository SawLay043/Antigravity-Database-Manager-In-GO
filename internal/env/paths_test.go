package env

import (
	"runtime"
	"strings"
	"testing"
)

func TestPaths(t *testing.T) {
	dbPath := GetAntigravityDBPath()
	if !strings.HasSuffix(dbPath, "state.vscdb") {
		t.Errorf("Expected path to end with state.vscdb, got %s", dbPath)
	}

	storagePath := GetStorageJSONPath()
	if !strings.HasSuffix(storagePath, "storage.json") {
		t.Errorf("Expected path to end with storage.json, got %s", storagePath)
	}

	convsDir := GetAntigravityConversationsDir()
	if !strings.HasSuffix(convsDir, "conversations") {
		t.Errorf("Expected path to end with conversations, got %s", convsDir)
	}

	geminiPath := GetGeminiBasePath()
	if !strings.Contains(geminiPath, ".gemini") {
		t.Errorf("Expected path to contain .gemini, got %s", geminiPath)
	}

	// Verify OS-specific folder structure
	switch runtime.GOOS {
	case "windows":
		if !strings.Contains(dbPath, "AppData") && !strings.Contains(dbPath, "Roaming") {
			t.Errorf("Expected Windows path to contain AppData or Roaming, got %s", dbPath)
		}
	case "darwin":
		if !strings.Contains(dbPath, "Library") {
			t.Errorf("Expected macOS path to contain Library, got %s", dbPath)
		}
	case "linux":
		if !strings.Contains(dbPath, ".config") {
			t.Errorf("Expected Linux path to contain .config, got %s", dbPath)
		}
	}
}
