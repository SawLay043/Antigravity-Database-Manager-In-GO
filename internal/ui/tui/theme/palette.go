package theme

import "github.com/charmbracelet/lipgloss"

// Palette defines the curated dark theme colors.
var Palette = struct {
	Primary     lipgloss.Color
	Accent      lipgloss.Color
	Highlight   lipgloss.Color
	Success     lipgloss.Color
	Warning     lipgloss.Color
	Error       lipgloss.Color
	Info        lipgloss.Color
	Surface     lipgloss.Color
	SurfaceAlt  lipgloss.Color
	SurfaceHL   lipgloss.Color
	Overlay     lipgloss.Color
	Text        lipgloss.Color
	TextMuted   lipgloss.Color
	TextDim     lipgloss.Color
	TextBright  lipgloss.Color
	Border      lipgloss.Color
	BorderFocus lipgloss.Color
}{
	Primary:     lipgloss.Color("#00D2D2"),
	Accent:      lipgloss.Color("#64B4FF"),
	Highlight:   lipgloss.Color("#00FFD2"),
	Success:     lipgloss.Color("#50DC64"),
	Warning:     lipgloss.Color("#F0B428"),
	Error:       lipgloss.Color("#F04646"),
	Info:        lipgloss.Color("#64A0FF"),
	Surface:     lipgloss.Color("#1E2028"),
	SurfaceAlt:  lipgloss.Color("#282C37"),
	SurfaceHL:   lipgloss.Color("#00505A"),
	Overlay:     lipgloss.Color("#14161E"),
	Text:        lipgloss.Color("#E6E8F0"),
	TextMuted:   lipgloss.Color("#808494"),
	TextDim:     lipgloss.Color("#505464"),
	TextBright:  lipgloss.Color("#FFFFFF"),
	Border:      lipgloss.Color("#3C4050"),
	BorderFocus: lipgloss.Color("#00B4BE"),
}
