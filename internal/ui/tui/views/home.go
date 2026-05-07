package views

import (
	"fmt"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
)

// HomeView returns the rendered string for the Home view.
func HomeView() string {
	title := theme.Title.Render("Antigravity Database Manager")
	subtitle := theme.Subtitle.Render("Go Edition")
	
	return fmt.Sprintf("%s\n%s\n\nThis is the Home view.", title, subtitle)
}
