package tui

import (
	"strings"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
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
			[]string{"↑↓ Move", "n New", "Enter Edit", action, "r Run", "l Logs", "s Save", "? More", "q Quit"},
			[]string{"↑↓ Move", "n New", "Enter Edit", action, "s Save", "? More", "q Quit"},
			[]string{"n New", "Enter Edit", "s Save", "? More", "q Quit"})
	}
	layouts = append(layouts,
		[]string{"n New", "s Save", "? More", "q Quit"},
		[]string{"n New", "? More", "q Quit"})

	for _, items := range layouts {
		width := lipgloss.Width(strings.Join(items, " "))
		if width > w {
			continue
		}
		for i, item := range items {
			key, label, _ := strings.Cut(item, " ")
			items[i] = s.key.Render(key) + " " + s.secondary.Render(label)
		}
		return spreadShortcuts(w, items)
	}
	return ""
}

// Distribute spare cells between shortcuts, keeping the outer keys aligned.
func spreadShortcuts(w int, items []string) string {
	space := w
	for _, item := range items {
		space -= lipgloss.Width(item)
	}
	var row strings.Builder
	for i, item := range items {
		if i > 0 {
			gap := max(1, space/(len(items)-i))
			row.WriteString(strings.Repeat(" ", gap))
			space -= gap
		}
		row.WriteString(item)
	}
	return row.String()
}

func (m *Model) renderHelp(w, h int) string {
	s := m.styles
	keyWidth := min(14, w-16)
	item := func(key, action string) string {
		return s.key.Render(fitToWidth(" "+key, keyWidth)) + action
	}
	var lines []string
	group := func(title string, items ...string) {
		if len(lines) > 0 && h >= 25 {
			lines = append(lines, "")
		}
		lines = append(lines, s.name.Render(title))
		lines = append(lines, items...)
	}
	if h <= 20 && w >= 40 {
		group("Navigation", item("↑↓ j/k", "Navigate jobs")+"    "+s.key.Render("q")+" Quit")
	} else {
		group("Navigation", item("↑↓ j/k", "Navigate jobs"), item("q", "Quit"))
	}
	jobs := []string{
		item("n", "New job"), item("Enter", "Edit job"), item("Space", "Pause / Resume"),
		item("d", "Delete job"), item("r", "Run now"), item("l", "View logs")}
	group("Job Management", jobs...)
	group("Environment", item("e", "Job environment"), item("p", "PATH Manager"))
	group("Crontab", item("s", "Save changes"), item("u", "Review changes"),
		item("i", "Reload crontab"), item("b", "Create backup"))
	themeAction := "Change theme"
	if s.renderer.ColorProfile() == termenv.ANSI {
		themeAction = "View theme"
	}
	if h <= 20 && w >= 40 {
		group("Appearance", item("t", themeAction)+"    "+s.key.Render("w")+" What's New")
	} else {
		group("Appearance", item("t", themeAction), item("w", "What's New"))
	}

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
