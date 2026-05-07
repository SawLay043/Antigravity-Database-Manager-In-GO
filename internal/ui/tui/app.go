package tui

import (
	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
	"github.com/ag-donald/antigravity-database-manager-go/internal/db"
	"github.com/ag-donald/antigravity-database-manager-go/internal/env"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/views"
	tea "github.com/charmbracelet/bubbletea"
)

// ScanResultMsg is sent when a database scan is complete.
type ScanResultMsg core.DatabaseSnapshot

// performScan runs the database scan and returns a tea.Cmd.
func performScan() tea.Cmd {
	return func() tea.Msg {
		dbPath := env.GetAntigravityDBPath()
		snapshot, err := db.ScanDatabase(dbPath, "CURRENT", true)
		if err != nil {
			return ScanResultMsg(core.DatabaseSnapshot{Error: err.Error()})
		}
		return ScanResultMsg(snapshot)
	}
}

// ViewState represents the different views in the TUI.
type viewState int

const (
	viewHome viewState = iota
	viewList
)

// AppModel is the main model for the TUI application.
type AppModel struct {
	state    viewState
	snapshot core.DatabaseSnapshot
}

// InitialModel returns the initial state of the application.
func InitialModel() AppModel {
	return AppModel{
		state: viewHome,
	}
}

// Init initializes the application.
func (m AppModel) Init() tea.Cmd {
	return performScan()
}

// Update handles messages and updates the model.
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case ScanResultMsg:
		m.snapshot = core.DatabaseSnapshot(msg)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "l", "enter":
			m.state = viewList
		case "esc", "backspace":
			m.state = viewHome
		}
	}
	return m, nil
}

// View renders the application's UI.
func (m AppModel) View() string {
	var content string
	switch m.state {
	case viewList:
		content = "Conversation List View (Coming Soon)"
	default:
		content = views.HomeView(m.snapshot)
	}
	return views.Layout(content)
}
