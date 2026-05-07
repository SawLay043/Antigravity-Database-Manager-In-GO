package views

import (
	"fmt"
)

// DetailView renders the details of a selected conversation.
func DetailView(uuid string, inDB bool) string {
	status := "DISK ONLY (Needs Recovery)"
	if inDB {
		status = "IN DB (Healthy)"
	}
	
	return fmt.Sprintf(
		"Conversation Details\n\n"+
			"UUID:   %s\n"+
			"Status: %s\n\n"+
			"Actions:\n"+
			"• [R] Run Recovery for this item\n"+
			"• [D] Delete from disk\n\n"+
			"Press 'esc' to return to list.",
		uuid,
		status,
	)
}
