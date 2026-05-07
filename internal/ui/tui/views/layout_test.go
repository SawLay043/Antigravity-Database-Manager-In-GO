package views

import (
	"testing"
	"strings"
)

func TestLayout(t *testing.T) {
	content := "Body Content"
	rendered := Layout(content)
	
	if !strings.Contains(rendered, "Antigravity") {
		t.Error("expected layout to contain project name")
	}
	if !strings.Contains(rendered, content) {
		t.Error("expected layout to contain body content")
	}
}
