package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const formIndent = 14

func (m *Model) renderJobForm() string {
	w, h := m.contentAreaSize()
	s := m.styles
	details := []string{m.formInput(name, "Name", w), m.formInput(command, "Command", w)}
	if job := m.form.original; job != nil && h >= 12 {
		if job.PathMismatch {
			details = append(details, m.formLabel("PATH", false)+s.warning.Render(truncateToWidth("⚠ Unverified PATH override", w-formIndent)))
		} else if job.CustomPath != "" {
			details = append(details, m.formLabel("Job PATH", false)+truncateToWidth(terminalText(job.CustomPath), w-formIndent))
		}
	}
	schedule := m.scheduleRows(w, h)
	footer := []string{m.formKeys(w)}
	if m.external.changed {
		footer = append([]string{s.pending.Render(truncateToWidth("External changes detected", w))}, footer...)
	}
	// Keep the focused control, validation and footer visible in short splits.
	room := h - len(details) - len(schedule) - len(footer)
	preview := m.previewRows(w, room)
	spare := room - len(preview)
	// Budget three headings, two dividers, then spacing around each section.
	const headings, dividers, afterTitles, beforeRules = 3, 5, 9, 11
	var lines []string
	section := func(title string, rows []string) {
		if len(lines) > 0 && spare >= dividers {
			if spare >= beforeRules {
				lines = append(lines, "")
			}
			lines = append(lines, s.border.Render(strings.Repeat("─", w)))
		}
		if spare >= headings {
			lines = append(lines, s.name.Render(title))
			if spare >= afterTitles {
				lines = append(lines, "")
			}
		}
		lines = append(lines, rows...)
	}
	section("Job Details", details)
	section("Schedule", schedule)
	section("Preview", preview)
	if len(lines)+len(footer) < h {
		lines = append(lines, "")
	}
	return strings.Join(append(lines, footer...), "\n")
}

func (m *Model) formLabel(label string, active bool) string {
	if active {
		return m.styles.selection.Bold(true).Render("▸ " + fitToWidth(label, formIndent-2))
	}
	return m.styles.secondary.Render("  " + fitToWidth(label, formIndent-2))
}

func (m *Model) formInput(id field, label string, w int) string {
	in := m.form.inputs[id]
	active := m.form.active == id
	prefix := m.formLabel(label, active)
	if id == expression && in.Value() == "" {
		in.Placeholder = "Enter a cron expression or shortcut"
		in.PlaceholderStyle = m.styles.secondary
		if !active {
			return prefix + in.PlaceholderStyle.Render(truncateToWidth(in.Placeholder, w-formIndent))
		}
	}
	if !active {
		return prefix + truncateToWidth(terminalText(in.Value()), w-formIndent)
	}
	in.TextStyle = m.styles.selection.Bold(true)
	in.Cursor.Style = m.styles.selection
	return prefix + in.View()
}

func (m *Model) scheduleRows(w, h int) []string {
	s, f := m.styles, &m.form
	p := f.preset
	var options []string
	for i, label := range []string{"Daily", "Hourly", "Weekly", "Monthly", "Reboot", "Custom"} {
		if cron.Frequency(i) == p.Frequency {
			options = append(options, s.selection.Bold(true).Render("◉ "+label))
		} else {
			options = append(options, s.secondary.Render("○ "+label))
		}
	}
	gap := "   "
	if w < 64 {
		gap = "  "
	}
	rows := wrapSegments(options, gap, w-2)
	if h < 14 && len(rows) > 1 {
		rows = []string{"‹ " + options[p.Frequency] + " ›"}
	}
	for i, row := range rows {
		prefix := "  "
		if f.active == frequency && strings.Contains(row, "◉") {
			prefix = s.selection.Render("▸ ")
		}
		rows[i] = prefix + row
	}
	if h >= 22 {
		rows = append(rows, "")
	}
	value := func(id field, text string) string {
		if f.active == id {
			return s.selection.Bold(true).Underline(true).Render(text)
		}
		return text
	}
	switch p.Frequency {
	case cron.Reboot:
		return rows
	case cron.Custom:
		return append(rows, m.formInput(expression, "Expression", w))
	case cron.Weekly:
		rows = append(rows, m.formLabel("Day", f.active == weekday)+value(weekday, time.Weekday(p.Weekday).String()))
	case cron.Monthly:
		rows = append(rows, m.formLabel("Day", f.active == monthDay)+value(monthDay, fmt.Sprint(p.MonthDay)))
	}
	mins := value(minute, fmt.Sprintf("%02d", p.Minute))
	if p.Frequency == cron.Hourly {
		return append(rows, m.formLabel("Minute", f.active == minute)+mins)
	}
	clock := value(hour, fmt.Sprintf("%02d", p.Hour)) + ":" + mins
	label := "Time"
	switch f.active {
	case hour:
		label = "Time (hr)"
	case minute:
		label = "Time (min)"
	}
	return append(rows, m.formLabel(label, f.active == hour || f.active == minute)+clock)
}

