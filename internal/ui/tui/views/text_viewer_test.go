package views

import (
	"strings"
	"testing"
)

func TestTextViewerView(t *testing.T) {
	title := "Test Content"
	content := []string{"Line 1", "Line 2", "Line 3"}
	
	t.Run("renders title and content", func(t *testing.T) {
		view := TextViewerView(40, 20, title, content, 0)
		if !strings.Contains(view, title) {
			t.Errorf("expected view to contain title %q", title)
		}
		if !strings.Contains(view, "Line 1") {
			t.Error("expected view to contain 'Line 1'")
		}
	})

	t.Run("handles scroll offset", func(t *testing.T) {
		view := TextViewerView(40, 10, title, content, 1)
		if strings.Contains(view, "Line 1") {
			t.Error("expected view NOT to contain 'Line 1' when scrolled past it")
		}
		if !strings.Contains(view, "Line 2") {
			t.Error("expected view to contain 'Line 2'")
		}
	})

	t.Run("shows scroll progress", func(t *testing.T) {
		// This should fail as progress is not implemented
		view := TextViewerView(40, 10, title, content, 0)
		if !strings.Contains(view, "100%") && !strings.Contains(view, "0%") {
			t.Error("expected view to show scroll progress")
		}
	})
}
