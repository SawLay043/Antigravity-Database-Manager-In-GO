package views

import (
	"github.com/charmbracelet/bubbles/list"
)

// ListView renders the conversation list.
func ListView(l list.Model) string {
	return l.View()
}
