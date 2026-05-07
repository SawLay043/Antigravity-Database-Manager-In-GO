package theme

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Title is the style for main headings.
	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4")).
		Padding(0, 1)

	// Subtitle is the style for subheadings.
	Subtitle = lipgloss.NewStyle().
			Italic(true).
			Foreground(lipgloss.Color("#7D7D7D"))
)
