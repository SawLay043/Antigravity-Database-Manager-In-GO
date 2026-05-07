package views

import (
	"fmt"
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/charmbracelet/lipgloss"
)

// DetailView renders the details of a selected conversation.
func DetailView(uuid string, inDB bool) string {
	title := theme.Title.Render("Conversation Details")
	
	statusText := "DISK ONLY (Needs Recovery)"
	statusStyle := theme.Warning
	if inDB {
		statusText = "IN DB (Healthy)"
		statusStyle = theme.Success
	}

	rows := []struct {
		label string
		value string
		style lipgloss.Style
	}{
		{"UUID", uuid, theme.Body},
		{"Status", statusText, statusStyle},
	}

	maxLabelLen := 0
	for _, row := range rows {
		if len(row.label) > maxLabelLen {
			maxLabelLen = len(row.label)
		}
	}

	var detailLines []string
	detailLines = append(detailLines, title, "")
	for _, row := range rows {
		label := theme.Muted.Render(fmt.Sprintf("  %-*s:", maxLabelLen+1, row.label))
		value := row.style.Render(" " + row.value)
		detailLines = append(detailLines, label+value)
	}

	detailLines = append(detailLines, "", theme.Emphasis.Render("  Actions:"),
		theme.Body.Render(fmt.Sprintf("  %s [R] Run Recovery for this item", theme.Icons.Pointer)),
		theme.Body.Render(fmt.Sprintf("  %s [D] Delete from disk", theme.Icons.Pointer)),
		"",
		theme.Muted.Render("  Press 'esc' to return to list."),
	)

	content := strings.Join(detailLines, "\n")
	return lipgloss.NewStyle().Padding(1, 2).Render(content)
}
