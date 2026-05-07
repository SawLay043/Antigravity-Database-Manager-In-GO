package theme

import (
	"testing"
)

func TestThemeStyles(t *testing.T) {
	// Verify that Title style exists
	if Title.GetBold() != true {
		t.Error("expected Title style to be bold")
	}
	if Subtitle.GetItalic() != true {
		t.Error("expected Subtitle style to be italic")
	}
}
