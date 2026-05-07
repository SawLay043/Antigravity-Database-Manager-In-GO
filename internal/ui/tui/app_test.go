package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestInitialModel(t *testing.T) {
	m := InitialModel()

	// Verify it's a tea.Model
	var _ tea.Model = m

	// Test Init
	if cmd := m.Init(); cmd != nil {
		t.Errorf("expected nil cmd from Init, got %v", cmd)
	}

	// Test Update - Quit
	newModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if cmd == nil {
		t.Fatal("expected non-nil cmd from Update('q')")
	}
	// Verify it returns tea.Quit
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Errorf("expected tea.QuitMsg from Update('q'), got %T", cmd())
	}
	if newModel != m {
		t.Errorf("expected model to be unchanged on quit")
	}

	// Test Update - Default
	_, cmd = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	if cmd != nil {
		t.Errorf("expected nil cmd for unknown msg, got %v", cmd)
	}

	// Test View
	view := m.View()
	if view == "" {
		t.Error("expected non-empty view")
	}

	// Test View Switching (New)
	// We expect keys like 'l' to switch to list view
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})
	model2 := m2.(AppModel)
	if model2.state != viewList {
		t.Errorf("expected state to be viewList ('l'), got %v", model2.state)
	}

	// Back to home
	m3, _ := m2.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model3 := m3.(AppModel)
	if model3.state != viewHome {
		t.Errorf("expected state to be viewHome (Esc), got %v", model3.state)
	}
}
