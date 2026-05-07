package views

import (
	"fmt"
	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
)

// HomeView returns the rendered string for the Home view.
func HomeView(snapshot core.DatabaseSnapshot) string {
	return fmt.Sprintf(
		"Welcome to the Antigravity Database Manager.\n\n"+
			"Environment Summary:\n"+
			"• Database Path: %s\n"+
			"• Conversations: %d\n"+
			"• Titled: %d\n"+
			"• Workspaces: %d",
		snapshot.Path,
		snapshot.ConversationCount,
		snapshot.TitledCount,
		snapshot.WorkspaceCount,
	)
}
