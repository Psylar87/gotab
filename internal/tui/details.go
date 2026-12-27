package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/x/ansi"
)

func relativeTime(delay time.Duration) string {
	minutes := int((delay + time.Minute - 1) / time.Minute)
	switch {
	case minutes <= 1:
		return "in 1 min"
	case minutes < 60:
		return fmt.Sprintf("in %d min", minutes)
	case minutes%60 == 0:
		return fmt.Sprintf("in %dh", minutes/60)
	default:
		return fmt.Sprintf("in %dh %dm", minutes/60, minutes%60)
	}
}

func nextLabel(job *cron.CronJob, t time.Time, width int) string {
	if job.Stopped {
		return "—"
	}
	if job.Schedule == "@reboot" {
		return "At startup"
	}
	if job.Zone.Location == nil {
		return "Invalid zone"
	}
	if t.IsZero() {
		return "—"
	}
	delay := time.Until(t)
	for _, layout := range []string{"Monday, January 2 at 3:04 PM", "Mon Jan 2 3:04 PM", "Jan 2 3:04 PM", "3:04 PM"} {
		label := t.Format(layout)
		if len(label) <= width {
			if delay < 48*time.Hour {
				withDelay := label + " (" + relativeTime(delay) + ")"
				if len(withDelay) <= width {
					return withDelay
				}
			}
			return label
		}
	}
	return "—"
}

func zoneLabel(job *cron.CronJob, next time.Time) string {
	if job.Schedule == "@reboot" {
		return "Not time-based"
	}
	loc := job.Zone.Location
	if loc == nil {
		return "Invalid CRON_TZ"
	}
	if display := job.Zone.Display; display != nil && display.String() != loc.String() {
		return display.String() + " (schedule: " + loc.String() + ")"
	}
	if next.IsZero() {
		next = time.Now().In(loc)
	}
	abbr, _ := next.Zone()
	if loc.String() == abbr || abbr == "" {
		return loc.String()
	}
	return fmt.Sprintf("%s (%s)", loc, abbr)
}

// Convert only after matching the cron expression in the scheduling zone.
func previewNext(job *cron.CronJob, now time.Time) (time.Time, error) {
	next, err := job.NextRunAt(now)
	if job.Zone.Display != nil && !next.IsZero() {
		next = next.In(job.Zone.Display)
	}
	return next, err
}

func nextCell(job *cron.CronJob, width int) string {
	next, err := previewNext(job, time.Now())
	if err != nil {
		return "—"
	}
	if !next.IsZero() {
		abbr, _ := next.Zone()
		if abbr != "" && width-len(abbr)-1 >= 14 {
			return nextLabel(job, next, width-len(abbr)-1) + " " + abbr
		}
	}
	return nextLabel(job, next, width)
}

func (s *styles) jobStatus(stopped bool) string {
	if stopped {
		return s.warning.Render("○ Paused")
	}
	return s.success.Render("● Active")
}

func customPathSummary(path string, width int) string {
	n := strings.Count(path, ":") + 1
	value := "Custom · 1 directory"
	if n > 1 {
		value = fmt.Sprintf("Custom · %d directories", n)
	}
	if ansi.StringWidth(value) > width {
		return "Custom"
	}
	return value
}

func (s *styles) pathSummary(job *cron.CronJob, width int) string {
	value, style := "Inherited", s.text
	if job.PathMismatch {
		value, style = "⚠ Unverified", s.warning
	} else if job.CustomPath != "" {
		value, style = customPathSummary(job.CustomPath, width), s.info
	}
	const hint = "e Inspect"
	if width >= ansi.StringWidth(value)+2+len(hint) {
		return style.Render(value) + "  " + s.key.Render("e") + s.secondary.Render(" Inspect")
	}
	return style.Render(value)
}

func (s *styles) jobDetails(job *cron.CronJob, w, budget int) []string {
	if budget < 3 || w < 24 {
		return nil
	}
	rule := s.border.Render(strings.Repeat("─", w))
	const indent = 11
	width := w - indent
	label := func(text string) string { return s.secondary.Render(fitToWidth(text, indent)) }
	path := label("PATH") + s.pathSummary(job, width)
	if budget < 6 {
		rows := []string{rule, truncateToWidth(terminalText(job.Command), w), path}
		if budget >= 4 {
			rows = append(rows, rule)
		}
		return rows
	}
	top := []string{rule}
	next, err := previewNext(job, time.Now())
	nextText := nextLabel(job, next, width)
	if err != nil {
		nextText = "Invalid schedule"
	}
	bottom := []string{label("Next run") + nextText}
	if budget >= 8 {
		bottom = append(bottom, label("Time zone")+truncateToWidth(terminalText(zoneLabel(job, next)), width))
	}
	if budget >= 9 && job.Zone.Note != "" && job.Schedule != "@reboot" {
		bottom = append(bottom, s.warning.Render(truncateToWidth(terminalText(job.Zone.Note), w)))
	}
	if budget >= 7 {
		bottom = append(bottom, label("Status")+s.jobStatus(job.Stopped))
	}
	if budget >= 10 {
		top = append(top, s.name.Render(truncateToWidth(terminalText(job.Name), w)))
	}
	bottom = append(bottom, rule)
	wrap := func(text string, limit int) []string {
		parts := strings.Split(ansi.Wrap(terminalText(text), width, ""), "\n")
		if len(parts) > limit {
			parts = parts[:limit]
			parts[limit-1] = ansi.Truncate(parts[limit-1], width-1, "") + "…"
		}
		return parts
	}
	available := budget - len(top) - len(bottom) - 1 // Reserve the PATH row.
	if budget >= 13 {
		// Leave room around the details, even for long commands.
		available -= 3
	}
	schedule := wrap(cron.HumanReadable(job.Schedule), min(3, available-1))
	cmd := wrap(job.Command, available-len(schedule))
	spare := budget - len(top) - len(bottom) - 1 - len(cmd) - len(schedule)
	if budget >= 10 && spare >= 2 {
		top = append(top, "")
		spare--
	}
	for i, line := range cmd {
		if i == 0 {
			top = append(top, label("Command")+line)
		} else {
			top = append(top, strings.Repeat(" ", indent)+line)
		}
	}
	top = append(top, path)
	if spare > 0 && budget >= 10 {
		top = append(top, "")
		spare--
	}
	for i, line := range schedule {
		prefix := strings.Repeat(" ", indent)
		if i == 0 {
			prefix = label("Schedule")
		}
		top = append(top, prefix+s.secondary.Render(line))
	}
	if spare >= 2 {
		bottom = append(bottom[:len(bottom)-1], "", rule)
	}
	return append(top, bottom...)
}
