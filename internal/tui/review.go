package tui

import (
	"fmt"
	"strings"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func changeCount(n int) string {
	if n == 1 {
		return "1 change"
	}
	return fmt.Sprintf("%d changes", n)
}

func (s *styles) changeStyle(kind cron.ChangeKind) (lipgloss.Style, string) {
	switch kind {
	case cron.Added:
		return s.success, "+"
	case cron.Deleted:
		return s.failure, "−"
	case cron.Paused:
		return s.warning, "○"
	case cron.Resumed:
		return s.success, "●"
	default:
		return s.pending, "~"
	}
}

func (s *styles) changeMarker(kind cron.ChangeKind) string {
	style, marker := s.changeStyle(kind)
	return style.Render(marker)
}

func (m *Model) pendingCount() int { return len(m.changes) + len(m.pathChanges) }

func reviewCount(n int, kind string) string {
	label := fmt.Sprintf("%d %s change", n, kind)
	if n != 1 {
		label += "s"
	}
	return label
}

func (m *Model) reviewHeading(w int) string {
	s := m.styles
	if m.external.changed {
		return s.warning.Render(truncateToWidth("External changes detected", w))
	}
	var counts []string
	if n := len(m.pathChanges); n > 0 {
		counts = append(counts, reviewCount(n, "PATH"))
	}
	if n := len(m.changes); n > 0 {
		counts = append(counts, reviewCount(n, "job"))
	}
	summary := strings.Join(counts, " · ")
	const title = "Change Summary"
	if len(title)+2+lipgloss.Width(summary) <= w {
		return s.name.Render(fitToWidth(title, w-lipgloss.Width(summary))) + s.secondary.Render(summary)
	}
	if lipgloss.Width(summary) > w {
		summary = changeCount(m.pendingCount())
	}
	return s.name.Render(summary)
}

func jobState(job cron.CronJob) string {
	if job.Stopped {
		return "Paused"
	}
	return "Active"
}

func (m *Model) layoutReview() {
	w, h := m.contentAreaSize()
	s := m.styles
	rule := s.border.Render(strings.Repeat("─", w))
	indent, labelWidth := "  ", 15
	if w < 48 {
		indent, labelWidth = "", 13
	}
	var lines []string
	var headings, sections []int
	section := func(kind cron.ChangeKind, name, detail string) {
		style, marker := s.changeStyle(kind)
		title := style.Render(marker+" "+string(kind)) + " · " + s.name.Render(environmentValue(name))
		if detail != "" {
			title += strings.Repeat(" ", max(1, w-lipgloss.Width(title)-len(detail))) + s.secondary.Render(detail)
		}
		sections = append(sections, len(lines))
		lines = append(lines, rule)
		lines = append(lines, strings.Split(ansi.Hardwrap(title, w, true), "\n")...)
		headings = append(headings, len(lines))
	}
	add := func(label, value string) {
		for _, part := range pathWrap(value, max(1, w-labelWidth)) {
			lines = append(lines, s.secondary.Render(fitToWidth(indent+label, labelWidth))+part)
			label = ""
		}
	}
	for _, c := range m.pathChanges {
		line := c.After.Line
		if c.Kind == cron.Deleted {
			line = c.Before.Line
		}
		section(c.Kind, "PATH", fmt.Sprintf("Line %d", line))
		value := func(scope cron.PathScope) string {
			if scope.Line == 0 {
				return "System default"
			}
			return "PATH=" + terminalText(scope.Value)
		}
		add("Before", value(c.Before))
		add("After", value(c.After))
		if c.Kind != cron.Deleted {
			add("Affects", jobCount(len(c.After.JobIDs)))
		}
		warnings, notes := pathSafety(c.Before, strings.Split(c.After.Value, ":"), c.Concerns, c.Kind == cron.Deleted)
		for _, warning := range warnings {
			for _, part := range pathWrap("! "+warning, max(1, w-len(indent))) {
				lines = append(lines, indent+s.warning.Render(part))
			}
		}
		for _, note := range notes {
			for _, part := range pathWrap(note, max(1, w-len(indent))) {
				lines = append(lines, indent+s.secondary.Render(part))
			}
		}
	}
	for _, c := range m.changes {
		job := c.After
		if c.Kind == cron.Deleted {
			job = c.Before
		}
		section(c.Kind, job.Name, "")
		if c.Kind == cron.Modified && c.Before.Name != job.Name {
			add("Was named", environmentValue(c.Before.Name))
		}
		state := jobState(job)
		if c.Kind != cron.Added && c.Kind != cron.Deleted && c.Before.Stopped != job.Stopped {
			state = jobState(c.Before) + " → " + state
		}
		add("Status", state)
		if c.Kind == cron.Modified && c.Before.Schedule != job.Schedule {
			add("Old schedule", c.Before.Schedule)
		}
		add("Schedule", job.Schedule)
		if c.Kind == cron.Modified && c.Before.Command != job.Command {
			add("Old command", c.Before.Command)
		}
		add("Command", job.Command)
		if job.PathMismatch {
			add("Job PATH", "⚠ Unverified · full command preserved")
		} else if job.CustomPath != "" {
			if c.Kind == cron.Modified && c.Before.CustomPath != job.CustomPath {
				old := c.Before.CustomPath
				if old == "" {
					old = "Inherited"
				}
				add("Old PATH", old)
			}
			add("Job PATH", job.CustomPath)
			for _, entry := range c.PathConcerns {
				for _, reason := range pathWarnings(entry) {
					for _, part := range pathWrap("! "+entry.Dir+" — "+reason, w-len(indent)) {
						lines = append(lines, indent+s.warning.Render(part))
					}
				}
			}
		} else if c.Kind == cron.Modified && c.Before.CustomPath != "" {
			add("Old PATH", c.Before.CustomPath)
			add("Job PATH", "Inherited")
		}
	}
	// Only add whitespace when it won't force a second page.
	const hint = "Review your changes before saving them to the system crontab."
	spare := h - 3 - len(lines)
	showHint := w >= len(hint) && spare > 0
	if showHint {
		spare--
	}
	if spare >= len(headings) && len(headings) > 0 {
		padded := make([]string, 0, len(lines)+2*len(headings))
		for i, end := range headings {
			if spare >= 2*len(headings) {
				padded = append(padded, "")
			}
			padded = append(padded, lines[sections[i]:end]...)
			padded = append(padded, "")
			next := len(lines)
			if i+1 < len(sections) {
				next = sections[i+1]
			}
			padded = append(padded, lines[end:next]...)
		}
		lines = padded
	}
	if showHint {
		lines = append([]string{s.secondary.Render(hint)}, lines...)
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
		if m.pendingCount() > 0 {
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
	if m.pendingCount() == 0 {
		return "No pending changes.\n\n" + m.styles.secondary.Render("Esc Back")
	}
	all := m.reviewRows
	page := max(1, h-3)
	start := max(0, min(m.reviewOffset, len(all)-page))
	end := min(start+page, len(all))
	keys := []string{}
	if len(all) > page {
		scroll := "↑↓ Scroll"
		if w >= 48 {
			scroll += fmt.Sprintf(" %d–%d/%d", start+1, end, len(all))
		}
		if w < 25 {
			scroll = "↑↓ Move"
		}
		keys = append(keys, scroll)
	}
	if !m.external.changed {
		keys = append(keys, "s Save")
	}
	keys = append(keys, "Esc Back")
	lines := append([]string{m.reviewHeading(w)}, all[start:end]...)
	rule := m.styles.border.Render(strings.Repeat("─", w))
	return strings.Join(append(lines, rule, pathKeys(m.styles, w, keys...)), "\n")
}
