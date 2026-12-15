package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) contentAreaSize() (int, int) {
	w, h := m.Width, m.Height
	if w == 0 || h == 0 {
		w, h = 84, 26
	}
	limit := 96
	switch m.CurrentView {
	case ViewList:
		limit = 116
	case ViewAdd, ViewEdit:
		limit = 44
	case ViewEnvironment, ViewChanges:
		limit = 72
	case ViewConfirm, ViewHelp, ViewConflict:
		limit = 56
	}
	return max(1, min(limit, w-6)), max(1, h-4)
}

func (m *Model) View() string {
	w, h := m.contentAreaSize()
	var title, body string
	switch m.CurrentView {
	case ViewAdd, ViewEdit:
		title = "Create Job"
		if m.CurrentView == ViewEdit {
			title = "Edit Job"
		}
		body = m.renderJobForm()
	case ViewLogs:
		title, body = "Job Logs", m.renderLogs()
	case ViewConfirm:
		title, body = "Confirm Action", m.renderConfirm()
	case ViewConflict:
		title, body = "External Changes", m.renderConflict()
	case ViewHelp:
		title, body = "Keyboard Shortcuts", renderHelp(w)
	case ViewEnvironment:
		title, body = "Job Environment", m.environment.render(w, h)
	case ViewChanges:
		title, body = "Pending Changes", m.renderReview(w, h)
	default:
		title, body = "gotab", m.renderList()
	}
	if w < 24 || h < 6 || lipgloss.Height(body) > h {
		return StyleInfo.Render(truncateToWidth("Enlarge terminal to continue", m.Width))
	}
	lines := []string{styleBorder.Render("╭─ ") + styleName.Render(title) + styleBorder.Render(" "+strings.Repeat("─", w+1-lipgloss.Width(title))+"╮")}
	side := styleBorder.Render("│")
	spacer := side + baseStyle.Render(strings.Repeat(" ", w+4)) + side
	lines = append(lines, spacer)
	for _, line := range strings.Split(body, "\n") {
		line = ansi.Truncate(strings.ReplaceAll(line, "\t", " "), w, "")
		lines = append(lines, side+StyleFormField.Render("  "+line+strings.Repeat(" ", max(0, w-lipgloss.Width(line)))+"  ")+side)
	}
	lines = append(lines, spacer, styleBorder.Render("╰"+strings.Repeat("─", w+4)+"╯"))
	panel := strings.Join(lines, "\n")
	return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, panel,
		lipgloss.WithWhitespaceBackground(lipgloss.Color(mochaBase)))
}
