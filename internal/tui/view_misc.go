package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) renderLogs() string {
	var b strings.Builder
	contentWidth, contentHeight := m.contentAreaSize()
	if contentWidth < 20 || contentHeight < 6 {
		return StyleInfo.Render("Terminal too small. Please enlarge the window.")
	}

	lineStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(mochaText)).Background(lipgloss.Color(mochaBase))

	logLines := []string{"No logs available"}
	if m.LogsContent != "" {
		trimmed := strings.TrimRight(m.LogsContent, "\n")
		logLines = strings.Split(trimmed, "\n")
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
		b.WriteString(lineStyle.Render(ansi.Truncate(terminalText(line), contentWidth, "...")))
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

	b.WriteString(StyleFormField.Width(contentWidth).Render(terminalText(m.ConfirmMessage)) + "\n\n")
	helpLines := wrapSegments(strings.Split("Enter: Confirm | Esc: Cancel", " | "), " | ", contentWidth)
	for i, line := range helpLines {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(StyleHelp.Render(line))
	}

	return b.String()
}
