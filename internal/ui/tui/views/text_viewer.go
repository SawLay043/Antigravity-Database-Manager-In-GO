package views

import (
	"fmt"
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/charmbracelet/lipgloss"
)

// TextViewerView renders a scrollable text pane for raw payloads.
func TextViewerView(width, height int, title string, contentLines []string, scrollOffset int) string {
	var lines []string
	
	lines = append(lines, theme.Title.Render(title), "")

	maxRows := height - 6 // Space for header and footer
	if maxRows < 1 {
		maxRows = 1
	}

	start := scrollOffset
	if start >= len(contentLines) && len(contentLines) > 0 {
		start = len(contentLines) - 1
	}
	if start < 0 {
		start = 0
	}

	end := start + maxRows
	if end > len(contentLines) {
		end = len(contentLines)
	}

	for i := start; i < end; i++ {
		line := contentLines[i]
		lines = append(lines, theme.Body.Render(line))
	}

	// Pad with empty lines if content is short
	for len(lines) < maxRows+2 {
		lines = append(lines, "")
	}

	// Calculate progress
	progress := 0
	if len(contentLines) > 0 {
		if end == len(contentLines) {
			progress = 100
		} else {
			progress = (start * 100) / len(contentLines)
		}
	}
	
	footer := theme.Footer.Render(fmt.Sprintf(" %d%% ", progress))
	lines = append(lines, "", footer)

	content := strings.Join(lines, "\n")
	return lipgloss.NewStyle().Padding(1, 2).Render(content)
}
