package tui

import (
	"fmt"
	"strings"

	"github.com/Psylar87/gotab/internal/pathlist"
	"github.com/charmbracelet/lipgloss"
)

func importStatus(row pathlist.Option, existing int) (string, string) {
	switch {
	case row.Err != nil:
		label := "✗ Unsafe"
		if row.Invalid {
			label = "✗ Invalid"
		}
		return label, terminalText(row.Err.Error())
	case row.DuplicateOf > 0 && row.DuplicateOf <= existing:
		return "Already added", fmt.Sprintf("Already added at priority %d", row.DuplicateOf)
	case row.DuplicateOf > 0:
		return "Duplicate", fmt.Sprintf("Same as terminal entry %d", row.DuplicateOf-existing)
	}
	if reasons := pathWarnings(row.Entry); len(reasons) > 0 {
		return pathStatus(row.Entry), "! " + reasons[0]
	}
	return pathStatus(row.Entry), "✓ Accessible"
}

func (s *styles) importStatusStyle(row pathlist.Option) lipgloss.Style {
	switch {
	case row.Err != nil:
		return s.failure
	case row.DuplicateOf != 0:
		return s.secondary
	case len(row.Warnings) > 0:
		return s.warning
	default:
		return s.success
	}
}

func importName(row pathlist.Option) string {
	if row.Dir == "" {
		return "(empty)"
	}
	return terminalText(row.Dir)
}

func (p *pathManager) renderImport(s *styles, w, h int) string {
	sel := p.imports
	n := len(sel.options)
	if n == 0 {
		msg := "Checking directories…"
		if p.problem != "" {
			msg = p.problem
		}
		lines := pathWrap(msg, w)
		return s.info.Render(strings.Join(lines[:min(len(lines), h-2)], "\n")) + "\n\n" + pathKeys(s, w, "Esc Back")
	}
	title := "Terminal Directories"
	summary := fmt.Sprintf("%d directories · %d selected", n, sel.count)
	if n == 1 {
		summary = fmt.Sprintf("1 directory · %d selected", sel.count)
	}
	header := s.name.Render(fitToWidth(title, w-lipgloss.Width(summary))) + s.secondary.Render(summary)
	if w < lipgloss.Width(summary)+len(title)+2 {
		header = s.name.Render(truncateToWidth(fmt.Sprintf("%d of %d · %d selected", sel.index+1, n, sel.count), w))
	}
	lines := []string{header}
	if h >= 12 && w >= 44 {
		hint := "Selected directories are added to the end of cron's PATH."
		if w < len(hint) {
			hint = "Selections go at the end of cron's PATH."
		}
		lines = append(lines, s.secondary.Render(hint), "",
			s.secondary.Render(fitToWidth("  Select   Directory", w-13)+"Status"))
	}
	footer := []string{pathKeys(s, w, "Space Pick", "↵ OK", "Esc Back")}
	if w >= 50 {
		footer = []string{pathKeys(s, w, "↑↓ Navigate", "Space Select", "Enter Review", "Esc Back")}
	} else if w >= 35 {
		footer = []string{pathKeys(s, w, "Space Select", "Enter Review", "Esc Back")}
	}
	rule := s.border.Render(strings.Repeat("─", w))
	if h >= 12 {
		footer = append([]string{rule}, footer...)
	}
	if p.problem != "" || p.pending != nil {
		info := s.info.Render("Checking directories…")
		if p.problem != "" {
			info = s.failure.Render(truncateToWidth(terminalText(p.problem), w))
		}
		footer = append([]string{info}, footer...)
	}
	existing := len(p.draft.Entries)
	if h >= 16 {
		row := sel.options[sel.index]
		_, reason := importStatus(row, existing)
		color := s.importStatusStyle(row)
		details := []string{rule, s.name.Render("Directory Details")}
		if h > len(lines)+n+5+len(footer) {
			details = append(details, "")
		}
		if w >= 48 {
			key := func(label string) string { return s.secondary.Render(fitToWidth("  "+label, 16)) }
			details = append(details, key("Path")+truncateToWidth(importName(row), w-16),
				key("Permissions")+pathPermissions(row.Entry), key("Status")+color.Render(truncateToWidth(reason, w-16)))
		} else {
			details = append(details, truncateToWidth(importName(row), w), color.Render(truncateToWidth(reason, w)))
		}
		footer = append(details, footer...)
	}
	if w < 36 && h < 16 {
		row := sel.options[sel.index]
		status, _ := importStatus(row, existing)
		footer = append([]string{s.importStatusStyle(row).Render(status)}, footer...)
	}
	visible := min(n, h-len(lines)-len(footer))
	start := min(max(0, sel.index-visible/2), n-visible)
	for i := start; i < start+visible; i++ {
		row := sel.options[i]
		mark, box, style := " ", "[ ]", s.text
		status, _ := importStatus(row, existing)
		color := s.importStatusStyle(row)
		if row.Err != nil || row.DuplicateOf != 0 {
			box, style = "[–]", s.secondary
		} else if sel.selected[i] {
			box = "[✓]"
		}
		if i == sel.index {
			mark, style = "▸", s.selection.Bold(true)
		}
		prefix := mark + " " + box + " "
		if h >= 12 && w >= 44 {
			prefix = mark + "   " + box + "    "
		}
		if w < 36 {
			lines = append(lines, style.Render(prefix+truncateToWidth(importName(row), w-6)))
			continue
		}
		lines = append(lines, style.Render(prefix+fitToWidth(importName(row), w-14-lipgloss.Width(prefix)))+" "+color.Render(status))
	}
	if len(lines)+len(footer) < h {
		lines = append(lines, "")
	}
	return strings.Join(append(lines, footer...), "\n")
}

