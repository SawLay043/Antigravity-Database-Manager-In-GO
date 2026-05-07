package theme

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Typography Hierarchy
	Header = lipgloss.NewStyle().
		Foreground(Palette.TextBright).
		Background(Palette.Primary).
		Bold(true)

	Subheader = lipgloss.NewStyle().
			Foreground(Palette.Text).
			Background(Palette.SurfaceAlt)

	Title = lipgloss.NewStyle().
		Foreground(Palette.Primary).
		Bold(true)

	Subtitle = lipgloss.NewStyle().
			Foreground(Palette.TextMuted)

	Body = lipgloss.NewStyle().
		Foreground(Palette.Text)

	Muted = lipgloss.NewStyle().
		Foreground(Palette.TextMuted)

	Dim = lipgloss.NewStyle().
		Foreground(Palette.TextDim)

	Emphasis = lipgloss.NewStyle().
			Foreground(Palette.TextBright).
			Bold(true)

	// Interactive Elements
	Selected = lipgloss.NewStyle().
			Foreground(Palette.TextBright).
			Background(Palette.SurfaceHL).
			Bold(true)

	Cursor = lipgloss.NewStyle().
		Foreground(Palette.Primary).
		Bold(true)

	// Status
	Success = lipgloss.NewStyle().
		Foreground(Palette.Success).
		Bold(true)

	Warning = lipgloss.NewStyle().
		Foreground(Palette.Warning).
		Bold(true)

	Error = lipgloss.NewStyle().
		Foreground(Palette.Error).
		Bold(true)

	Info = lipgloss.NewStyle().
		Foreground(Palette.Info)

	// Borders
	BorderStyle = lipgloss.NewStyle().
			Foreground(Palette.Border)

	BorderFocus = lipgloss.NewStyle().
			Foreground(Palette.BorderFocus).
			Bold(true)

	// Footer / StatusBar
	Footer = lipgloss.NewStyle().
		Foreground(Palette.Text).
		Background(Palette.SurfaceAlt)

	FooterHint = lipgloss.NewStyle().
			Foreground(Palette.TextMuted).
			Background(Palette.SurfaceAlt)

	FooterKey = lipgloss.NewStyle().
			Foreground(Palette.Primary).
			Background(Palette.SurfaceAlt).
			Bold(true)
)
