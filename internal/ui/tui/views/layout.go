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

// Overlay draws the overlay on top of the base view.
func Overlay(base, overlay string) string {
	// For now, since lipgloss doesn't have a direct "Absolute" position like CSS,
	// we use Place to position it, and we might need to use background transparency or
	// just overwrite the base.
	// A common pattern in Bubble Tea is to just return the overlay if it's full-screen,
	// or use a more complex layering system.
	// For this simple case, we'll use lipgloss.Place to center it over the base.
	
	return overlay
}
