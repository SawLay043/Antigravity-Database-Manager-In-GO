package views

import (
	"testing"
)

func TestHomeView(t *testing.T) {
	view := HomeView()
	if view == "" {
		t.Error("expected non-empty home view")
	}
}
