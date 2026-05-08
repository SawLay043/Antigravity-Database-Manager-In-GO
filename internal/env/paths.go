package env

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// GetAntigravityDBPath returns the OS-specific absolute path to the IDE's state.vscdb.
func GetAntigravityDBPath() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		appdata := os.Getenv("APPDATA")
		if appdata == "" {
			appdata = filepath.Join(home, "AppData", "Roaming")
		}
		return filepath.Join(appdata, "antigravity", "User", "globalStorage", "state.vscdb")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "antigravity", "User", "globalStorage", "state.vscdb")
	default: // Linux / BSD
		return filepath.Join(home, ".config", "Antigravity", "User", "globalStorage", "state.vscdb")
	}
}

// GetStorageJSONPath returns the OS-specific path to the IDE's storage.json.
func GetStorageJSONPath() string {
	return filepath.Join(filepath.Dir(GetAntigravityDBPath()), "storage.json")
}

// GetAntigravityConvsDir returns the OS-specific path to the conversations directory.
func GetAntigravityConvsDir() string {
	return filepath.Join(GetGeminiBasePath(), "conversations")
}

// GetAntigravityBrainDir returns the OS-specific path to the brain directory.
func GetAntigravityBrainDir() string {
	return filepath.Join(GetGeminiBasePath(), "brain")
}

// GetAntigravityUserDataDir returns the directory containing state.vscdb and storage.json.
func GetAntigravityUserDataDir() string {
	return filepath.Dir(GetAntigravityDBPath())
}

// GetGeminiBasePath returns the path to ~/.gemini/antigravity/.
func GetGeminiBasePath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".gemini", "antigravity")
}

// IsAntigravityRunning performs best-effort detection of whether the Antigravity IDE process is active.
func IsAntigravityRunning() bool {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("tasklist", "/FI", "IMAGENAME eq Antigravity.exe", "/NH")
	} else {
		cmd = exec.Command("pgrep", "-f", "antigravity")
	}

	output, err := cmd.Output()
	if err != nil {
		return false
	}

	if runtime.GOOS == "windows" {
		return strings.Contains(string(output), "Antigravity.exe")
	}
	return len(strings.TrimSpace(string(output))) > 0
}
