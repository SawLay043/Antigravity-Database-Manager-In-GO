package views

import (
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/views/components"
	"github.com/charmbracelet/lipgloss"
)

// Layout wraps the given content with a consistent header and footer.
func Layout(width, height int, subtitle string, hints []components.FooterHint, status string, content string) string {
	header := components.Header(width, subtitle)
	footer := components.Footer(width, hints, status)
	
	// Calculate body height (header is 1 line, footer is 1 line)
	bodyHeight := height - 2
	if bodyHeight < 0 {
		bodyHeight = 0
	}

	bodyStyle := lipgloss.NewStyle().
		Background(theme.Palette.Surface).
		Foreground(theme.Palette.Text).
		Width(width).
		Height(bodyHeight)

	body := bodyStyle.Render(content)
	
	return header + "\n" + body + "\n" + footer
}
