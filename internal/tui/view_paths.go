package tui

import (
	"fmt"
	"os"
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

func warningReason(warning pathlist.Warning) string {
	reason := warning.Reason
	if reason == "" {
		return ""
	}
	return strings.ToUpper(reason[:1]) + reason[1:]
}

func pathWarnings(e pathlist.Entry) []string {
	var lines []string
	if e.DuplicateOf != 0 {
		lines = append(lines, fmt.Sprintf("Duplicate of priority %d", e.DuplicateOf))
	}
	for _, warning := range e.Warnings {
		reason := warningReason(warning)
		if warning.Path != e.Dir {
			reason += ": " + terminalText(warning.Path)
		}
		lines = append(lines, reason)
	}
	return lines
}

func pathPermissions(e pathlist.Entry) string {
	if e.Permissions == nil {
		return "Unavailable"
	}
	mode := *e.Permissions
	bits := []byte(os.FileMode(mode & 0777).String()[1:])
	for i, flag := range []uint32{04000, 02000, 01000} {
		if mode&flag != 0 {
			pos := 3*i + 2
			if bits[pos] == 'x' {
				bits[pos] = "sst"[i]
			} else {
				bits[pos] = "SST"[i]
			}
		}
	}
	return fmt.Sprintf("%04o (%s)", mode, bits)
}

func pathSummary(entries []pathlist.Entry, w int) string {
	count := 0
	for _, e := range entries {
		count += len(e.Warnings)
		if e.DuplicateOf != 0 {
			count++
		}
	}
	dirs, warnings := "directories", "warnings"
	if len(entries) == 1 {
		dirs = "directory"
	}
	if count == 1 {
		warnings = "warning"
	}
	summary := fmt.Sprintf("%d %s · %d %s", len(entries), dirs, count, warnings)
	if lipgloss.Width(summary) > w {
		summary = fmt.Sprintf("%d dirs · %d %s", len(entries), count, warnings)
	}
	return truncateToWidth(summary, w)
}

func pathFooter(s *styles, w int, save string) []string {
	rows := [][]string{
		{"↑↓ Navigate", "a Add", "Enter Edit", "d Remove"},
		{"K/J Reorder", "v Preview", "? Help", "Esc Back"},
	}
	if w >= 54 {
		rows[0] = []string{"↑↓ Navigate", "a Add", "i Import", "Enter Edit", "d Remove"}
		rows[1] = []string{"K/J Reorder", "v Preview", "", "? Help", "Esc Back"}
	} else if w < 48 {
		rows[0] = []string{"↑↓ Move", "a Add", "↵ Edit", "d Remove"}
		rows[1] = []string{"K/J Up/Dn", "v View", "? Help", "Esc Back"}
	}
	if save != "" {
		if w >= 54 {
			rows[1] = []string{"K/J Reorder", "v Preview", "? Help", save, "Esc Back"}
		} else {
			rows[1][1] = save
		}
	}
	widths := make([]int, len(rows[0]))
	free := w
	for i := range widths {
		widths[i] = max(lipgloss.Width(rows[0][i]), lipgloss.Width(rows[1][i]))
		free -= widths[i]
	}
	for i := range len(widths) - 1 {
		gap := free / (len(widths) - 1 - i)
		widths[i] += gap
		free -= gap
	}
	lines := make([]string, len(rows))
	for r, row := range rows {
		for i, item := range row {
			if item == "" {
				lines[r] += strings.Repeat(" ", widths[i])
				continue
			}
			key, action, _ := strings.Cut(item, " ")
			lines[r] += s.key.Render(key) + " " + s.secondary.Render(action) + strings.Repeat(" ", widths[i]-lipgloss.Width(item))
		}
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
	case pathJobStart:
		return "Customize Job PATH", p.jobStart(s, w, h)
	case pathScopes:
		return "PATH Scopes", p.renderScopes(s, w, h)
	case pathList:
		if p.job != nil {
			return "Job PATH Manager", p.renderList(s, w, h)
		}
		return "PATH Manager", p.renderList(s, w, h)
	case pathImport:
		return "Import Terminal PATH", p.renderImport(s, w, h)
	case pathInput:
		return p.renderInput(s, w, h)
	case pathRemove, pathDiscard:
		title, action := "Discard PATH changes?", "Discard"
		lines := pathWrap("Discard these directory edits without staging them?", w)
		if p.screen == pathRemove {
			if p.systemRemoval() {
				lines = pathWrap("Removing "+p.draft.Entries[p.index].Dir+" may break jobs that use common system commands.", w)
				return "Remove System Directory", strings.Join(append(lines, "", pathKeys(s, w, "y Remove", "Esc Cancel")), "\n")
			}
			title, action = "Remove Directory", "Remove"
			lines = pathWrap("Remove this directory from the PATH draft?", w)
			lines = append(lines, "", s.warning.Render(truncateToWidth(p.draft.Entries[p.index].Dir, w)))
		}
		lines = append(lines, "", pathKeys(s, w, "Enter "+action, "Esc Cancel"))
		return title, strings.Join(lines, "\n")
	}
	title, lines := p.reference(s, w, h)
	footer := pathKeys(s, w, "↑↓ Scroll", "Esc Back")
	if p.screen == pathReview || p.screen == pathImportReview || p.screen == pathStage {
		action := "Enter Accept"
		if p.screen == pathImportReview {
			action = "Enter Import"
		}
		if p.screen == pathStage {
			action = "Enter Stage"
			if p.job != nil {
				action = "Enter Apply"
				if len(p.job.omittedSystemDirs()) > 0 {
					action = "y Apply"
				}
			}
		}
		if p.pending != nil {
			action = "Checking…"
		}
		footer = pathKeys(s, w, action, "Esc Back")
		if w >= 36 && len(lines) > h-1 {
			footer = pathKeys(s, w, "↑↓ Scroll", action, "Esc Back")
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
		if len(lines) < visible && p.screen != pathImportReview && p.screen != pathStage {
			lines = append(lines, "")
		}
	}
	return title, strings.Join(append(lines, footer), "\n")
}

func (p *pathManager) renderList(s *styles, w, h int) string {
	n := len(p.draft.Entries)
	rule := s.border.Render(strings.Repeat("─", w))
	footer := []string{pathKeys(s, w, "a Add", "? Help", "Esc Back")}
	if w >= 30 {
		footer = []string{pathKeys(s, w, "a Add", "i Import", "? Help", "Esc Back")}
	}
	save := ""
	if p.global != nil {
		save = "s Stage"
	} else if p.job != nil {
		save = "s Review"
	}
	if w >= 36 && n > 0 {
		footer = pathFooter(s, w, save)
	} else if save != "" && n > 0 {
		footer = []string{pathKeys(s, w, "a Add", save, "Esc Back")}
	}
	if h >= 23 {
		footer = append([]string{""}, footer...)
	}
	if h >= 12 {
		footer = append([]string{rule}, footer...)
	}
	if p.problem != "" {
		footer = append([]string{s.failure.Render(truncateToWidth("! "+terminalText(p.problem), w))}, footer...)
	} else if p.pending != nil {
		footer = append([]string{s.info.Render("Checking directories…")}, footer...)
	}
	title := "Search Directories"
	if p.draft.Value != p.original.Value {
		title += " · Draft"
	}
	summary := pathSummary(p.draft.Entries, w)
	lines := []string{s.name.Render(truncateToWidth(title, w))}
	if gap := w - lipgloss.Width(title) - lipgloss.Width(summary); gap >= 2 {
		lines[0] += strings.Repeat(" ", gap) + s.secondary.Render(summary)
	} else {
		lines = append(lines, s.secondary.Render(summary))
	}
	if h >= 12 {
		hint := "Directories are searched from top to bottom."
		if w < len(hint) {
			hint = "Search: top to bottom."
		}
		lines = append(lines, s.secondary.Render(hint))
	}
	if p.global != nil && h >= 12 {
		scope := p.global.scope()
		source := fmt.Sprintf("PATH at line %d", scope.Line)
		if scope.Line == 0 {
			source = "System default (assumed)"
		}
		if w >= 48 {
			source = fitToWidth(source, w-18) + fmt.Sprintf("%18s", jobCount(len(scope.JobIDs)))
		}
		lines = append([]string{s.secondary.Render(source), rule}, lines...)
	}
	if p.job != nil && h >= 12 {
		source := terminalText(p.job.name)
		if p.job.current != "" {
			hint := "R Restore inheritance"
			source = fitToWidth(source, w-len(hint)) + hint
		}
		lines = append([]string{s.secondary.Render(truncateToWidth(source, w)), rule}, lines...)
	}
	if n == 0 {
		lines = append(lines, "No directories. a Add")
		return strings.Join(append(lines, footer...), "\n")
	}
	if h >= 13 && w >= 42 {
		lines = append(lines, "", s.secondary.Render(fitToWidth("  Priority   Directory", w-13)+"Status"))
	}
	if h >= 16 && h-len(lines)-len(footer) >= 7 {
		selected := p.draft.Entries[p.index]
		count := fmt.Sprintf("%d of %d", p.index+1, n)
		status := s.success.Render("✓ Accessible")
		if reasons := pathWarnings(selected); len(reasons) != 0 {
			status = s.warning.Render(truncateToWidth("! "+reasons[0], w))
		}
		details := []string{rule, s.name.Render("Selected Directory")}
		if w >= 48 {
			key := func(text string) string { return s.secondary.Render(fitToWidth("  "+text, 16)) }
			if h >= 21 {
				details = append(details, "")
			}
			details = append(details, key("Path")+truncateToWidth(selected.Dir, w-16), key("Priority")+count,
				key("Permissions")+pathPermissions(selected), key("Status")+ansi.Truncate(status, w-16, "…"))
			if h >= 22 {
				details = append(details, "")
			}
		} else {
			details = append(details, truncateToWidth(selected.Dir, w), pathPermissions(selected), status)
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

func (p *pathManager) reference(s *styles, w, h int) (string, []string) {
	if p.screen == pathStage {
		if p.job != nil {
			return "Review Job PATH", p.jobReview(s, w)
		}
		return "Review PATH Changes", p.stageLines(s, w, h)
	}
	if p.screen == pathHelp {
		lines := []string{s.name.Render("Search priority")}
		lines = append(lines, pathWrap("The first matching executable wins. New directories go last.", w)...)
		for _, item := range []string{"↑↓/jk Navigate", "a Add directories", "i Import PATH", "Enter Edit directory", "d Remove", "K Move up", "J Move down", "v Preview PATH", "Esc Back"} {
			key, text, _ := strings.Cut(item, " ")
			lines = append(lines, s.key.Render(fitToWidth(key, 7))+text)
		}
		if p.global != nil {
			lines = append(lines, s.key.Render("s      ")+"Review and stage")
			if p.global.canReset() {
				lines = append(lines, s.key.Render("R      ")+"Restore default")
			}
		}
		if p.job != nil {
			lines = append(lines, s.key.Render("s      ")+"Review job PATH")
			if p.job.current != "" {
				lines = append(lines, s.key.Render("R      ")+"Use inherited PATH")
			}
		}
		return "PATH Shortcuts", lines
	}
	title, result := "PATH Preview", p.draft
	if p.screen == pathImportReview {
		return "Review PATH Import", p.importSummary(s, w, h)
	}
	if p.screen == pathReview {
		title, result = "Review PATH Changes", p.candidate
	}
	if len(result.Entries) == 0 {
		return title, []string{"No directories"}
	}
	lines := []string{s.name.Render("Generated PATH"), ""}
	value := "PATH=" + result.Value
	if p.job != nil {
		value = "export PATH='" + result.Value + "'"
	}
	for _, line := range pathWrap(value, w) {
		lines = append(lines, s.text.Render(line))
	}
	var warnings []string
	for i, entry := range result.Entries {
		for _, reason := range pathWarnings(entry) {
			for _, line := range pathWrap(fmt.Sprintf("! %d: %s", i+1, reason), w) {
				warnings = append(warnings, s.warning.Render(line))
			}
		}
	}
	lines = append([]string{s.secondary.Render(pathSummary(result.Entries, w)), ""}, lines...)
	if len(warnings) > 0 {
		lines = append(lines, "", s.warning.Render("Warnings"))
		lines = append(lines, warnings...)
	}
	return title, lines
}
