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

func (p *pathManager) importSummary(s *styles, w int) []string {
	start := len(p.draft.Entries)
	added := p.candidate.Entries[start:]
	lines := []string{s.name.Render("Import Summary"), pathSummary(added, w), fmt.Sprintf("Existing: %d", start), "", s.name.Render("Directories to Add")}
	if p.problem != "" {
		lines = append(pathWrap(p.problem, w), lines...)
	}
	for i, e := range added {
		lines = append(lines, pathWrap(fmt.Sprintf("%d  %s", start+i+1, e.Dir), w)...)
		lines = append(lines, s.secondary.Render("   "+pathPermissions(e)))
		for _, reason := range pathWarnings(e) {
			for _, line := range pathWrap("! "+reason, w) {
				lines = append(lines, s.warning.Render(line))
			}
		}
	}
	lines = append(lines, "", s.name.Render("Resulting PATH"))
	return append(lines, pathWrap("PATH="+p.candidate.Value, w)...)
}
