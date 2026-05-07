package views

import (
	"fmt"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
)

// Layout wraps the given content with a consistent header and footer.
func Layout(content string) string {
	header := theme.Title.Render("Antigravity Database Manager")
	footer := theme.Subtitle.Render("q: quit • l: list • esc: back")
	
	return fmt.Sprintf("%s\n\n%s\n\n%s", header, content, footer)
}
