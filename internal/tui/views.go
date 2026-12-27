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
		limit = 88
	case ViewThemes:
		limit = 48
	case ViewAdd, ViewEdit:
		limit = 66
	case ViewEnvironment, ViewChanges, ViewPaths:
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
		title = "New Job"
		if m.CurrentView == ViewEdit {
			title = "Edit Job"
		}
		body = m.renderJobForm()
	case ViewLogs:
		title, body = "Job Logs", m.logs.render(m.styles, w)
	case ViewConfirm:
		title, body = "Confirm Action", m.renderConfirm()
	case ViewConflict:
		title, body = "External Changes", m.renderConflict()
	case ViewHelp:
		title, body = "Keyboard Shortcuts", m.renderHelp(w, h)
	case ViewThemes:
		title, body = m.renderThemes(w, h)
	case ViewPaths:
		title, body = m.paths.render(m.styles, w, h)
	case ViewEnvironment:
		title, body = "Job Environment", m.environment.render(m.styles, w, h)
	case ViewChanges:
		title, body = "Pending Changes", m.renderReview(w, h)
	default:
		title, body = "gotab", m.renderList()
	}
	return title, body, lipgloss.Height(body) <= h
}

func (m *Model) View() string {
	s := m.styles
	w, _ := m.contentAreaSize()
	title, body, visible := m.panel()
	if !visible {
		message := s.info.Render(truncateToWidth("Enlarge terminal to continue", m.Width))
		return s.renderer.Place(m.Width, m.Height, lipgloss.Left, lipgloss.Top, message, s.whitespace...)
	}
	panel := s.frame(title, body, w)
	screen := s.renderer.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, panel, s.whitespace...)
	if m.news != nil {
		return m.overlayNews(screen)
	}
	return screen
}

func (s *styles) frame(title, body string, w int) string {
	lines := []string{s.border.Render("╭─ ") + s.name.Render(title) + s.border.Render(" "+strings.Repeat("─", w+1-lipgloss.Width(title))+"╮")}
	side := s.border.Render("│")
	spacer := side + s.base.Render(strings.Repeat(" ", w+4)) + side
	lines = append(lines, spacer)
	rowStyle := s.rowStyle()
	for _, line := range strings.Split(body, "\n") {
		line = ansi.Truncate(strings.ReplaceAll(line, "\t", " "), w, "")
		line = rowStyle.Replace(line)
		lines = append(lines, side+s.text.Render("  "+line+strings.Repeat(" ", max(0, w-lipgloss.Width(line)))+"  ")+side)
	}
	lines = append(lines, spacer, s.border.Render("╰"+strings.Repeat("─", w+4)+"╯"))
	return strings.Join(lines, "\n")
}
