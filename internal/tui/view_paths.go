package tui

import (
	"fmt"
	"strings"

	"github.com/Psylar87/gotab/internal/pathlist"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func pathStatus(e pathlist.Entry) string {
	if e.DuplicateOf != 0 {
		return "! Duplicate"
	}
	if len(e.Warnings) == 0 {
		return "✓ Valid"
	}
	switch e.Warnings[len(e.Warnings)-1].Reason {
	case pathlist.Missing:
		return "! Missing"
	case pathlist.ForeignOwner:
		return "! Ownership"
	default:
		return "! Permissions"
	}
}

func pathWarnings(e pathlist.Entry) []string {
	var lines []string
	if e.DuplicateOf != 0 {
		lines = append(lines, fmt.Sprintf("Duplicate of priority %d", e.DuplicateOf))
	}
	for _, warning := range e.Warnings {
		lines = append(lines, warning.Reason+": "+terminalText(warning.Path))
	}
	return lines
}

func pathWrap(text string, w int) []string {
	return strings.Split(ansi.Hardwrap(terminalText(text), w, true), "\n")
}

func pathKeys(s *styles, w int, labels ...string) string {
	for i, label := range labels {
		key, action, _ := strings.Cut(label, " ")
		labels[i] = s.key.Render(key) + " " + s.secondary.Render(action)
	}
	return spreadShortcuts(w, labels)
}

func (p *pathManager) render(s *styles, w, h int) (string, string) {
	switch p.screen {
	case pathList:
		return "PATH Manager", p.renderList(s, w, h)
	case pathInput:
		return p.renderInput(s, w, h)
	case pathRemove, pathDiscard:
		title, action := "Discard PATH changes?", "Discard"
		lines := pathWrap("Return to the dashboard without keeping these changes?", w)
		if p.screen == pathRemove {
			title, action = "Remove Directory", "Remove"
			lines = pathWrap("Remove this directory from the PATH draft?", w)
			lines = append(lines, "", s.warning.Render(truncateToWidth(p.draft.Entries[p.index].Dir, w)))
		}
		lines = append(lines, "", pathKeys(s, w, "Enter "+action, "Esc Cancel"))
		return title, strings.Join(lines, "\n")
	}
	title, lines := p.reference(s, w)
	footer := pathKeys(s, w, "↑↓ Scroll", "Esc Back")
	if p.screen == pathReview {
		footer = pathKeys(s, w, "Enter Accept", "Esc Back")
		if w >= 36 {
			footer = pathKeys(s, w, "↑↓ Scroll", "Enter Accept", "Esc Back")
		}
	}
	visible := h - 1
	if len(lines) > visible {
		visible--
		p.offset = min(max(0, p.offset), len(lines)-visible)
		page := fmt.Sprintf("%d–%d of %d", p.offset+1, p.offset+visible, len(lines))
		lines = append(lines[p.offset:p.offset+visible], s.secondary.Render("↑↓ "+page))
	} else {
		p.offset = 0
		if len(lines) < visible {
			lines = append(lines, "")
		}
	}
	return title, strings.Join(append(lines, footer), "\n")
}

func (p *pathManager) renderList(s *styles, w, h int) string {
	n := len(p.draft.Entries)
	rule := s.border.Render(strings.Repeat("─", w))
	footer := []string{pathKeys(s, w, "a Add", "? Help", "Esc Back")}
	if w >= 52 && n > 0 {
		footer = []string{
			pathKeys(s, w, "↑↓ Move", "a Add", "Enter Edit", "d Remove", "K/J Reorder"),
			pathKeys(s, w, "v Preview", "? Help", "Esc Back"),
		}
	} else if w >= 36 && n > 0 {
		footer = []string{pathKeys(s, w, "a Add", "Enter Edit", "d Remove", "K/J Move"),
			pathKeys(s, w, "v Preview", "? Help", "Esc Back")}
	}
	if h >= 12 {
		footer = append([]string{rule}, footer...)
	}
	if p.problem != "" {
		footer = append([]string{s.failure.Render(truncateToWidth("! "+terminalText(p.problem), w))}, footer...)
	} else if p.pending != nil {
		footer = append([]string{s.info.Render("Checking directories…")}, footer...)
	}
	if n == 0 {
		return strings.Join(append([]string{s.name.Render("Search Directories"), "", "No directories. a Add"}, footer...), "\n")
	}
	selected := p.draft.Entries[p.index]
	title := "Search Directories"
	if p.draft.Value != p.original.Value {
		title += " · Draft"
	}
	count := fmt.Sprintf("%d of %d", p.index+1, n)
	lines := []string{s.name.Render(fitToWidth(title, w-len(count)-1)) + " " + s.secondary.Render(count)}
	if h >= 13 && w >= 42 {
		lines = append(lines, "", s.secondary.Render(fitToWidth("  Priority   Directory", w-13)+"Status"))
	}
	if h >= 16 {
		status := s.success.Render("✓ Accessible")
		if reasons := pathWarnings(selected); len(reasons) != 0 {
			status = s.warning.Render(truncateToWidth("! "+reasons[0], w))
		}
		details := []string{rule, s.name.Render("Selected Directory")}
		if w >= 48 && h >= 20 {
			key := func(text string) string { return s.secondary.Render(fitToWidth("  "+text, 14)) }
			details = append(details, "", key("Path")+truncateToWidth(selected.Dir, w-14), key("Priority")+count,
				key("Status")+ansi.Truncate(status, w-14, "…"), "")
		} else {
			details = append(details, truncateToWidth(selected.Dir, w), status)
		}
		footer = append(details, footer...)
	}
	visible := min(n, max(1, h-len(lines)-len(footer)))
	start := min(max(0, p.index-visible/2), n-visible)
	for i := start; i < start+visible; i++ {
		entry := p.draft.Entries[i]
		style, marker := s.text, " "
		if i == p.index {
			style, marker = s.selection.Bold(true), "▸"
		}
		status, color := pathStatus(entry), s.success
		if len(entry.Warnings) > 0 || entry.DuplicateOf != 0 {
			color = s.warning
		}
		width := 13
		if w < 36 {
			width = 1
			status = strings.Fields(status)[0]
		}
		prefix := fmt.Sprintf("%s %2d  ", marker, i+1)
		if h >= 13 && w >= 42 {
			prefix = fmt.Sprintf("%s %5d      ", marker, i+1)
		}
		dir := fitToWidth(entry.Dir, w-width-lipgloss.Width(prefix)-1)
		lines = append(lines, style.Render(prefix+dir)+" "+color.Render(status))
	}
	if len(lines)+len(footer) < h {
		lines = append(lines, "")
	}
	return strings.Join(append(lines, footer...), "\n")
}

func (p *pathManager) renderInput(s *styles, w, h int) (string, string) {
	title, action := "Add Directories", "Add"
	if p.editing {
		title, action = "Edit Directory", "Apply"
	}
	in := p.input
	in.TextStyle, in.Cursor.Style = s.text, s.selection
	lines := []string{s.selection.Render("▸ ") + in.View()}
	if h >= 11 {
		lines = append([]string{s.name.Render("Directory"), ""}, lines...)
		lines = append(lines, "", s.border.Render(strings.Repeat("─", w)), s.name.Render("Validation"))
	}
	switch {
	case p.problem != "":
		for _, line := range pathWrap("✗ "+p.problem, w) {
			lines = append(lines, s.failure.Render(line))
		}
	case p.pending != nil:
		lines = append(lines, s.info.Render("Checking directories…"))
	case len(p.candidate.Entries) == 0:
		lines = append(lines, s.secondary.Render("Enter an absolute path"))
	default:
		start := len(p.draft.Entries)
		if p.editing {
			start = p.index
		}
		entries := p.candidate.Entries[start:]
		if p.editing {
			entries = entries[:1]
		}
		if len(entries) > 1 || p.needsReview() {
			action = "Review"
		}
		for _, e := range entries {
			style := s.success
			if len(e.Warnings) != 0 || e.DuplicateOf != 0 {
				style = s.warning
			}
			lines = append(lines, style.Render(truncateToWidth(pathStatus(e)+"  "+e.Dir, w)))
		}
		if len(entries) == 1 && h >= 16 {
			e := entries[0]
			if len(e.Warnings) == 0 {
				lines = append(lines, s.success.Render("✓ Directory accessible"))
			}
			if e.DuplicateOf == 0 {
				lines = append(lines, s.success.Render("✓ No duplicate found"))
			}
			for _, reason := range pathWarnings(e) {
				lines = append(lines, s.warning.Render(truncateToWidth("! "+reason, w)))
			}
		}
	}
	if len(lines) >= h {
		lines = lines[:h-1]
		if p.problem == "" {
			lines[h-2] = s.secondary.Render("… more on review")
		}
	}
	if h-len(lines) >= 5 {
		lines = append(lines, "")
		if !p.editing && w >= 35 {
			lines = append(lines, s.secondary.Render("Separate directories with colons."))
		}
		lines = append(lines, s.secondary.Render("~  $HOME  ${HOME}"))
	}
	if len(lines)+1 < h {
		lines = append(lines, "")
	}
	return title, strings.Join(append(lines, pathKeys(s, w, "Enter "+action, "Esc Cancel")), "\n")
}

func (p *pathManager) reference(s *styles, w int) (string, []string) {
	if p.screen == pathHelp {
		lines := []string{s.name.Render("Search priority")}
		lines = append(lines, pathWrap("The first matching executable wins. New directories go last.", w)...)
		for _, item := range []string{"↑↓/jk Navigate", "a Add directories", "Enter Edit directory", "d Remove", "K Move up", "J Move down", "v Preview PATH", "Esc Back"} {
			key, text, _ := strings.Cut(item, " ")
			lines = append(lines, s.key.Render(fitToWidth(key, 7))+text)
		}
		return "PATH Shortcuts", lines
	}
	title, result := "PATH Preview", p.draft
	if p.screen == pathReview {
		title, result = "Review PATH Changes", p.candidate
	}
	if len(result.Entries) == 0 {
		return title, []string{"No directories"}
	}
	lines := []string{s.name.Render("Generated PATH"), ""}
	for _, line := range pathWrap("PATH="+result.Value, w) {
		lines = append(lines, s.text.Render(line))
	}
	var warnings []string
	count := 0
	for i, entry := range result.Entries {
		for _, reason := range pathWarnings(entry) {
			count++
			for _, line := range pathWrap(fmt.Sprintf("! %d: %s", i+1, reason), w) {
				warnings = append(warnings, s.warning.Render(line))
			}
		}
	}
	summary := fmt.Sprintf("Directories: %d", len(result.Entries))
	if count > 0 {
		summary += fmt.Sprintf("  ·  Warnings: %d", count)
		if lipgloss.Width(summary) > w {
			summary = fmt.Sprintf("%d dirs · %d warnings", len(result.Entries), count)
		}
	}
	lines = append([]string{s.secondary.Render(truncateToWidth(summary, w)), ""}, lines...)
	if len(warnings) > 0 {
		lines = append(lines, "", s.warning.Render("Warnings"))
		lines = append(lines, warnings...)
	}
	return title, lines
}
