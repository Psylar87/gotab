package tui

import (
	"strings"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/lipgloss"
)

func (s *styles) dashboardShortcuts(w int, selected *cron.CronJob) string {
	var layouts [][]string
	if selected != nil {
		// Reserve the extra cell for Resume so the other keys stay put.
		action := "Space Pause "
		if selected.Stopped {
			action = "Space Resume"
		}
		layouts = append(layouts,
			[]string{"↑↓ Move", "n New", "Enter Edit", action, "r Run", "s Save", "t Themes", "? More", "q Quit"},
			[]string{"↑↓ Move", "n New", "Enter Edit", action, "s Save", "? More", "q Quit"},
			[]string{"n New", "Enter Edit", "s Save", "? More", "q Quit"})
	}
	layouts = append(layouts,
		[]string{"n New", "s Save", "t Themes", "? More", "q Quit"},
		[]string{"n New", "s Save", "? More", "q Quit"},
		[]string{"n New", "? More", "q Quit"})

	for _, items := range layouts {
		width := lipgloss.Width(strings.Join(items, " "))
		if width > w {
			continue
		}
		var row strings.Builder
		extra := w - width
		for i, item := range items {
			key, label, _ := strings.Cut(item, " ")
			row.WriteString(s.key.Render(key) + " " + s.secondary.Render(label))
			if i < len(items)-1 {
				gap := extra / (len(items) - 1 - i)
				extra -= gap
				row.WriteString(strings.Repeat(" ", gap+1))
			}
		}
		return row.String()
	}
	return ""
}

func (m *Model) renderHelp(w, h int) string {
	s := m.styles
	keyWidth := min(14, w-16)
	item := func(key, action string) string {
		return s.key.Render(fitToWidth(" "+key, keyWidth)) + action
	}
	var lines []string
	group := func(title string, items ...string) {
		if len(lines) > 0 && h >= 23 {
			lines = append(lines, "")
		}
		lines = append(lines, s.name.Render(title))
		lines = append(lines, items...)
	}
	group("Navigation", item("↑↓ j/k", "Navigate jobs"), item("q", "Quit"))
	group("Job Management",
		item("n", "New job"), item("Enter", "Edit job"), item("Space", "Pause / Resume"),
		item("d", "Delete job"), item("r", "Run now"), item("l", "View logs"), item("e", "Job environment"))
	group("Crontab", item("s", "Save changes"), item("u", "Review changes"),
		item("i", "Reload crontab"), item("b", "Create backup"))
	group("Appearance", item("t", "Change theme"))

	footer := s.key.Render("Esc") + " or " + s.key.Render("?") + " Back"
	visible := h - 1
	if len(lines) > visible {
		footer = s.key.Render("↑↓") + " Scroll  " + footer
	} else if len(lines) < visible {
		lines = append(lines, "")
	}
	m.helpOffset = min(m.helpOffset, max(0, len(lines)-visible))
	end := min(len(lines), m.helpOffset+visible)
	return strings.Join(lines[m.helpOffset:end], "\n") + "\n" + footer
}
