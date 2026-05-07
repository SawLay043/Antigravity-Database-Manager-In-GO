package views

import (
	"testing"
	"strings"
)

func TestDetailView(t *testing.T) {
	// We will define a simple test for DetailView
	view := DetailView("test-uuid", true)
	if !strings.Contains(view, "test-uuid") {
		t.Error("expected detail view to contain UUID")
	}
	if !strings.Contains(view, "IN DB") {
		t.Error("expected detail view to contain status")
	}
}
