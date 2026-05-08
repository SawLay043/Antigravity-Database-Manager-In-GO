package tui

import (
	"fmt"
	"path/filepath"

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
	Conversations []core.ConversationEntry
}

type LoadWorkspaceMsg []db.WorkspaceDiagnostic
type LoadStorageMsg []core.StorageEntry
type RecoveryProgressMsg struct {
	Phase int
	Result string
	Done bool
}
type MergeDiffMsg core.MergeDiff

// performScan runs the database scan and returns a tea.Cmd.
func performScan() tea.Cmd {
	return func() tea.Msg {
		dbPath := env.GetAntigravityDBPath()
		snapshots := db.ScanAll(dbPath)

		// Discover conversations with full metadata
		convs, _ := db.ListConversations(dbPath)

		return ScanResultMsg{
			Snapshots:     snapshots,
			Conversations: convs,
		}
	}
}

func performWorkspaceScan(dbPath string) tea.Cmd {
	return func() tea.Msg {
		diags, _ := db.AnalyzeWorkspaces(dbPath)
		return LoadWorkspaceMsg(diags)
	}
}

func performStorageLoad() tea.Cmd {
	return func() tea.Msg {
		path := filepath.Join(env.GetAntigravityUserDataDir(), core.STORAGE_FILENAME)
		data, _ := core.ReadStorage(path)
		entries := core.FlattenKeys(data, "")
		return LoadStorageMsg(entries)
	}
}

func (m *AppModel) runRecovery() tea.Cmd {
	m.recoveryPhases = []string{"Backup", "Discovery", "Metadata", "Workspace", "Synthesis", "Commit"}
	m.recoveryCurrentPhase = 0
	
	return func() tea.Msg {
		dbPath := env.GetAntigravityDBPath()
		convsDir := env.GetAntigravityConvsDir()
		brainDir := env.GetAntigravityBrainDir()
		
		res, err := db.RunRecoveryPipeline(dbPath, convsDir, brainDir)
		if err != nil {
			return RecoveryProgressMsg{Done: true, Result: "Error: " + err.Error()}
		}
		
		summary := fmt.Sprintf("Recovered %d conversations, mapped %d workspaces.", res.ConversationsRebuilt, res.WorkspacesMapped)
		return RecoveryProgressMsg{Phase: 6, Result: summary, Done: true}
	}
}

// ViewState represents the different views in the TUI.
type viewState int

const (
	viewHome viewState = iota
	viewList
	viewDetail
	viewWorkspaceBrowser
	viewStorageBrowser
	viewRecoveryWizard
	viewMergeWizard
	viewTextViewer
)

type overlayState int

const (
	overlayNone overlayState = iota
	overlayActionMenu
)

// AppModel is the main model for the TUI application.
type AppModel struct {
	state                 viewState
	overlay               overlayState
	menuSelected          int
	snapshots             []core.DatabaseSnapshot
	selectedSnapshotIndex int
	allConversations      []core.ConversationEntry
	list                  list.Model
	selectedItem          *ConversationItem
	width                 int
	height                int
	statusMsg             string
	statusSeverity        string

	// Advanced View Data
	workspaceDiagnostics []db.WorkspaceDiagnostic
	storageEntries       []core.StorageEntry
	textViewerTitle      string
	textViewerLines      []string
	textViewerScroll     int
	recoveryPhases       []string
	recoveryCurrentPhase int
	recoveryResults      string
	mergeDiff            core.MergeDiff
	mergeStrategy        string
	mergeConfirmed       bool
}

