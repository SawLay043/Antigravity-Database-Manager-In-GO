package views

import (
	"testing"
	"strings"
	"github.com/charmbracelet/bubbles/list"
)

func TestListView(t *testing.T) {
	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	view := ListView(100, 20, l, "test-uuid", true)
	
	if !strings.Contains(view, "test-uuid") {
		t.Error("expected list view to contain selected UUID in detail panel")
	}
}
