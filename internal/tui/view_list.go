package tui

import (
	"fmt"
	"strings"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/lipgloss"
)

var appKeys = []string{"s Save", "i Reload", "b Backup", "l Logs", "? Help", "q Quit"}

func jobKeys(action string) []string {
	return []string{"n New", "Enter Edit", "d Delete", "Space " + action, "r Run", "e Environment"}
}

func shortcutRows(w, h int, selected *cron.CronJob) []string {
	action := "Pause"
	if selected != nil && selected.Stopped {
		action = "Resume"
	}
	groups := [][]string{jobKeys(action), appKeys}
	if selected == nil {
		groups = [][]string{{"n New", "s Save", "i Reload", "b Backup", "? Help", "q Quit"}}
	}
	var lines []string
	for _, group := range groups {
		var items []string
		for _, item := range group {
			key, label, _ := strings.Cut(item, " ")
			items = append(items, styleKey.Render(key)+" "+StyleHelp.Render(label))
		}
		lines = append(lines, wrapSegments(items, "   ", w)...)
	}
	if len(lines) > 3 || h < 14 {
		return []string{styleKey.Render("n") + " New   " + styleKey.Render("?") + " Help   " + styleKey.Render("q") + " Quit"}
	}
	return lines
}

func renderHelp(w int) string {
	lines := []string{"↑/↓ or j/k   Navigate jobs"}
	for _, s := range append(append(jobKeys("Pause/Resume"), appKeys...), "u Review changes") {
		key, action, _ := strings.Cut(s, " ")
		lines = append(lines, styleKey.Render(fitToWidth(key, 11))+action)
	}
	lines = append(lines, "", "Tab   Next field   Shift+Tab   Previous", "↑/↓   Change preset, day or time", "Esc   Back")
	return strings.Join(lines, "\n")
}

func (m *Model) renderList() string {
	w, h := m.contentAreaSize()
	paused := 0
	for _, job := range m.Jobs {
		if job.Stopped {
			paused++
		}
	}
	count := StyleSuccess.Render(fmt.Sprintf("● %d active", len(m.Jobs)-paused)) + "  " + stylePaused.Render(fmt.Sprintf("○ %d paused", paused))
	title := "Cron Jobs"
	if w >= 11+lipgloss.Width(count) {
		title = fitToWidth(title, w-lipgloss.Width(count)) + count
	}
	top := []string{title, ""}
	markers := make(map[string]string, len(m.changes))
	if n := len(m.changes); n > 0 {
		for _, change := range m.changes {
			if change.Kind != cron.Deleted {
				markers[change.After.ID] = changeMarker(change.Kind)
			}
		}
		summary := fmt.Sprintf("Unsaved changes: %d · u Review", n)
		if lipgloss.Width(summary) > w {
			summary = fmt.Sprintf("%d pending · u Review", n)
		}
		if !m.external.changed && lipgloss.Width(summary)+9 <= w {
			summary += " · s Save"
		}
		top[1] = stylePending.Render(summary)
	}
	if m.external.changed {
		warning := "External changes detected · i Reload"
		if w < len(warning) {
			warning = "Changed · i Reload"
		}
		if len(m.changes) > 0 {
			top = append(top, stylePending.Render(warning))
		} else {
			top[1] = stylePending.Render(warning)
		}
	}
	if m.external.readErr != nil {
		top = append(top, StyleError.Render(truncateToWidth("Check failed: "+terminalText(m.external.readErr.Error()), w)))
	}
	selected := m.GetSelectedJob()
	footer := shortcutRows(w, h, selected)
	if m.ErrMsg != "" {
		footer = append([]string{StyleError.Render(truncateToWidth("Error: "+terminalText(m.ErrMsg), w))}, footer...)
	} else if m.InfoMsg != "" {
		footer = append([]string{StyleSuccess.Render(truncateToWidth(terminalText(m.InfoMsg), w))}, footer...)
	}
	if selected == nil {
		top = append(top, truncateToWidth("No jobs. Press n to create one.", w), "")
		return strings.Join(append(top, footer...), "\n")
	}
	// Reserve the column header and at least one selectable row.
	budget := h - len(top) - len(footer) - 2
	details := jobDetails(selected, w, budget-min(3, len(m.Jobs)-1, max(0, budget-7)))
	nextWidth := 19
	if w < 54 {
		nextWidth = 6
	}
	prefixWidth := 1
	if len(markers) > 0 {
		prefixWidth += 2
	}
	padding := prefixWidth + 5
	nameWidth := (w - nextWidth - padding) / 2
	scheduleWidth := w - nextWidth - nameWidth - padding
	row := func(marker, label, schedule, next string) string {
		return marker + " " + fitToWidth(label, nameWidth) + "  " + fitToWidth(schedule, scheduleWidth) + "  " + fitToWidth(next, nextWidth)
	}
	last := "Next Run"
	if nextWidth == 6 {
		last = "State"
	}
	top = append(top, StyleHelp.Render(row(strings.Repeat(" ", prefixWidth), "Name", "Schedule", last)))
	visible := max(1, h-len(top)-len(details)-len(footer))
	m.ScrollOffset = max(0, min(m.ScrollOffset, len(m.Jobs)-visible, m.SelectedIndex))
	m.ScrollOffset = max(m.ScrollOffset, m.SelectedIndex-visible+1)
	for i := m.ScrollOffset; i < min(len(m.Jobs), m.ScrollOffset+visible); i++ {
		job := m.Jobs[i]
		next := "Active"
		if job.Stopped {
			next = "Paused"
		} else if nextWidth > 6 {
			next = nextCell(job, nextWidth)
		}
		prefix := " "
		if i == m.SelectedIndex {
			prefix = StyleInfo.Render("▸")
		}
		if len(markers) > 0 {
			prefix += " " + fitToWidth(markers[job.ID], 1)
		}
		line := row("", terminalText(job.Name), terminalText(job.Schedule), terminalText(next))
		if i == m.SelectedIndex {
			line = StyleInfo.Bold(true).Render(line)
		} else if job.Stopped {
			line = stylePaused.Render(line)
		}
		top = append(top, prefix+line)
	}
	return strings.Join(append(append(top, details...), footer...), "\n")
}
