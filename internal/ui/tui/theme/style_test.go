package theme

import (
	"testing"
	"github.com/charmbracelet/lipgloss"
)

func TestThemeStyles(t *testing.T) {
	// Verify that Title style exists
	if Title.GetBold() != true {
		t.Error("expected Title style to be bold")
	}
	if Subtitle.GetForeground() == lipgloss.Color("") {
		t.Error("expected Subtitle style to have a foreground color")
	}
}
