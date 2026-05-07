package views

import (
	"fmt"
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/core"
	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/charmbracelet/lipgloss"
)

// HomeView returns the rendered string for the Home view.
func HomeView(width, height int, snapshots []core.DatabaseSnapshot, selectedIndex int, current core.DatabaseSnapshot) string {
	// Body height is height - 2 (header/footer)
	mainH := height - 2
	if mainH < 0 {
		mainH = 0
	}

	leftWidth := int(float64(width) * 0.55)
	rightWidth := width - leftWidth - 1 // -1 for separator

	left := renderDBTable(leftWidth, mainH, snapshots, selectedIndex)
	right := renderDBDetail(rightWidth, mainH, current)

	// Combine panes with a separator
	var sb strings.Builder
	sep := theme.Dim.Render("│")

	leftLines := strings.Split(left, "\n")
	rightLines := strings.Split(right, "\n")

	for i := 0; i < mainH; i++ {
		l := ""
		if i < len(leftLines) {
			l = leftLines[i]
		}
		// Pad l to leftWidth
		lLen := lipgloss.Width(l)
		if lLen < leftWidth {
			l += strings.Repeat(" ", leftWidth-lLen)
		} else if lLen > leftWidth {
			l = l[:leftWidth] // Should use truncate but keep it simple for now
		}

		r := ""
		if i < len(rightLines) {
			r = rightLines[i]
		}
		// Pad r to rightWidth
		rLen := lipgloss.Width(r)
		if rLen < rightWidth {
			r += strings.Repeat(" ", rightWidth-rLen)
		} else if rLen > rightWidth {
			r = r[:rightWidth]
		}

		sb.WriteString(l + sep + r)
		if i < mainH-1 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func renderDBTable(w, h int, snapshots []core.DatabaseSnapshot, selected int) string {
	var lines []string
	lines = append(lines, theme.Dim.Render(strings.Repeat("─", w)))
	header := fmt.Sprintf("  #  %-20s %-9s %-5s", "Label", "Size", "Conv")
	lines = append(lines, theme.Header.Width(w).Render(header))
	lines = append(lines, theme.Dim.Render(strings.Repeat("─", w)))

	for i, snap := range snapshots {
		label := snap.Label
		if snap.IsCurrent {
			label = "* " + label
		}
		if len(label) > 20 {
			label = label[:17] + "..."
		}

		size := fmt.Sprintf("%.1f MB", float64(snap.SizeBytes)/(1024*1024))
		row := fmt.Sprintf("%3d  %-20s %9s %5d", i, label, size, snap.ConversationCount)

		if i == selected {
			prefix := theme.Cursor.Render(" "+theme.Icons.Pointer+" ")
			lines = append(lines, prefix+theme.Selected.Width(w-3).Render(row))
		} else {
			lines = append(lines, "   "+theme.Body.Width(w-3).Render(row))
		}
	}

	return strings.Join(lines, "\n")
}

func renderDBDetail(w, h int, snap core.DatabaseSnapshot) string {
	if snap.Path == "" {
		return theme.Muted.Padding(1, 2).Render("No database selected.")
	}

	title := theme.Title.Render("Database Summary")
	
	rows := []struct {
		label string
		value string
	}{
		{"Path", snap.Path},
		{"Size", fmt.Sprintf("%.1f MB", float64(snap.SizeBytes)/(1024*1024))},
		{"Conversations", fmt.Sprintf("%d", snap.ConversationCount)},
		{"JSON Entries", fmt.Sprintf("%d", snap.JSONEntryCount)},
		{"Titled", fmt.Sprintf("%d", snap.TitledCount)},
		{"Workspaces", fmt.Sprintf("%d", snap.WorkspaceCount)},
	}

	maxLabelLen := 0
	for _, row := range rows {
		if len(row.label) > maxLabelLen {
			maxLabelLen = len(row.label)
		}
	}

	var detailLines []string
	detailLines = append(detailLines, title, "")
	for _, row := range rows {
		label := theme.Muted.Render(fmt.Sprintf("  %-*s:", maxLabelLen+1, row.label))
		value := theme.Body.Render(" " + row.value)
		detailLines = append(detailLines, label+value)
	}

	return lipgloss.NewStyle().Padding(1, 2).Render(strings.Join(detailLines, "\n"))
}
