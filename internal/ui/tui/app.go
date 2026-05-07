package tui

import (
	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
	"github.com/ag-donald/antigravity-database-manager-go/internal/db"
	"github.com/ag-donald/antigravity-database-manager-go/internal/env"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/views"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/views/components"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// ConversationItem implements list.Item for the TUI list.
type ConversationItem struct {
	UUID              string
	ConversationTitle string
	InDB              bool
}

func (i ConversationItem) Title() string {
	if i.InDB {
		return theme.Icons.Check + " " + i.UUID
	}
	return "! " + i.UUID
}

func (i ConversationItem) Description() string {
	if i.InDB {
		return "[IN DB] " + i.ConversationTitle
	}
	return "[DISK ONLY] " + i.ConversationTitle
}

func (i ConversationItem) FilterValue() string { return i.UUID + " " + i.ConversationTitle }

// ScanResultMsg is sent when a database scan is complete.
type ScanResultMsg struct {
	Snapshots     []core.DatabaseSnapshot
	Conversations []string
}

// performScan runs the database scan and returns a tea.Cmd.
func performScan() tea.Cmd {
	return func() tea.Msg {
		dbPath := env.GetAntigravityDBPath()
		snapshots := db.ScanAll(dbPath)

		// Discover conversations
		convsDir := env.GetAntigravityConversationsDir()
		uuids, _ := core.DiscoverConversations(convsDir)

		return ScanResultMsg{
			Snapshots:     snapshots,
			Conversations: uuids,
		}
	}
}

// ViewState represents the different views in the TUI.
type viewState int

const (
	viewHome viewState = iota
	viewList
	viewDetail
)

// AppModel is the main model for the TUI application.
type AppModel struct {
	state                 viewState
	snapshots             []core.DatabaseSnapshot
	selectedSnapshotIndex int
	allConversationUUIDs  []string
	list                  list.Model
	selectedItem          *ConversationItem
	width                 int
	height                int
}

func (m *AppModel) updateListItems() {
	if len(m.snapshots) == 0 {
		return
	}
	
	dbUUIDs := make(map[string]bool)
	for _, u := range m.snapshots[m.selectedSnapshotIndex].ConversationUUIDs {
		dbUUIDs[u] = true
	}

	items := make([]list.Item, len(m.allConversationUUIDs))
	for i, uuid := range m.allConversationUUIDs {
		items[i] = ConversationItem{
			UUID: uuid,
			InDB: dbUUIDs[uuid],
		}
	}
	m.list.SetItems(items)
}

// InitialModel returns the initial state of the application.
func InitialModel() AppModel {
	delegate := list.NewDefaultDelegate()
	
	// Customize delegate colors
	delegate.Styles.SelectedTitle = theme.Selected
	delegate.Styles.SelectedDesc = theme.Selected.Copy().Foreground(theme.Palette.TextDim)
	delegate.Styles.NormalTitle = theme.Body
	delegate.Styles.NormalDesc = theme.Muted
	delegate.Styles.DimmedTitle = theme.Dim
	delegate.Styles.DimmedDesc = theme.Dim

	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "Conversations"
	l.Styles.Title = theme.Header
	l.Styles.PaginationStyle = theme.Muted
	l.Styles.HelpStyle = theme.Muted

	return AppModel{
		state: viewHome,
		list:  l,
	}
}

// Init initializes the application.
func (m AppModel) Init() tea.Cmd {
	return performScan()
}

// Update handles messages and updates the model.
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case ScanResultMsg:
		m.snapshots = msg.Snapshots
		m.allConversationUUIDs = msg.Conversations
		m.updateListItems()
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width, msg.Height-10) // Leave space for layout

	case tea.KeyMsg:
		if m.state == viewList {
			var listCmd tea.Cmd
			m.list, listCmd = m.list.Update(msg)
			cmd = tea.Batch(cmd, listCmd)
		}

		switch msg.String() {
		case "ctrl+c", "q":
			if m.state != viewList || m.list.FilterState() != list.Filtering {
				return m, tea.Quit
			}
		case "up":
			if m.state == viewHome && m.selectedSnapshotIndex > 0 {
				m.selectedSnapshotIndex--
				m.updateListItems()
			}
		case "down":
			if m.state == viewHome && m.selectedSnapshotIndex < len(m.snapshots)-1 {
				m.selectedSnapshotIndex++
				m.updateListItems()
			}
		case "l", "enter":
			if m.state == viewHome {
				m.state = viewList
			} else if m.state == viewList {
				if item, ok := m.list.SelectedItem().(ConversationItem); ok {
					m.selectedItem = &item
					m.state = viewDetail
				}
			}
		case "esc", "backspace":
			if m.state == viewList && m.list.FilterState() != list.Filtering {
				m.state = viewHome
			} else if m.state == viewDetail {
				m.state = viewList
			}
		}
	}

	return m, cmd
}

// View renders the application's UI.
func (m AppModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing..."
	}

	var content string
	var subtitle string
	var hints []components.FooterHint

	switch m.state {
	case viewList:
		subtitle = "Conversation Browser"
		hints = []components.FooterHint{
			{Key: "↑↓", Action: "Nav"},
			{Key: "Enter", Action: "Act"},
			{Key: "/", Action: "Search"},
			{Key: "Esc", Action: "Back"},
		}
		
		selectedUUID := ""
		inDB := false
		if item, ok := m.list.SelectedItem().(ConversationItem); ok {
			selectedUUID = item.UUID
			inDB = item.InDB
		}
		content = views.ListView(m.width, m.height, m.list, selectedUUID, inDB)
	case viewDetail:
		subtitle = "Conversation Details"
		hints = []components.FooterHint{
			{Key: "Esc", Action: "Back"},
		}
		if m.selectedItem != nil {
			content = views.DetailView(m.selectedItem.UUID, m.selectedItem.InDB)
		} else {
			content = "No conversation selected."
		}
	default:
		subtitle = "Database Manager"
		hints = []components.FooterHint{
			{Key: "↑↓", Action: "Nav"},
			{Key: "Enter", Action: "Act"},
			{Key: "Q", Action: "Quit"},
		}
		var currentSnapshot core.DatabaseSnapshot
		if len(m.snapshots) > 0 {
			currentSnapshot = m.snapshots[m.selectedSnapshotIndex]
		}
		content = views.HomeView(m.width, m.height, m.snapshots, m.selectedSnapshotIndex, currentSnapshot)
	}

	return views.Layout(m.width, m.height, subtitle, hints, "", content)
}
