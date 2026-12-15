package tui

import (
	"fmt"
	"strings"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/x/ansi"
)

func changeCount(n int) string {
	if n == 1 {
		return "1 change"
	}
	return fmt.Sprintf("%d changes", n)
}

func changeMarker(kind cron.ChangeKind) string {
	switch kind {
	case cron.Added:
		return StyleSuccess.Render("+")
	case cron.Deleted:
		return StyleError.Render("−")
	case cron.Paused:
		return stylePaused.Render("○")
	case cron.Resumed:
		return StyleInfo.Render("●")
	default:
		return stylePending.Render("~")
	}
}

func (m *Model) layoutReview() {
	w, h := m.contentAreaSize()
	var lines []string
	add := func(label, value string) {
		width := max(1, w-8)
		for _, part := range strings.Split(ansi.Hardwrap(value, width, true), "\n") {
			lines = append(lines, StyleHelp.Render(fitToWidth(label, 8))+part)
			label = ""
		}
	}
	for _, c := range m.changes {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		job := c.After
		if c.Kind == cron.Deleted {
			job = c.Before
		}
		title := changeMarker(c.Kind) + " " + string(c.Kind) + " · " + styleName.Render(environmentValue(job.Name))
		lines = append(lines, strings.Split(ansi.Hardwrap(title, max(1, w), true), "\n")...)
		describe := func(j cron.CronJob) string {
			state := "Active"
			if j.Stopped {
				state = "Paused"
			}
			name := ""
			if c.Kind == cron.Modified && c.Before.Name != c.After.Name {
				name = environmentValue(j.Name) + " · "
			}
			return name + state + " · " + environmentValue(j.Schedule) + " · " + environmentValue(j.Command)
		}
		switch c.Kind {
		case cron.Modified:
			add("Before", describe(c.Before))
			add("After", describe(c.After))
		case cron.Deleted:
			add("Before", describe(job))
		default:
			add("After", describe(job))
		}
	}
	m.reviewRows = lines
	m.reviewOffset = max(0, min(m.reviewOffset, len(lines)-max(1, h-3)))
}

func (m *Model) updateReview(key string) {
	_, h := m.contentAreaSize()
	page := max(1, h-3)
	switch key {
	case "esc", "escape", "u":
		m.CurrentView = ViewList
		return
	case "s":
		if len(m.changes) > 0 {
			prepareSaveConfirm(m)
		}
		return
	case "up", "k":
		m.reviewOffset--
	case "down", "j":
		m.reviewOffset++
	case "pgup":
		m.reviewOffset -= page
	case "pgdown":
		m.reviewOffset += page
	case "home":
		m.reviewOffset = 0
	case "end":
		m.reviewOffset = len(m.reviewRows)
	}
	m.reviewOffset = max(0, min(m.reviewOffset, len(m.reviewRows)-page))
}

func (m *Model) renderReview(w, h int) string {
	if len(m.changes) == 0 {
		return "No pending changes.\n\n" + StyleHelp.Render("Esc Back")
	}
	all := m.reviewRows
	page := max(1, h-3)
	start := max(0, min(m.reviewOffset, len(all)-page))
	end := min(start+page, len(all))
	title := changeCount(len(m.changes))
	help := "s Save   Esc Back"
	if m.external.changed {
		title = "External changes detected"
		help = "Esc Back"
	}
	if len(all) > page {
		title += fmt.Sprintf("  %d–%d/%d", start+1, end, len(all))
		if w >= 30 {
			help = "↑↓ Scroll   " + help
		} else {
			help = "↑↓  " + help
		}
	}
	lines := append([]string{stylePending.Render(title)}, all[start:end]...)
	return strings.Join(append(lines, "", StyleHelp.Render(help)), "\n")
}
