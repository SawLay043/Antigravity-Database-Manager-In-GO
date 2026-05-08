package views

import (
	"fmt"
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/charmbracelet/lipgloss"
)

// StorageBrowserView renders the flattened storage.json keys.
func StorageBrowserView(width, height int, entries []core.StorageEntry, selectedIndex int) string {
	if len(entries) == 0 {
		return lipgloss.NewStyle().Padding(2, 4).Render(theme.Muted.Render("Storage is empty or could not be read."))
	}

	var lines []string
	
	header := theme.Header.Render(fmt.Sprintf(" %-40s | %-10s | %-30s ", "Key", "Type", "Value Preview"))
	lines = append(lines, header, theme.Muted.Render(strings.Repeat("-", lipgloss.Width(header))))

	for i, e := range entries {
		key := e.Key
		if len(key) > 40 {
			key = "..." + key[len(key)-37:]
		}

		typeStyle := theme.Body
		switch e.ValueType {
		case "object", "array":
			typeStyle = theme.Emphasis
		case "bool", "number":
			typeStyle = theme.Success
		case "null":
			typeStyle = theme.Muted
		}

		row := fmt.Sprintf(" %-40s | %-10s | %-30s ", key, typeStyle.Render(e.ValueType), e.ValuePreview)
		
		rowStyle := theme.Body
		if i == selectedIndex {
			rowStyle = theme.Selected
		}
		
		lines = append(lines, rowStyle.Render(row))
	}

	// Add help footer
	lines = append(lines, "")
	footer := fmt.Sprintf(" %s Edit | %s Delete | %s Back ", 
		theme.FooterKey.Render("Enter"),
		theme.FooterKey.Render("Del"),
		theme.FooterKey.Render("Esc"))
	lines = append(lines, theme.Footer.Render(footer))

	content := strings.Join(lines, "\n")
	return lipgloss.NewStyle().Padding(1, 2).Render(content)
}
