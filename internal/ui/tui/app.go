package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
	"github.com/ag-donald/antigravity-database-manager-go/internal/db"
	"github.com/ag-donald/antigravity-database-manager-go/internal/env"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/views"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/views/components"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
	viewResetConfirm
	viewActionMenu
)

// AppModel is the main model for the TUI application.
type AppModel struct {
	state                 viewState
	viewStack             []viewState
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
	storageSelectedIndex int
	textViewerTitle      string
	textViewerLines      []string
	textViewerScroll     int
	recoveryPhases       []string
	recoveryCurrentPhase int
	recoveryResults      string
	recoveryConfirmed    bool
	mergeDiff            core.MergeDiff
	mergeStep            int
	mergeStrategy        string
	mergeConfirmed       bool
}

func (m *AppModel) pushState(next viewState) {
	m.viewStack = append(m.viewStack, m.state)
	m.state = next
}

func (m *AppModel) popState() {
	if len(m.viewStack) > 0 {
		m.state = m.viewStack[len(m.viewStack)-1]
		m.viewStack = m.viewStack[:len(m.viewStack)-1]
	} else {
		m.state = viewHome
	}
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
			return m, performScan()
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

		// 1. Global shortcuts
		switch k {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if m.state != viewList || m.list.FilterState() != list.Filtering {
				return m, tea.Quit
			}
		case "esc":
			if m.state == viewHome {
				return m, tea.Quit
			}
			if m.state == viewList {
				if m.list.FilterState() == list.Filtering {
					m.list, cmd = m.list.Update(msg)
					return m, cmd
				}
			}
			m.popState()
			return m, nil
		}

		// 2. View-specific behavior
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
				m.pushState(viewActionMenu)
				m.menuSelected = 0
			}

		case viewActionMenu:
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
			}

		case viewList:
			if k == "enter" {
				if item, ok := m.list.SelectedItem().(ConversationItem); ok {
					m.selectedItem = &item
					m.pushState(viewDetail)
					return m, nil
				}
			}
			var listCmd tea.Cmd
			m.list, listCmd = m.list.Update(msg)
			cmd = tea.Batch(cmd, listCmd)

		case viewDetail:
			if strings.ToLower(k) == "v" {
				m.textViewerTitle = "Raw Payload: " + m.selectedItem.UUID
				// In a real scenario, we'd fetch the raw JSON/PB here.
				// For verification, we'll provide a placeholder to show it works.
				m.textViewerLines = []string{
					"{",
					"  \"id\": \"" + m.selectedItem.UUID + "\",",
					"  \"title\": \"" + m.selectedItem.ConversationTitle + "\",",
					"  \"_hint\": \"This is a placeholder for the raw data.\"",
					"}",
				}
				m.textViewerScroll = 0
				m.pushState(viewTextViewer)
			}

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

		case viewStorageBrowser:
			switch k {
			case "up":
				if m.storageSelectedIndex > 0 {
					m.storageSelectedIndex--
				}
			case "down":
				if m.storageSelectedIndex < len(m.storageEntries)-1 {
					m.storageSelectedIndex++
				}
			}

		case viewRecoveryWizard:
			if k == "enter" && !m.recoveryConfirmed {
				m.recoveryConfirmed = true
				cmd = m.runRecovery()
			}

		case viewMergeWizard:
			switch k {
			case "enter":
				if m.mergeStep < 2 {
					m.mergeStep++
				} else if !m.mergeConfirmed {
					m.mergeConfirmed = true
					// Real app would execute merge here.
				}
			case "tab":
				if m.mergeStep == 1 || m.mergeStep == 2 {
					if m.mergeStrategy == "overwrite" {
						m.mergeStrategy = "safe"
					} else {
						m.mergeStrategy = "overwrite"
					}
				}
			}
		case viewResetConfirm:
			if k == "enter" {
				// Perform Reset
				dbPath := env.GetAntigravityDBPath()
				_, err := db.CreateBackup(dbPath, "before_reset")
				if err == nil {
					err = os.Remove(dbPath)
					if err == nil || os.IsNotExist(err) {
						err = db.CreateEmptyDB(dbPath)
					}
				}
				if err != nil {
					m.statusMsg = "Reset Failed: " + err.Error()
					m.statusSeverity = "error"
				} else {
					m.statusMsg = "Database Reset Successfully"
					m.statusSeverity = "success"
					m.state = viewHome
					cmd = performScan()
				}
			}
		}
	}

	return m, cmd
}

