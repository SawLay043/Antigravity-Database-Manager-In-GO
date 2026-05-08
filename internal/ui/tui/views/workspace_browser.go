package views

import (
	"fmt"
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/db"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/charmbracelet/lipgloss"
)

// WorkspaceBrowserView renders a diagnostic report of all workspaces.
func WorkspaceBrowserView(width, height int, diagnostics []db.WorkspaceDiagnostic) string {
	if len(diagnostics) == 0 {
		return lipgloss.NewStyle().Padding(2, 4).Render(theme.Muted.Render("No workspaces found in the database."))
	}

	var lines []string
	
	header := theme.Header.Render(fmt.Sprintf(" %-40s | %-10s | %-12s ", "Workspace Path", "Status", "Convs"))
	lines = append(lines, header, theme.Muted.Render(strings.Repeat("-", lipgloss.Width(header))))

	missingCount := 0
	for _, d := range diagnostics {
		status := theme.Success.Render("ONLINE")
		if !d.ExistsOnDisk {
			status = theme.Error.Render("MISSING")
			missingCount++
		} else if !d.IsAccessible {
			status = theme.Warning.Render("LOCKED")
		}

		path := d.DecodedPath
		if len(path) > 40 {
			path = "..." + path[len(path)-37:]
		}

		row := fmt.Sprintf(" %-40s | %-10s | %-12d ", path, status, len(d.BoundConversations))
		lines = append(lines, theme.Body.Render(row))
	}

	// Add summary footer
	lines = append(lines, "")
	summary := fmt.Sprintf(" Total: %d | Missing: %d ", len(diagnostics), missingCount)
	lines = append(lines, theme.Footer.Render(summary))

	content := strings.Join(lines, "\n")
	return lipgloss.NewStyle().Padding(1, 2).Render(content)
}
