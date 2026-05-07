package tui

import (
	"testing"

	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
	tea "github.com/charmbracelet/bubbletea"
)

func TestInitialModel(t *testing.T) {
	m := InitialModel()

	// Verify it's a tea.Model
	var _ tea.Model = m

	// Test Init
	if cmd := m.Init(); cmd == nil {
		t.Error("expected non-nil cmd from Init")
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
	// AppModel is not comparable anymore due to list.Model
	if newModel.(AppModel).state != m.state {
		t.Errorf("expected state to be unchanged on quit")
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
	m3, _ := m2.Update(tea.KeyMsg{Type: tea.KeyEsc, Runes: []rune("")})
	model3 := m3.(AppModel)
	if model3.state != viewHome {
		t.Errorf("expected state to be viewHome (Esc), got %v", model3.state)
	}

	// Test Update - ScanResultMsg (New)
	snapshot := core.DatabaseSnapshot{
		ConversationCount: 100,
		ConversationUUIDs: []string{"uuid1"},
	}
	msg := ScanResultMsg{
		Snapshot:      snapshot,
		Conversations: []string{"uuid1", "uuid2"},
	}
	m4, _ := m.Update(msg)
	model4 := m4.(AppModel)
	if model4.snapshot.ConversationCount != 100 {
		t.Errorf("expected snapshot conversation count to be 100, got %d", model4.snapshot.ConversationCount)
	}
	items := model4.list.Items()
	if len(items) != 2 {
		t.Errorf("expected 2 list items, got %d", len(items))
	}
	if !items[0].(ConversationItem).InDB {
		t.Error("expected uuid1 to be InDB")
	}
	if items[1].(ConversationItem).InDB {
		t.Error("expected uuid2 to NOT be InDB")
	}
}
