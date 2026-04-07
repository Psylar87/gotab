package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *Model) renderLogs() string {
	var b strings.Builder
	lineStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(mochaText)).Background(lipgloss.Color(mochaBase)).Width(tableRowWidth)

	b.WriteString(StyleTitle.Render("Job Logs") + "\n\n")

	if m.LogsContent != "" {
		trimmed := strings.TrimRight(m.LogsContent, "\n")
		for _, line := range strings.Split(trimmed, "\n") {
			b.WriteString(lineStyle.Render(line) + "\n")
		}
	} else {
		b.WriteString(lineStyle.Render(StyleInfo.Render("No logs available")))
	}

	b.WriteString("\n\n")
	b.WriteString(StyleHelp.Render("Esc: Back"))

	return b.String()
}

func (m *Model) renderConfirm() string {
	var b strings.Builder

	b.WriteString(StyleTitle.Render("Confirm Action") + "\n\n")
	b.WriteString(StyleFormField.Render(m.ConfirmMessage) + "\n\n")
	b.WriteString(StyleHelp.Render("Enter: Confirm | Esc: Cancel"))

	return b.String()
}
