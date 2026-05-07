package components

import (
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/charmbracelet/lipgloss"
)

// ActionMenu represents a modal menu for selecting actions.
type ActionMenu struct {
	Title    string
	Items    []string
	Selected int
	Width    int
}

// Render renders the ActionMenu as an overlay.
func (m ActionMenu) Render(totalWidth, totalHeight int) string {
	menuWidth := 40
	if m.Width > 0 {
		menuWidth = m.Width
	}

	var sb strings.Builder
	sb.WriteString(theme.Title.Render(" " + m.Title + " ") + "\n\n")

	for i, item := range m.Items {
		if i == m.Selected {
			sb.WriteString(theme.Cursor.Render(" "+theme.Icons.Pointer+" ") + theme.Selected.Render(" "+item+" ") + "\n")
		} else {
			sb.WriteString("   " + theme.Body.Render(item) + "\n")
		}
	}

	menuContent := sb.String()
	
	// Create a border/box for the menu
	menuBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Palette.Primary).
		Padding(1, 2).
		Width(menuWidth).
		Render(menuContent)

	// Center the menu in the screen
	return lipgloss.Place(totalWidth, totalHeight, lipgloss.Center, lipgloss.Center, menuBox)
}
