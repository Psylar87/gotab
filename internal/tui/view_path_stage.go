package tui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/pathlist"
	"github.com/charmbracelet/lipgloss"
)

func jobCount(n int) string {
	if n == 1 {
		return "1 job"
	}
	return fmt.Sprintf("%d jobs", n)
}

func (g *globalPaths) canReset() bool {
	if g.scope().Line == 0 {
		return false
	}
	for _, scope := range g.scopes[:g.cursor] {
		if scope.Line != 0 || len(scope.UnknownLines) > 0 {
			return false
		}
	}
	return true
}

func (p *pathManager) renderScopes(s *styles, w, h int) string {
	g := p.global
	lines := []string{s.name.Render("Choose a PATH scope")}
	if w >= 48 && h >= 10 {
		lines = append(lines, s.secondary.Render("Each PATH applies until the next declaration."), "")
	}
	footer := pathKeys(s, w, "Enter Manage", "Esc Back")
	if w >= 36 {
		footer = pathKeys(s, w, "↑↓ Move", "Enter Manage", "Esc Back")
	}
	if p.pending != nil {
		footer = s.info.Render("Checking directories…") + "\n" + footer
	} else if p.problem != "" {
		footer = s.failure.Render(truncateToWidth(terminalText(p.problem), w)) + "\n" + footer
	}
	n := len(g.scopes)
	visible := min(n, h-len(lines)-lipgloss.Height(footer))
	start := min(max(0, g.cursor-visible/2), n-visible)
	for i := start; i < start+visible; i++ {
		scope := g.scopes[i]
		label := fmt.Sprintf("Line %d  %s", scope.Line, terminalText(scope.Value))
		if scope.Line == 0 {
			label = "System default (assumed)"
		}
		style, marker := s.text, "  "
		if i == g.cursor {
			style, marker = s.selection, "▸ "
		}
		count := jobCount(len(scope.JobIDs))
		lines = append(lines, style.Render(marker+fitToWidth(label, w-len(count)-3)+" "+count))
	}
	return strings.Join(append(lines, footer), "\n")
}

// Match occurrences, including duplicates. Appending directories alone
// doesn't change which existing directories have priority.
func pathDelta(before, after []string) (added, removed int, priority bool) {
	positions := make(map[string][]int)
	for i, dir := range before {
		positions[dir] = append(positions[dir], i)
	}
	last := -1
	removed = len(before)
	for _, dir := range after {
		queue := positions[dir]
		if len(queue) == 0 {
			added++
			continue
		}
		if queue[0] < last || added > 0 {
			priority = true
		}
		last = queue[0]
		positions[dir] = queue[1:]
		removed--
	}
	return
}

// Compare against the installed scope for pending changes and against the
// current draft for staging. Never repeat filesystem checks during rendering.
func pathSafety(scope cron.PathScope, after []string, entries []pathlist.Entry, reset bool) (warnings, notes []string) {
	before := strings.Split(scope.DraftValue(), ":")
	_, _, priority := pathDelta(before, after)
	seen := make(map[string]bool)
	if scope.Line == 0 {
		warnings = append(warnings, "This creates a PATH declaration. Cron's default may differ.")
	}
	if reset {
		warnings = append(warnings, "Cron's default may omit directories these jobs need.")
	} else {
		for _, dir := range []string{"/usr/bin", "/bin"} {
			if slices.Contains(before, dir) && !slices.Contains(after, dir) {
				warnings = append(warnings, dir+" removed. Common system commands may be unavailable.")
			}
		}
		if priority {
			warnings = append(warnings, "Priority changed. Jobs may run different versions of commands.")
		}
		for _, entry := range entries {
			for _, reason := range pathWarnings(entry) {
				warnings = append(warnings, entry.Dir+" — "+reason)
			}
			for _, warning := range entry.Warnings {
				if seen[warning.Reason] {
					continue
				}
				seen[warning.Reason] = true
				switch warning.Reason {
				case pathlist.GroupWritable:
					notes = append(notes, "Group members may add or replace programs in these directories.")
				case pathlist.Missing, pathlist.Inaccessible:
					notes = append(notes, "Cron may be unable to find programs in these directories.")
				case pathlist.ForeignOwner:
					notes = append(notes, "Another user controls part of this search path.")
				}
			}
		}
	}
	return warnings, notes
}

