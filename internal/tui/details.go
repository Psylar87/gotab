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

func nextLabel(job *cron.CronJob, width int) string {
	if job.Stopped {
		return "—"
	}
	if job.Schedule == "@reboot" {
		return "At startup"
	}
	t, err := cron.NextRun(job.Schedule)
	if err != nil || t.IsZero() {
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

func jobDetails(job *cron.CronJob, w, budget int) []string {
	if budget < 3 || w < 24 {
		return nil
	}
	rule := styleBorder.Render(strings.Repeat("─", w))
	if budget < 6 {
		return []string{rule, truncateToWidth(job.Command, w), rule}
	}
	const indent = 11
	width := w - indent
	label := func(s string) string { return StyleHelp.Render(fitToWidth(s, indent)) }
	status := StyleSuccess.Render("● Active")
	if job.Stopped {
		status = stylePaused.Render("○ Paused")
	}
	top := []string{rule}
	bottom := []string{label("Next run") + nextLabel(job, width), label("Status") + status, rule}
	if budget >= 10 {
		top = append(top, styleName.Render(truncateToWidth(job.Name, w)))
	}
	if budget >= 13 {
		top = append(top, "")
		bottom = append(bottom[:2], "", rule, "")
	}
	wrap := func(text string, limit int) []string {
		parts := strings.Split(ansi.Wrap(strings.ReplaceAll(text, "\t", " "), width, ""), "\n")
		if len(parts) > limit {
			parts = parts[:limit]
			parts[limit-1] = ansi.Truncate(parts[limit-1], width-1, "") + "…"
		}
		return parts
	}
	available := budget - len(top) - len(bottom)
	schedule := wrap(cron.HumanReadable(job.Schedule), min(3, available-1))
	cmd := wrap(job.Command, available-len(schedule))
	for i, line := range cmd {
		if i == 0 {
			top = append(top, label("Command")+line)
		} else {
			top = append(top, strings.Repeat(" ", indent)+line)
		}
	}
	if len(cmd)+len(schedule) < available && budget >= 10 {
		top = append(top, "")
	}
	for i, line := range schedule {
		prefix := strings.Repeat(" ", indent)
		if i == 0 {
			prefix = label("Schedule")
		}
		top = append(top, prefix+StyleHelp.Render(line))
	}
	return append(top, bottom...)
}
