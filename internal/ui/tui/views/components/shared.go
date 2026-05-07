package components

import (
	"fmt"
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/charmbracelet/lipgloss"
)

// Header renders the application header.
func Header(width int, subtitle string) string {
	appName := "AGMERCIUM"
	version := "v2.1.0"

	left := fmt.Sprintf(" %s %s", appName, version)
	right := ""
	if subtitle != "" {
		right = fmt.Sprintf("%s ", subtitle)
	}

	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}

	content := left + strings.Repeat(" ", gap) + right
	return theme.Header.Width(width).Render(content)
}

// FooterHint represents a key-action pair for the footer.
type FooterHint struct {
	Key    string
	Action string
}

// Footer renders the status bar with hints and status message.
func Footer(width int, hints []FooterHint, status string) string {
	var hintParts []string
	for _, h := range hints {
		part := theme.FooterKey.Render(" "+h.Key+" ") + theme.FooterHint.Render(" "+h.Action+" ")
		hintParts = append(hintParts, part)
	}

	hintsContent := strings.Join(hintParts, " ")
	
	// Right-aligned status
	statusPart := ""
	if status != "" {
		statusPart = theme.Footer.Render(" " + status + " ")
	}

	gap := width - lipgloss.Width(hintsContent) - lipgloss.Width(statusPart)
	if gap < 0 {
		gap = 0
	}

	// The background for the whole bar should be SurfaceAlt
	barStyle := lipgloss.NewStyle().Background(theme.Palette.SurfaceAlt).Width(width)
	return barStyle.Render(hintsContent + strings.Repeat(" ", gap) + statusPart)
}
