package views

import (
	"strings"
	"testing"
	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
)

func TestStorageBrowserView(t *testing.T) {
	t.Run("renders empty state", func(t *testing.T) {
		view := StorageBrowserView(80, 20, nil, -1)
		if !strings.Contains(view, "Storage is empty") {
			t.Error("expected view to contain empty state message")
		}
	})

	t.Run("renders storage entries", func(t *testing.T) {
		entries := []core.StorageEntry{
			{Key: "user.name", ValueType: "string", ValuePreview: "Donald"},
			{Key: "settings.enabled", ValueType: "bool", ValuePreview: "true"},
		}
		view := StorageBrowserView(100, 20, entries, -1)
		if !strings.Contains(view, "user.name") {
			t.Error("expected view to contain key 'user.name'")
		}
		if !strings.Contains(view, "Donald") {
			t.Error("expected view to contain value preview 'Donald'")
		}
	})

	t.Run("highlights selected entry", func(t *testing.T) {
		entries := []core.StorageEntry{
			{Key: "key1", ValueType: "string", ValuePreview: "val1"},
			{Key: "key2", ValueType: "string", ValuePreview: "val2"},
		}
		view := StorageBrowserView(100, 20, entries, 1)
		if view == "" {
			t.Error("expected non-empty view")
		}
	})

	t.Run("shows help footer", func(t *testing.T) {
		// This should fail as footer is not implemented
		entries := []core.StorageEntry{{Key: "k", ValueType: "v"}}
		view := StorageBrowserView(100, 20, entries, 0)
		if !strings.Contains(view, "Enter") || !strings.Contains(view, "Delete") {
			t.Error("expected view to show help footer with Enter and Delete hints")
		}
	})
}