func importCounts(s *styles, w, added, existing, warnings int) []string {
	title := s.name.Render("Import Summary")
	count := fmt.Sprintf("%d warning", warnings)
	if warnings != 1 {
		count += "s"
	}
	if warnings > 0 {
		count = s.warning.Render(count)
	}
	dirs := fmt.Sprintf("%d new · %d existing", added, existing)
	summary := dirs + " · " + count
	if gap := w - lipgloss.Width(title) - lipgloss.Width(summary); gap >= 2 {
		return []string{title + strings.Repeat(" ", gap) + summary}
	}
	if lipgloss.Width(summary) <= w {
		return []string{title, summary}
	}
	return []string{title, dirs, count}
}

func importTable(s *styles, w, start int, added []pathlist.Entry) []string {
	var lines []string
	const priorityWidth, modeWidth, statusWidth = 11, 14, 13
	dirWidth := w - priorityWidth - modeWidth - statusWidth
	if dirWidth >= 18 {
		lines = append(lines, s.secondary.Render(fitToWidth("Priority", priorityWidth)+
			fitToWidth("Directory", dirWidth)+fitToWidth("Permissions", modeWidth)+"Status"))
	}
	for i, e := range added {
		priority := fmt.Sprintf("%d", start+i+1)
		mode := "Unavailable"
		if e.Permissions != nil {
			mode = fmt.Sprintf("%04o", *e.Permissions)
		}
		color := s.success
		if len(e.Warnings) > 0 {
			color = s.warning
		}
		status := color.Render(pathStatus(e))
		if dirWidth < 18 {
			lines = append(lines, pathWrap(priority+"  "+e.Dir, w)...)
			if lipgloss.Width(mode+"  "+status) > w {
				lines = append(lines, mode, status)
			} else {
				lines = append(lines, mode+"  "+status)
			}
			continue
		}
		lines = append(lines, fitToWidth("   "+priority, priorityWidth)+fitToWidth(e.Dir, dirWidth-1)+" "+
			s.secondary.Render(fitToWidth(mode, modeWidth))+status)
	}
	return lines
}

func (p *pathManager) importSummary(s *styles, w, h int) []string {
	start := len(p.draft.Entries)
	added := p.candidate.Entries[start:]
	var warnings []string
	groupWritable := false
	count := 0
	for _, e := range added {
		for _, warning := range e.Warnings {
			count++
			groupWritable = groupWritable || warning.Reason == pathlist.GroupWritable
			text := "! " + warningReason(warning) + ": " + warning.Path
			for _, line := range pathWrap(text, w) {
				warnings = append(warnings, s.warning.Render(line))
			}
		}
	}
	lines := importCounts(s, w, len(added), start, count)
	if p.problem != "" {
		lines = append(pathWrap(p.problem, w), lines...)
	}
	for _, line := range pathWrap("Directories will be added to your PATH draft.", w) {
		lines = append(lines, s.secondary.Render(line))
	}
	rule := s.border.Render(strings.Repeat("─", w))
	generated := pathWrap("PATH="+p.candidate.Value, w)
	table := importTable(s, w, start, added)
	if groupWritable {
		for _, line := range pathWrap("Group members may add or replace programs in these directories.", w) {
			warnings = append(warnings, s.secondary.Render(line))
		}
	}
	// Reserve the footer and separators before spending space on blank lines.
	sections := 2
	if count > 0 {
		sections++
	}
	spare := h - len(lines) - len(table) - len(warnings) - len(generated) - 2*sections - 2
	section := func(title string, body []string) {
		if spare >= 2*sections {
			lines = append(lines, "")
		}
		lines = append(lines, rule, s.name.Render(title))
		if spare >= sections {
			lines = append(lines, "")
		}
		lines = append(lines, body...)
	}
	section("Directories to Add", table)
	if count > 0 {
		section("Warnings", warnings)
	}
	section("Resulting PATH", generated)
	return append(lines, rule)
}
