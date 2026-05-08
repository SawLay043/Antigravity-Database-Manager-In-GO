package views

import (
	"fmt"
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/charmbracelet/lipgloss"
)

// MergeWizardView renders the database comparison and merge interface.
func MergeWizardView(width, height int, step int, diff core.MergeDiff, strategy string, confirmed bool) string {
	var lines []string
	
	lines = append(lines, theme.Title.Render("Database Merge Wizard"), "")

	switch step {
	case 0: // Source Selection
		lines = append(lines, theme.Header.Render("Step 1: Select Source Database"), "")
		lines = append(lines, theme.Body.Render("Use the file browser to select a .vscdb file to merge into the current database."))
		lines = append(lines, "", theme.Muted.Render("Press [Enter] to browse..."))

	case 1: // Diff Preview
		lines = append(lines, theme.Header.Render("Step 2: Diff Preview"), "")
		summary := fmt.Sprintf("Source: %d convs | Target: %d convs", diff.SourceTotal, diff.TargetTotal)
		lines = append(lines, theme.Subtitle.Render(summary), "")

		lines = append(lines, 
			fmt.Sprintf("  %s %s", theme.Success.Render("+"), theme.Body.Render(fmt.Sprintf("%d to add (Unique to source)", len(diff.SourceOnly)))),
			fmt.Sprintf("  %s %s", theme.Emphasis.Render("~"), theme.Body.Render(fmt.Sprintf("%d to update (Shared UUIDs)", len(diff.Shared)))),
			fmt.Sprintf("  %s %s", theme.Muted.Render("-"), theme.Body.Render(fmt.Sprintf("%d to skip (Unique to target)", len(diff.TargetOnly)))),
			"",
		)
		lines = append(lines, theme.Muted.Render("Press [Tab] to change strategy, [Enter] to continue..."))

	case 2: // Confirmation
		lines = append(lines, theme.Header.Render("Step 3: Confirmation"), "")
		stratText := "ADD ONLY (Safe)"
		if strategy == "overwrite" {
			stratText = "OVERWRITE (Aggressive)"
		}
		lines = append(lines, theme.Emphasis.Render("  Strategy: "+stratText), "")
		lines = append(lines, "")

		if !confirmed {
			lines = append(lines, theme.Warning.Render("  PRESS [ENTER] TO EXECUTE MERGE"), theme.Muted.Render("  (A safety backup will be created)"))
		} else {
			lines = append(lines, theme.Success.Render("  MERGE COMPLETE!"), theme.Muted.Render("  Press [Esc] to return to Home."))
		}
	}

	content := strings.Join(lines, "\n")
	return lipgloss.NewStyle().Padding(1, 4).Render(content)
}
