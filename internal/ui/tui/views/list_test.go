package views

import (
	"testing"
	"github.com/charmbracelet/bubbles/list"
)

func TestListView(t *testing.T) {
	items := []list.Item{
		// We will define a simple item type for testing
	}
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	view := ListView(l)
	if view == "" {
		t.Error("expected non-empty list view")
	}
}
