package tui

import "strings"

func (m *Model) renderConfirm() string {
	var b strings.Builder
	contentWidth, _ := m.contentAreaSize()

	b.WriteString(m.styles.text.Width(contentWidth).Render(terminalText(m.ConfirmMessage)) + "\n\n")
	helpLines := wrapSegments(strings.Split("Enter: Confirm | Esc: Cancel", " | "), " | ", contentWidth)
	for i, line := range helpLines {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(m.styles.secondary.Render(line))
	}

	return b.String()
}
