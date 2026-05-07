package views

import (
	"fmt"
	"strings"

	"github.com/ag-donald/antigravity-database-manager-go/internal/ui/tui/theme"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

// ListView renders the conversation list with a detail panel.
func ListView(width, height int, l list.Model, selectedUUID string, inDB bool) string {
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	
	mainH := height - 2
	if mainH < 0 {
		mainH = 0
	}

	leftWidth := int(float64(width) * 0.55)
	rightWidth := width - leftWidth - 1

	l.SetSize(leftWidth-4, mainH-2) // Subtract padding
	left := lipgloss.NewStyle().Padding(1, 2).Render(l.View())

	// Detail panel
	right := ""
	if selectedUUID != "" {
		right = renderConversationDetail(rightWidth, mainH, selectedUUID, inDB)
	} else {
		right = theme.Muted.Padding(1, 2).Render("No conversation selected.")
	}

	// Combine panes
	var sb strings.Builder
	sep := theme.Dim.Render("│")

	leftLines := strings.Split(left, "\n")
	rightLines := strings.Split(right, "\n")

	for i := 0; i < mainH; i++ {
		lStr := ""
		if i < len(leftLines) {
			lStr = leftLines[i]
		}
		lLen := lipgloss.Width(lStr)
		if lLen < leftWidth {
			lStr += strings.Repeat(" ", leftWidth-lLen)
		} else if lLen > leftWidth {
			lStr = lStr[:leftWidth]
		}

		rStr := ""
		if i < len(rightLines) {
			rStr = rightLines[i]
		}
		rLen := lipgloss.Width(rStr)
		if rLen < rightWidth {
			rStr += strings.Repeat(" ", rightWidth-rLen)
		} else if rLen > rightWidth {
			rStr = rStr[:rightWidth]
		}

		sb.WriteString(lStr + sep + rStr)
		if i < mainH-1 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func renderConversationDetail(w, h int, uuid string, inDB bool) string {
	title := theme.Title.Render("Conversation Details")
	
	statusText := "DISK ONLY (Needs Recovery)"
	statusStyle := theme.Warning
	if inDB {
		statusText = "IN DB (Healthy)"
		statusStyle = theme.Success
	}

	rows := []struct {
		label string
		value string
		style lipgloss.Style
	}{
		{"UUID", uuid, theme.Body},
		{"Status", statusText, statusStyle},
		{"Title", "(Not implemented yet)", theme.Body}, // Need to port extract_existing_metadata
		{"Workspace", "(None)", theme.Body},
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
		value := row.style.Render(" " + row.value)
		detailLines = append(detailLines, label+value)
	}

	return lipgloss.NewStyle().Padding(1, 2).Render(strings.Join(detailLines, "\n"))
}
