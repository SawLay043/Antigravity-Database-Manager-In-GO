package views

import (
	"fmt"
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/charmbracelet/lipgloss"
)

// RecoveryWizardView renders the multi-phase recovery pipeline status.
func RecoveryWizardView(width, height int, currentPhase int, phases []string, results string, animFrame string) string {
	var lines []string
	
	lines = append(lines, theme.Title.Render("Enterprise Recovery Pipeline"), "")

	for i, name := range phases {
		marker := theme.Muted.Render("  [ ]")
		style := theme.Muted
		
		if i < currentPhase {
			marker = theme.Success.Render(fmt.Sprintf("  [%s]", theme.Icons.Check))
			style = theme.Success
		} else if i == currentPhase {
			marker = theme.Emphasis.Render(fmt.Sprintf("  [%s]", animFrame))
			style = theme.Emphasis
		}

		lines = append(lines, fmt.Sprintf("%s %s", marker, style.Render(name)))
	}

	if results != "" {
		lines = append(lines, "", theme.Header.Render("Results:"), theme.Body.Render(results))
	}

	content := strings.Join(lines, "\n")
	return lipgloss.NewStyle().Padding(1, 4).Render(content)
}