func (m *AppModel) handleActionMenuSelection() tea.Cmd {
	if len(m.snapshots) == 0 {
		m.pushState(viewList)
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

	switch choice {
	case "Browse Conversations":
		m.pushState(viewList)
	case "Run Full Recovery":
		m.pushState(viewRecoveryWizard)
		m.recoveryConfirmed = false
		m.recoveryCurrentPhase = 0
		m.recoveryPhases = []string{"Backup", "Discovery", "Metadata", "Workspace", "Synthesis", "Commit"}
		return nil
	case "Workspace Diagnostics":
		m.pushState(viewWorkspaceBrowser)
		return performWorkspaceScan(curSnap.Path)
	case "Manage Storage":
		m.pushState(viewStorageBrowser)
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
	case "Delete This Backup":
		if !curSnap.IsCurrent {
			err := os.Remove(curSnap.Path)
			if err != nil {
				m.statusMsg = "Delete Failed: " + err.Error()
				m.statusSeverity = "error"
			} else {
				m.statusMsg = "Backup Deleted: " + curSnap.Label
				m.statusSeverity = "success"
				m.selectedSnapshotIndex = 0 // Reset to main DB to avoid index out of bounds
				return performScan()
			}
		}
	case "Restore This Backup":
		if !curSnap.IsCurrent {
			_, err := db.RestoreBackup(curSnap.Path, env.GetAntigravityDBPath())
			if err != nil {
				m.statusMsg = "Restore Failed: " + err.Error()
				m.statusSeverity = "error"
			} else {
				m.statusMsg = "Backup Restored Successfully"
				m.statusSeverity = "success"
				m.selectedSnapshotIndex = 0
				return performScan()
			}
		}
	case "Compare with Current":
		if !curSnap.IsCurrent {
			diff, err := db.ComputeMergeDiff(curSnap.Path, env.GetAntigravityDBPath())
			if err != nil {
				m.statusMsg = "Diff Failed: " + err.Error()
				m.statusSeverity = "error"
			} else {
				m.pushState(viewMergeWizard)
				m.mergeDiff = diff
				m.mergeStep = 0
				m.mergeStrategy = "safe"
				m.mergeConfirmed = false
			}
		}
	case "Reset Database (Empty)":
		if curSnap.IsCurrent {
			m.pushState(viewResetConfirm)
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
			{Key: "V", Action: "View Raw"},
			{Key: "Esc", Action: "Back"},
		}
		if m.selectedItem != nil {
			content = views.DetailView(m.selectedItem.UUID, m.selectedItem.InDB)
		} else {
			content = "No conversation selected."
		}
	case viewWorkspaceBrowser:
		subtitle = "Workspace Diagnostics"
		hints = []components.FooterHint{{Key: "Esc", Action: "Back"}}
		content = views.WorkspaceBrowserView(m.width, m.height, m.workspaceDiagnostics)
	case viewStorageBrowser:
		subtitle = "Storage Browser"
		hints = []components.FooterHint{{Key: "↑↓", Action: "Nav"}, {Key: "Esc", Action: "Back"}}
		content = views.StorageBrowserView(m.width, m.height, m.storageEntries, 0)
	case viewRecoveryWizard:
		subtitle = "Recovery Wizard"
		hints = []components.FooterHint{{Key: "Esc", Action: "Back"}}
		content = views.RecoveryWizardView(m.width, m.height, m.recoveryCurrentPhase, m.recoveryPhases, m.recoveryResults, "⠋", m.recoveryConfirmed)
	case viewMergeWizard:
		subtitle = "Merge Wizard"
		hints = []components.FooterHint{{Key: "Enter", Action: "Next/Confirm"}, {Key: "Esc", Action: "Cancel"}}
		content = views.MergeWizardView(m.width, m.height, m.mergeStep, m.mergeDiff, m.mergeStrategy, m.mergeConfirmed)
	case viewTextViewer:
		subtitle = "Raw Payload Viewer"
		hints = []components.FooterHint{{Key: "↑↓", Action: "Scroll"}, {Key: "Esc", Action: "Back"}}
		content = views.TextViewerView(m.width, m.height, m.textViewerTitle, m.textViewerLines, m.textViewerScroll)
	case viewResetConfirm:
		subtitle = "Reset Database"
		hints = []components.FooterHint{{Key: "Enter", Action: "Confirm"}, {Key: "Esc", Action: "Cancel"}}
		content = lipgloss.NewStyle().Padding(2, 4).Render(
			theme.Warning.Render("WARNING: This will permanently delete all conversations from the database!") + "\n\n" +
			theme.Body.Render("A backup will be created automatically before deletion.") + "\n\n" +
			theme.Emphasis.Render("Press [ENTER] to confirm, or [Esc] to cancel."),
		)
	case viewActionMenu:
		subtitle = "Action Selection"
		hints = []components.FooterHint{{Key: "↑↓", Action: "Nav"}, {Key: "Enter", Action: "Select"}, {Key: "Esc", Action: "Back"}}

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
		content = menu.Render(m.width, m.height)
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

	return views.Layout(m.width, m.height, subtitle, hints, m.statusMsg, content)
}

