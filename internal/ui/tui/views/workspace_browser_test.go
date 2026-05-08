package views

import (
	"strings"
	"testing"
	"github.com/ag-donald/antigravity-database-manager-go/internal/db"
)

func TestWorkspaceBrowserView(t *testing.T) {
	t.Run("renders empty state", func(t *testing.T) {
		view := WorkspaceBrowserView(80, 20, nil)
		if !strings.Contains(view, "No workspaces found") {
			t.Error("expected view to contain empty state message")
		}
	})

	t.Run("renders workspace diagnostics", func(t *testing.T) {
		diagnostics := []db.WorkspaceDiagnostic{
			{
				DecodedPath: "/path/to/workspace1",
				ExistsOnDisk: true,
				IsAccessible: true,
				BoundConversations: []string{"conv1", "conv2"},
			},
			{
				DecodedPath: "/path/to/missing",
				ExistsOnDisk: false,
				IsAccessible: false,
				BoundConversations: []string{"conv3"},
			},
		}
		view := WorkspaceBrowserView(100, 20, diagnostics)
		if !strings.Contains(view, "workspace1") {
			t.Error("expected view to contain workspace path")
		}
		if !strings.Contains(view, "ONLINE") {
			t.Error("expected view to contain ONLINE status")
		}
		if !strings.Contains(view, "MISSING") {
			t.Error("expected view to contain MISSING status")
		}
		if !strings.Contains(view, " 2 ") {
			t.Error("expected view to contain conversation count 2")
		}
	})

	t.Run("truncates long paths", func(t *testing.T) {
		longPath := "/very/long/path/that/should/be/truncated/to/fit/in/the/column/at/least/somehow"
		diagnostics := []db.WorkspaceDiagnostic{
			{
				DecodedPath: longPath,
				ExistsOnDisk: true,
				IsAccessible: true,
			},
		}
		view := WorkspaceBrowserView(100, 20, diagnostics)
		if !strings.Contains(view, "...") {
			t.Error("expected long path to be truncated with ellipsis")
		}
	})

	t.Run("shows summary footer", func(t *testing.T) {
		// This should fail as summary is not implemented
		diagnostics := []db.WorkspaceDiagnostic{
			{ExistsOnDisk: true},
			{ExistsOnDisk: false},
		}
		view := WorkspaceBrowserView(100, 20, diagnostics)
		if !strings.Contains(view, "Total: 2") || !strings.Contains(view, "Missing: 1") {
			t.Error("expected view to show summary footer with total and missing counts")
		}
	})
}
