package views

import (
	"fmt"
)

// HomeView returns the rendered string for the Home view.
func HomeView() string {
	return fmt.Sprintf("Welcome to Antigravity Database Manager\n\nThis is the Home view.")
}
