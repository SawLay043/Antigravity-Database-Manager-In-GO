package tui

import (
	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
	"github.com/ag-donald/antigravity-database-manager-go/internal/db"
	"github.com/ag-donald/antigravity-database-manager-go/internal/env"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/views"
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
		return "✓ " + i.UUID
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
	Snapshot      core.DatabaseSnapshot
	Conversations []string
}

// performScan runs the database scan and returns a tea.Cmd.
func performScan() tea.Cmd {
	return func() tea.Msg {
		dbPath := env.GetAntigravityDBPath()
		snapshot, err := db.ScanDatabase(dbPath, "CURRENT", true)

		// Discover conversations
		convsDir := env.GetAntigravityConversationsDir()
		uuids, _ := core.DiscoverConversations(convsDir)

		if err != nil {
			return ScanResultMsg{
				Snapshot:      core.DatabaseSnapshot{Error: err.Error()},
				Conversations: uuids,
			}
		}
		return ScanResultMsg{
			Snapshot:      snapshot,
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
	state        viewState
	snapshot     core.DatabaseSnapshot
	list         list.Model
	selectedItem *ConversationItem
}

// InitialModel returns the initial state of the application.
func InitialModel() AppModel {
	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Conversations"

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
		m.snapshot = msg.Snapshot

		dbUUIDs := make(map[string]bool)
		for _, u := range msg.Snapshot.ConversationUUIDs {
			dbUUIDs[u] = true
		}

		items := make([]list.Item, len(msg.Conversations))
		for i, uuid := range msg.Conversations {
			items[i] = ConversationItem{
				UUID: uuid,
				InDB: dbUUIDs[uuid],
			}
		}
		m.list.SetItems(items)
		return m, nil

	case tea.WindowSizeMsg:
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
	var content string
	switch m.state {
	case viewList:
		content = views.ListView(m.list)
	case viewDetail:
		if m.selectedItem != nil {
			content = views.DetailView(m.selectedItem.UUID, m.selectedItem.InDB)
		} else {
			content = "No conversation selected."
		}
	default:
		content = views.HomeView(m.snapshot)
	}
	return views.Layout(content)
}
