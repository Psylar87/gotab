package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) renderJobForm() string {
	f := &m.form
	p := f.preset
	w, h := m.contentAreaSize()
	highlight := func(id field, value string) string {
		if id == f.active {
			return m.styles.selection.Bold(true).Underline(true).Render(value)
		}
		return value
	}
	lines := []string{
		highlight(name, "Name"), f.inputs[name].View(), "",
		highlight(command, "Command"), f.inputs[command].View(), "",
		highlight(frequency, "Schedule"),
	}
	for i, label := range []string{"Daily", "Hourly", "Weekly", "Monthly", "Custom"} {
		line := "○ " + label
		if cron.Frequency(i) == p.Frequency {
			line = m.styles.selection.Render("◉ " + label)
		}
		lines = append(lines, line)
	}
	lines = append(lines, "")
	switch p.Frequency {
	case cron.Weekly:
		lines = append(lines, "Day         "+highlight(weekday, time.Weekday(p.Weekday).String()))
	case cron.Monthly:
		lines = append(lines, "Day         "+highlight(monthDay, fmt.Sprint(p.MonthDay)))
	}
	mins := highlight(minute, fmt.Sprintf("%02d", p.Minute))
	switch p.Frequency {
	case cron.Hourly:
		lines = append(lines, "Minute      "+mins, "")
	case cron.Custom:
	default:
		lines = append(lines, "Time        "+highlight(hour, fmt.Sprintf("%02d", p.Hour))+":"+mins, "")
	}
	schedule := f.schedule()
	display := terminalText(schedule)
	if p.Frequency == cron.Custom {
		display = f.inputs[expression].View()
	}
	lines = append(lines, highlight(expression, "Expression")+"  "+display)
	problem := f.problem
	if err := cron.ValidateSchedule(schedule); err != nil && problem == "" {
		problem = err.Error()
	}
	if problem != "" {
		lines = append(lines, m.styles.failure.Render(truncateToWidth(terminalText(problem), w)))
	} else {
		description := terminalText(cron.HumanReadable(schedule))
		wrapped := strings.Split(ansi.Wrap(description, w, ""), "\n")
		if len(wrapped) <= 2 {
			lines = append(lines, wrapped...)
		} else {
			lines = append(lines, truncateToWidth(description, w))
		}
	}
	hint := "Tab Next field"
	if f.active >= frequency {
		hint = "↑↓ Change  Tab Next"
	}
	lines = append(lines, "")
	if m.external.changed {
		lines = append(lines, m.styles.pending.Render("External changes detected"))
	}
	for _, line := range wrapSegments([]string{hint, "Enter Save", "Esc Cancel"}, "   ", w) {
		lines = append(lines, m.styles.secondary.Render(line))
	}
	// Collapse blank lines first on short terminals.
	for i := len(lines) - 1; len(lines) > h && i >= 0; i-- {
		if lines[i] == "" {
			lines = append(lines[:i], lines[i+1:]...)
		}
	}
	return strings.Join(lines, "\n")
}
