package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *Model) renderLogs() string {
	var b strings.Builder
	contentWidth, contentHeight := m.contentAreaSize()
	if contentWidth < 20 || contentHeight < 6 {
		return StyleInfo.Render("Terminal too small. Please enlarge the window.")
	}

	lineStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(mochaText)).Background(lipgloss.Color(mochaBase))

	logLines := make([]string, 0)
	if m.LogsContent != "" {
		trimmed := strings.TrimRight(m.LogsContent, "\n")
		for _, line := range strings.Split(trimmed, "\n") {
			logLines = append(logLines, truncateToWidth(line, contentWidth))
		}
	} else {
		logLines = append(logLines, truncateToWidth("No logs available", contentWidth))
	}

	helpLines := wrapSegments([]string{"Esc: Back"}, " | ", contentWidth)
	maxLogLines := contentHeight - (1 + len(helpLines))
	if maxLogLines < 1 {
		maxLogLines = 1
	}
	if len(logLines) > maxLogLines {
		logLines = logLines[len(logLines)-maxLogLines:]
	}

	for i, line := range logLines {
		b.WriteString(lineStyle.Render(line))
		if i < len(logLines)-1 {
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	for _, line := range helpLines {
		b.WriteString("\n" + StyleHelp.Render(line))
	}

	return b.String()
}

func (m *Model) renderConfirm() string {
	var b strings.Builder
	contentWidth, _ := m.contentAreaSize()

	b.WriteString(StyleFormField.Width(contentWidth).Render(m.ConfirmMessage) + "\n\n")
	helpLines := wrapSegments(strings.Split("Enter: Confirm | Esc: Cancel", " | "), " | ", contentWidth)
	for i, line := range helpLines {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(StyleHelp.Render(line))
	}

	return b.String()
}
