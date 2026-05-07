package views

import (
	"testing"
	"strings"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/views/components"
)

func TestLayout(t *testing.T) {
	content := "Body Content"
	rendered := Layout(100, 20, "Subtitle", []components.FooterHint{{Key: "Q", Action: "Quit"}}, "", content)
	
	if !strings.Contains(rendered, "AGMERCIUM") {
		t.Error("expected layout to contain project name")
	}
	if !strings.Contains(rendered, content) {
		t.Error("expected layout to contain body content")
	}
}
