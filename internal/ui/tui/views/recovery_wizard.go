package views

import (
	"fmt"
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/charmbracelet/lipgloss"
)

// RecoveryWizardView renders the multi-phase recovery pipeline status.
func RecoveryWizardView(width, height int, currentPhase int, phases []string, results string, animFrame string, confirmed bool) string {
	var lines []string
	
	lines = append(lines, theme.Title.Render("Enterprise Recovery Pipeline"), "")

	if !confirmed {
		lines = append(lines, theme.Header.Render("Step 1: Confirmation"), "")
		lines = append(lines, theme.Body.Render("This will scan the 'conversations' and 'brain' directories to rebuild the database indices from raw artifacts."))
		lines = append(lines, "")
		lines = append(lines, theme.Warning.Render("  PRESS [ENTER] TO START RECOVERY"), theme.Muted.Render("  (A safety backup will be created automatically)"))
		lines = append(lines, "", theme.Muted.Render("  Press [Esc] to cancel."))
	} else {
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
			lines = append(lines, "", theme.Muted.Render("Press [Esc] to return to Home."))
		}
	}

	content := strings.Join(lines, "\n")
	return lipgloss.NewStyle().Padding(1, 4).Render(content)
}
