package tui

import (
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/views"
	tea "github.com/charmbracelet/bubbletea"
)

// AppModel is the main model for the TUI application.
type AppModel struct{}

// InitialModel returns the initial state of the application.
func InitialModel() AppModel {
	return AppModel{}
}

// Init initializes the application.
func (m AppModel) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model.
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

// View renders the application's UI.
func (m AppModel) View() string {
	return views.HomeView() + "\n\nPress 'q' to quit."
}