func (m *Model) previewRows(w, room int) []string {
	s, f := m.styles, &m.form
	job := cron.CronJob{Schedule: f.schedule(), Zone: f.zone}
	job.Stopped = f.original != nil && f.original.Stopped
	problem := f.problem
	if job.Schedule == "" && problem == "" {
		examples := "Examples: */15 * * * * (every 15 minutes) or @reboot (at startup)"
		if w < len(examples) {
			examples = "*/15 * * * * or @reboot"
		}
		return []string{s.secondary.Render(truncateToWidth(examples, w))}
	}
	if err := cron.ValidateSchedule(job.Schedule); err != nil && problem == "" {
		problem = err.Error()
	}
	if problem != "" {
		return []string{s.failure.Render(truncateToWidth("! "+terminalText(problem), w))}
	}
	indent := formIndent
	if w < 46 {
		indent = 0
	}
	width := w - indent
	var rows []string
	add := func(label, text string, style lipgloss.Style) {
		prefix := ""
		if indent > 0 {
			prefix = m.formLabel(label, false)
		}
		rows = append(rows, prefix+style.Render(truncateToWidth(terminalText(text), width)))
	}
	showNote := job.Zone.Note != "" && job.Schedule != "@reboot"
	// Reserve the next run and zone before adding longer descriptions.
	budget := room - 2
	if showNote && room >= 3 {
		budget--
	}
	if f.preset.Frequency != cron.Custom && budget >= 2 {
		add("Expression", job.Schedule, s.key)
		budget--
	}
	description := terminalText(cron.HumanReadable(job.Schedule))
	parts := strings.Split(ansi.Wrap(description, width, ""), "\n")
	if len(parts) == 2 && budget >= 2 {
		add("Schedule", parts[0], s.text)
		add("", parts[1], s.text)
	} else if budget > 0 {
		add("Schedule", description, s.text)
	}
	next, err := previewNext(&job, time.Now())
	switch {
	case job.Stopped:
		add("Next run", "Paused", s.warning)
	case err != nil || (next.IsZero() && job.Schedule != "@reboot" && job.Zone.Location != nil):
		add("Next run", "No upcoming run found", s.warning)
	case job.Zone.Location == nil && job.Schedule != "@reboot":
		add("Next run", "Invalid zone", s.failure)
	default:
		add("Next run", nextLabel(&job, next, width), s.success)
	}
	if room >= 2 {
		add("Time zone", zoneLabel(&job, next), s.text)
	}
	if showNote && room >= 3 {
		rows = append(rows, s.warning.Render(truncateToWidth(terminalText(job.Zone.Note), w)))
	}
	if job.Schedule == "@reboot" {
		note := "Some systems also run this job when cron restarts.\nThe network may not be ready yet."
		parts := strings.Split(ansi.Wrap(note, w, ""), "\n")
		if len(rows)+len(parts) <= room {
			for _, part := range parts {
				rows = append(rows, s.secondary.Render(part))
			}
		}
	}
	return rows
}

func (m *Model) formKeys(w int) string {
	key := m.styles.key.Render
	hints := []string{key("Shift+Tab") + " Previous"}
	switch m.form.active {
	case frequency:
		hints = []string{key("←→") + " Frequency"}
	case weekday:
		hints = []string{key("↑↓") + " Change day"}
	case monthDay, hour, minute:
		hints = []string{key("↑↓") + " Change", key("0–9") + " Type"}
	}
	next, save, cancel := key("Tab")+" Next", key("Enter")+" Save", key("Esc")+" Cancel"
	if m.form.active == frequency && m.form.preset.Frequency == cron.Custom {
		next = key("Tab") + " Edit expression"
	}
	items := append([]string{next}, hints...)
	items = append(items, save, cancel)
	if lipgloss.Width(strings.Join(items, "   ")) <= w {
		return spreadShortcuts(w, items)
	}
	if m.form.active >= frequency && w >= 31 {
		arrows := "↑↓"
		if m.form.active == frequency {
			arrows = "←→"
		}
		return spreadShortcuts(w, []string{key(arrows), key("Tab"), save, cancel})
	}
	if compact := []string{next, save, cancel}; lipgloss.Width(strings.Join(compact, "   ")) <= w {
		return spreadShortcuts(w, compact)
	}
	return spreadShortcuts(w, []string{key("Tab"), save, key("Esc") + " Back"})
}
