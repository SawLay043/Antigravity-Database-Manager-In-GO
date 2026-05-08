package tui

import (
	"testing"

	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
	tea "github.com/charmbracelet/bubbletea"
)

func TestInitialModel(t *testing.T) {
	mModel := InitialModel()
	mInter, _ := mModel.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m := mInter.(AppModel)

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
	// We expect keys like 'l' to switch to Action Menu view
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})
	model2 := m2.(AppModel)
	if model2.state != viewActionMenu {
		t.Errorf("expected state to be viewActionMenu ('l'), got %v", model2.state)
	}

	// Press Enter to browse
	mBrowse, _ := m2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	modelBrowse := mBrowse.(AppModel)
	if modelBrowse.state != viewList {
		t.Errorf("expected state to be viewList after menu, got %v", modelBrowse.state)
	}

	// Back to menu from list
	m3, _ := mBrowse.Update(tea.KeyMsg{Type: tea.KeyEsc, Runes: []rune("")})
	model3 := m3.(AppModel)
	if model3.state != viewActionMenu {
		t.Errorf("expected state to be viewActionMenu (Esc from List), got %v", model3.state)
	}

	// Back to home from menu
	mHomeBack, _ := m3.Update(tea.KeyMsg{Type: tea.KeyEsc, Runes: []rune("")})
	modelHomeBack := mHomeBack.(AppModel)
	if modelHomeBack.state != viewHome {
		t.Errorf("expected state to be viewHome (Esc from Menu), got %v", modelHomeBack.state)
	}

	// Test Update - ScanResultMsg (New)
	snapshot := core.DatabaseSnapshot{
		ConversationCount: 100,
		ConversationUUIDs: []string{"uuid1"},
	}
	msg := ScanResultMsg{
		Snapshots:     []core.DatabaseSnapshot{snapshot},
		Conversations: []core.ConversationEntry{{UUID: "uuid1"}, {UUID: "uuid2"}},
	}
	m4, _ := m.Update(msg)
	model4 := m4.(AppModel)
	if model4.snapshots[0].ConversationCount != 100 {
		t.Errorf("expected snapshot conversation count to be 100, got %d", model4.snapshots[0].ConversationCount)
	}
	items := model4.list.Items()
	if len(items) != 2 {
		t.Errorf("expected 2 list items, got %d", len(items))
	}
	if !items[0].(ConversationItem).InDB {
		t.Error("expected uuid1 to be InDB")
	}
	if !items[1].(ConversationItem).InDB {
		t.Error("expected uuid2 to be InDB as per updated logic")
	}

	// Test Navigation to Detail View
	// First, go to list view (Home -> Menu -> List)
	mHome, _ := m4.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})
	mList, _ := mHome.Update(tea.KeyMsg{Type: tea.KeyEnter})
	modelList := mList.(AppModel)
	if modelList.state != viewList {
		t.Fatal("expected to be in list view")
	}

	// Select first item and press enter
	mDetail, _ := mList.Update(tea.KeyMsg{Type: tea.KeyEnter})
	modelDetail := mDetail.(AppModel)
	if modelDetail.state != viewDetail {
		t.Errorf("expected state to be viewDetail (Enter), got %v", modelDetail.state)
	}
	if modelDetail.selectedItem == nil || modelDetail.selectedItem.UUID != "uuid1" {
		t.Errorf("expected selectedItem to be uuid1, got %+v", modelDetail.selectedItem)
	}

	// Back to list
	mBack, _ := mDetail.Update(tea.KeyMsg{Type: tea.KeyEsc})
	modelBack := mBack.(AppModel)
	if modelBack.state != viewList {
		t.Errorf("expected state to be viewList (Esc), got %v", modelBack.state)
	}
}
