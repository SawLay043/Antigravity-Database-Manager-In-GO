package views

import (
	"testing"
	"strings"
	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
)

func TestHomeView(t *testing.T) {
	snapshot := core.DatabaseSnapshot{
		Path: "/test/path",
		ConversationCount: 42,
	}
	view := HomeView(snapshot)
	if !strings.Contains(view, "/test/path") {
		t.Error("expected view to contain database path")
	}
	if !strings.Contains(view, "42") {
		t.Error("expected view to contain conversation count")
	}
}