func (p *pathManager) stageLines(s *styles, w, h int) []string {
	g := p.global
	scope := g.scope()
	before := strings.Split(p.original.Value, ":")
	after := p.directories()
	added, removed, priority := pathDelta(before, after)
	summary := fmt.Sprintf("%d added · %d removed", added, removed)
	if priority && added+removed == 0 {
		summary = "Priority changed"
	}
	current := "PATH=" + scope.Value
	proposed := "PATH=" + g.edit.Result.Value
	if scope.Line == 0 {
		current = "System default (unknown)"
	}
	if g.reset {
		summary = "Restore system default"
		proposed = "Remove this PATH declaration and use cron's default."
	}
	warnings, notes := pathSafety(scope, after, g.edit.Result.Entries, g.reset)
	rule := s.border.Render(strings.Repeat("─", w))
	lines := []string{}
	heading := func(title, detail string) {
		if gap := w - lipgloss.Width(title) - lipgloss.Width(detail); gap >= 2 {
			lines = append(lines, s.name.Render(title)+strings.Repeat(" ", gap)+s.secondary.Render(detail))
		} else {
			lines = append(lines, s.name.Render(title), s.secondary.Render(detail))
		}
	}
	heading("Change Summary", summary)
	for _, line := range pathWrap("Staging updates your draft. Your installed crontab stays unchanged.", w) {
		lines = append(lines, s.secondary.Render(line))
	}
	if p.problem != "" {
		lines = append(lines, pathWrap(p.problem, w)...)
	}
	headerEnd := len(lines)
	lines = append(lines, rule, s.name.Render("Current PATH"))
	lines = append(lines, pathWrap(current, w)...)
	currentEnd := len(lines)
	lines = append(lines, s.name.Render("Proposed PATH"))
	lines = append(lines, pathWrap(proposed, w)...)
	lines = append(lines, rule)
	heading("Affected Jobs", jobCount(len(scope.JobIDs)))
	jobsStart := len(lines)
	ids := scope.JobIDs
	for _, job := range g.jobs {
		if len(ids) == 0 {
			break
		}
		if job.ID != ids[0] {
			continue
		}
		ids = ids[1:]
		name := terminalText(job.Name)
		if job.Stopped {
			name = "Paused · " + name
		}
		schedule := terminalText(cron.HumanReadable(job.Schedule))
		if gap := w - lipgloss.Width(name) - lipgloss.Width(schedule); gap >= 2 {
			lines = append(lines, name+strings.Repeat(" ", gap)+s.secondary.Render(schedule))
		} else {
			lines = append(lines, pathWrap(name, w)...)
			lines = append(lines, s.secondary.Render(truncateToWidth(schedule, w)))
		}
	}
	if len(warnings) > 0 {
		lines = append(lines, rule, s.name.Render("Warnings"))
		for _, warning := range warnings {
			for _, line := range pathWrap("! "+warning, w) {
				lines = append(lines, s.warning.Render(line))
			}
		}
		for _, note := range notes {
			for _, line := range pathWrap(note, w) {
				lines = append(lines, s.secondary.Render(line))
			}
		}
	}
	spare := h - len(lines) - 2
	if spare >= 3 {
		lines = slices.Insert(lines, jobsStart, "")
	}
	if spare >= 1 {
		lines = slices.Insert(lines, currentEnd, "")
	}
	if spare >= 2 {
		lines = slices.Insert(lines, headerEnd, "")
	}
	return append(lines, rule)
}