func (m *AppModel) updateListItems() {
	if len(m.snapshots) == 0 {
		return
	}
	
	items := make([]list.Item, len(m.allConversations))
	for i, c := range m.allConversations {
		items[i] = ConversationItem{
			UUID:              c.UUID,
			ConversationTitle: c.Title,
			InDB:              true, // ListConversations returns items in DB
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
		m.allConversations = msg.Conversations
		m.updateListItems()
		return m, nil

	case LoadWorkspaceMsg:
		m.workspaceDiagnostics = msg
		return m, nil

	case LoadStorageMsg:
		m.storageEntries = msg
		return m, nil

	case RecoveryProgressMsg:
		m.recoveryCurrentPhase = msg.Phase
		if msg.Done {
			m.recoveryResults = msg.Result
		}
		return m, nil

	case MergeDiffMsg:
		m.mergeDiff = core.MergeDiff(msg)
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width, msg.Height-10) // Leave space for layout

	case tea.KeyMsg:
		k := msg.String()

		// 1. Overlay handling
		if m.overlay == overlayActionMenu {
			switch k {
			case "up":
				if m.menuSelected > 0 {
					m.menuSelected--
				}
			case "down":
				maxItems := 5 // Default for CURRENT (0-indexed)
				if len(m.snapshots) > 0 && !m.snapshots[m.selectedSnapshotIndex].IsCurrent {
					maxItems = 3
				}
				if m.menuSelected < maxItems {
					m.menuSelected++
				}
			case "enter":
				return m, m.handleActionMenuSelection()
			case "esc", "q":
				m.overlay = overlayNone
			}
			return m, nil
		}

		// 2. Global shortcuts
		switch k {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if m.state != viewList || m.list.FilterState() != list.Filtering {
				return m, tea.Quit
			}
		case "esc":
			if m.state == viewDetail || m.state == viewWorkspaceBrowser || m.state == viewStorageBrowser || m.state == viewRecoveryWizard || m.state == viewMergeWizard || m.state == viewTextViewer {
				m.state = viewList
				if m.state == viewWorkspaceBrowser || m.state == viewStorageBrowser || m.state == viewRecoveryWizard || m.state == viewMergeWizard {
					m.state = viewHome
				}
				return m, nil
			}
			if m.state == viewList {
				if m.list.FilterState() == list.Filtering {
					m.list, cmd = m.list.Update(msg)
					return m, cmd
				}
				m.state = viewHome
				return m, nil
			}
			if m.state == viewHome {
				return m, tea.Quit
			}
		}

		// 3. View-specific behavior
		switch m.state {
		case viewHome:
			switch k {
			case "up":
				if m.selectedSnapshotIndex > 0 {
					m.selectedSnapshotIndex--
					m.updateListItems()
				}
			case "down":
				if m.selectedSnapshotIndex < len(m.snapshots)-1 {
					m.selectedSnapshotIndex++
					m.updateListItems()
				}
			case "l", "enter":
				m.overlay = overlayActionMenu
				m.menuSelected = 0
			}

		case viewList:
			if k == "enter" {
				if item, ok := m.list.SelectedItem().(ConversationItem); ok {
					m.selectedItem = &item
					m.state = viewDetail
					return m, nil
				}
			}
			var listCmd tea.Cmd
			m.list, listCmd = m.list.Update(msg)
			cmd = tea.Batch(cmd, listCmd)

		case viewTextViewer:
			switch k {
			case "up":
				if m.textViewerScroll > 0 {
					m.textViewerScroll--
				}
			case "down":
				if m.textViewerScroll < len(m.textViewerLines)-1 {
					m.textViewerScroll++
				}
			}
		}
	}

	return m, cmd
}

func (m *AppModel) handleActionMenuSelection() tea.Cmd {
	if len(m.snapshots) == 0 {
		m.state = viewList
		m.overlay = overlayNone
		return nil
	}
	curSnap := m.snapshots[m.selectedSnapshotIndex]
	items := []string{"Browse Conversations", "Run Full Recovery", "Create Backup", "Workspace Diagnostics", "Manage Storage", "Reset Database (Empty)"}
	if !curSnap.IsCurrent {
		items = []string{"Browse Conversations", "Restore This Backup", "Compare with Current", "Delete This Backup"}
	}

	if m.menuSelected >= len(items) {
		return nil
	}

	choice := items[m.menuSelected]
	m.overlay = overlayNone

	switch choice {
	case "Browse Conversations":
		m.state = viewList
	case "Run Full Recovery":
		m.state = viewRecoveryWizard
		return m.runRecovery()
	case "Workspace Diagnostics":
		m.state = viewWorkspaceBrowser
		return performWorkspaceScan(curSnap.Path)
	case "Manage Storage":
		m.state = viewStorageBrowser
		return performStorageLoad()
	case "Create Backup":
		path, err := db.CreateBackup(curSnap.Path, "manual")
		if err != nil {
			m.statusMsg = "Backup Failed: " + err.Error()
			m.statusSeverity = "error"
		} else {
			m.statusMsg = "Backup Created: " + filepath.Base(path)
			m.statusSeverity = "success"
			return performScan()
		}
	}
	return nil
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

	view := views.Layout(m.width, m.height, subtitle, hints, m.statusMsg, content)

	// Render Overlays
	if m.overlay == overlayActionMenu {
		curSnap := m.snapshots[m.selectedSnapshotIndex]
		items := []string{"Browse Conversations", "Run Full Recovery", "Create Backup", "Workspace Diagnostics", "Manage Storage", "Reset Database (Empty)"}
		if !curSnap.IsCurrent {
			items = []string{"Browse Conversations", "Restore This Backup", "Compare with Current", "Delete This Backup"}
		}
		menu := components.ActionMenu{
			Title:    curSnap.Label,
			Items:    items,
			Selected: m.menuSelected,
		}
		view = views.Overlay(view, menu.Render(m.width, m.height))
	}

	return view
}
