package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) contentAreaSize() (int, int) {
	w, h := m.Width, m.Height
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

// Use the same fit check for rendering and input, including wrapped prompts.
func (m *Model) panel() (title, body string, visible bool) {
	w, h := m.contentAreaSize()
	if w < 24 || h < 6 {
		return "", "", false
	}
	switch m.CurrentView {
	case ViewAdd, ViewEdit:
		title = "Create Job"
		if m.CurrentView == ViewEdit {
			title = "Edit Job"
		}
		body = m.renderJobForm()
	case ViewLogs:
		title, body = "Job Logs", m.logs.render(w)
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
	return title, body, lipgloss.Height(body) <= h
}

func (m *Model) View() string {
	w, _ := m.contentAreaSize()
	title, body, visible := m.panel()
	if !visible {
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
