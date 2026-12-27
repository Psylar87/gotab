package tui

import (
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/pathlist"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const jobPercentError = "cron treats % as input; choose a different directory"

type jobPaths struct {
	confirmed     []string
	name, current string
	inherited     cron.PathScope
	empty, reset  bool
	reviewed      pathlist.Result
}

func (f *jobForm) customPath() string {
	if f.path != nil {
		return f.path.Value
	}
	if f.original != nil {
		return f.original.CustomPath
	}
	return ""
}

func (m *Model) formPathRow(w int) string {
	f, s := &m.form, m.styles
	label, value, style := "Job PATH", "Inherited", s.text
	if f.original != nil && f.original.PathMismatch {
		return m.formLabel(label, f.active == jobPath) + s.warning.Render(truncateToWidth("⚠ Unverified PATH override", w-formIndent))
	}
	if path := f.customPath(); path != "" {
		value, style = customPathSummary(path, w-formIndent), s.info
	}
	if f.active == jobPath {
		style = s.selection.Bold(true)
	}
	if lipgloss.Width(value)+2 <= w-formIndent {
		value += " ›"
	}
	return m.formLabel(label, f.active == jobPath) + style.Render(value)
}

func (m *Model) openJobPaths() tea.Cmd {
	f := &m.form
	id := ""
	if f.original != nil {
		if f.original.PathMismatch {
			f.problem = "Unverified PATH. Review the full command with crontab -e."
			return nil
		}
		id = f.original.ID
	}
	ctx, err := m.editor.JobPathContext(id)
	if err == nil {
		err = ctx.CheckShell()
	}
	if err != nil {
		f.problem = err.Error()
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	j := &jobPaths{name: strings.TrimSpace(f.value(name)), current: f.customPath(), inherited: ctx.Inherited}
	if j.name == "" {
		j.name = "New job"
	}
	j.empty = j.inherited.DraftValue() == ""
	p := &pathManager{home: home, job: j, screen: pathJobStart}
	m.paths, m.CurrentView = p, ViewPaths
	if j.current != "" {
		return p.loadJobPath(j.current)
	}
	return nil
}

func (p *pathManager) startJobKey(key string) tea.Cmd {
	j := p.job
	switch key {
	case "up", "down", "k", "j":
		if j.inherited.DraftValue() != "" {
			j.empty = !j.empty
		}
	case "enter":
		if j.empty {
			p.accept(pathlist.Result{}, 0)
			return nil
		}
		return p.loadJobPath(j.inherited.DraftValue())
	}
	return nil
}

// Each request belongs to one manager. A late reply cannot update a
// canceled form or a different job's directory list.
func (p *pathManager) loadJobPath(value string) tea.Cmd {
	req := &pathRequest{dirs: strings.Split(value, ":"), submit: true}
	p.pending, p.problem = req, ""
	return func() tea.Msg {
		if strings.Contains(value, "%") {
			return pathLoaded{request: req, err: errors.New(jobPercentError)}
		}
		result, err := pathlist.Check(req.dirs)
		return pathLoaded{req, result, err}
	}
}

func (m *Model) reviewJobPath(reset bool) tea.Cmd {
	p := m.paths
	if m.external.changed {
		p.show(pathList)
		p.problem = "Crontab changed externally. Reload before staging."
		return nil
	}
	if reset {
		if p.job.current == "" {
			p.problem = "This job already inherits PATH."
			return nil
		}
		if p.draft.Value != p.original.Value {
			p.problem = "Discard directory edits before restoring inheritance."
			return nil
		}
		if p.screen == pathStage {
			m.applyJobPath(pathlist.Result{})
			return nil
		}
		p.job.reset = true
		p.show(pathStage)
		return nil
	}
	if p.draft.Value == "" {
		p.problem = "Add a directory first."
		return nil
	}
	p.job.reset = false
	return p.loadJobPath(p.draft.Value)
}

func (m *Model) finishJobPath(msg pathLoaded) {
	p := m.paths
	j := p.job
	if p.screen == pathJobStart {
		if msg.err != nil {
			j.empty = true
			p.problem = msg.err.Error()
			return
		}
		p.original = msg.result
		p.accept(msg.result, 0)
		return
	}
	if msg.err != nil || m.external.changed {
		p.show(pathList)
		p.problem = "Crontab changed externally. Reload before staging."
		if msg.err != nil {
			p.problem = msg.err.Error()
		}
		return
	}
	if p.screen == pathStage && reflect.DeepEqual(j.reviewed, msg.result) {
		m.applyJobPath(msg.result)
		return
	}
	changed := p.screen == pathStage
	j.reviewed = msg.result
	p.show(pathStage)
	if changed {
		p.problem = "PATH checks changed. Review again."
	}
}

func (m *Model) applyJobPath(result pathlist.Result) {
	m.form.path = &result
	m.leavePaths()
	m.form.focus(frequency)
}

func (j *jobPaths) comparison() (beforeDirs, afterDirs []string) {
	before := j.current
	if before == "" {
		before = j.inherited.DraftValue()
	}
	after := j.reviewed.Value
	if j.reset {
		if j.inherited.Line == 0 {
			return nil, nil
		}
		after = j.inherited.Value
	}
	return strings.Split(before, ":"), strings.Split(after, ":")
}

// Starting empty or replacing an entry can omit system directories without
// going through the ordinary remove prompt.
func (j *jobPaths) omittedSystemDirs() []string {
	before, after := j.comparison()
	var omitted []string
	for _, dir := range []string{"/usr/bin", "/bin"} {
		if slices.Contains(before, dir) && !slices.Contains(after, dir) && !slices.Contains(j.confirmed, dir) {
			omitted = append(omitted, dir)
		}
	}
	return omitted
}

func (j *jobPaths) inheritedLabel() string {
	if j.inherited.Line == 0 {
		return "Cron default (unknown)"
	}
	if j.inherited.Value == "" {
		return "PATH= (empty)"
	}
	return j.inherited.Value
}

func (p *pathManager) jobStart(s *styles, w, h int) string {
	j := p.job
	copyLabel := "Copy inherited PATH"
	source := "Inherited PATH: " + j.inheritedLabel()
	if j.inherited.Line == 0 {
		copyLabel = "Use system directories"
		source = j.inherited.DraftValue() + " (assumed)"
	} else if j.inherited.Value == "" {
		copyLabel = "Inherited PATH is empty"
	}
	if w >= 40 && j.inherited.DraftValue() != "" && p.problem == "" {
		copyLabel += " (recommended)"
	}
	lines := []string{}
	if h >= 11 {
		lines = append(lines, s.name.Render(truncateToWidth(terminalText(j.name), w)), s.border.Render(strings.Repeat("─", w)))
	}
	if h >= 8 {
		lines = append(lines, s.secondary.Render(truncateToWidth(terminalText(source), w)))
	}
	if h >= 11 {
		lines = append(lines, "")
	}
	for i, label := range []string{copyLabel, "Start empty"} {
		prefix, style := "  ", s.text
		if (i == 1) == j.empty {
			prefix, style = "▸ ", s.selection.Bold(true)
		}
		lines = append(lines, style.Render(prefix+truncateToWidth(label, w-2)))
	}
	if h >= 11 {
		lines = append(lines, "", s.secondary.Render(truncateToWidth("A custom PATH stays independent of future global changes.", w)))
	}
	if p.problem != "" {
		lines = append(lines, s.warning.Render(truncateToWidth(terminalText(p.problem), w)))
	} else if p.pending != nil {
		lines = append(lines, s.info.Render("Checking directories…"))
	}
	if j.current != "" && p.pending == nil {
		lines = append(lines, s.key.Render("R")+" Restore inheritance")
	}
	footer := pathKeys(s, w, "Enter Select", "Esc Back")
	if w >= 38 {
		footer = pathKeys(s, w, "↑↓ Move", "Enter Select", "Esc Back")
	}
	if len(lines)+1 < h {
		lines = append(lines, "")
	}
	return strings.Join(append(lines, footer), "\n")
}

func (p *pathManager) jobReview(s *styles, w int) []string {
	j := p.job
	current := "Inherited · " + j.inheritedLabel()
	if j.current != "" {
		current = "Custom · " + j.current
	}
	after := "Custom · " + j.reviewed.Value
	note := "Only this job uses this copy. Global PATH edits will not update it."
	if j.reset {
		after = "Inherited · " + j.inheritedLabel()
		note = "This job will follow the PATH in effect at its position in the crontab."
	}
	lines := []string{s.name.Render(truncateToWidth(terminalText(j.name), w))}
	add := func(text string, style lipgloss.Style) {
		for _, part := range strings.Split(ansi.Wrap(terminalText(text), w, ""), "\n") {
			lines = append(lines, style.Render(part))
		}
	}
	if p.problem != "" {
		add(p.problem, s.warning)
	}
	if omitted := j.omittedSystemDirs(); len(omitted) > 0 {
		add("! Removing "+strings.Join(omitted, " and ")+" may break common commands. Press y to apply.", s.warning)
	}
	rule := s.border.Render(strings.Repeat("─", w))
	lines = append(lines, rule, s.name.Render("Current PATH"))
	add(current, s.text)
	lines = append(lines, "", s.name.Render("Proposed PATH"))
	add(after, s.text)
	lines = append(lines, rule)
	if _, _, priority := pathDelta(j.comparison()); priority {
		add("! Search order changed. The job may run a different program.", s.warning)
	}
	add(note, s.secondary)
	if !j.reset {
		add("This also applies to manual runs. The command can override PATH.", s.secondary)
		for _, entry := range j.reviewed.Entries {
			for _, reason := range pathWarnings(entry) {
				add("! "+entry.Dir+" — "+reason, s.warning)
			}
		}
	} else if j.inherited.Line != 0 && j.inherited.Value == "" {
		add("! An empty PATH can search the working directory.", s.warning)
	} else if j.inherited.Line == 0 {
		add("! Cron's default may omit directories this job needs.", s.warning)
	}
	lines = append(lines, "")
	add("Apply returns to the form. Save the job to stage your changes.", s.secondary)
	lines = append(lines, "")
	return lines
}
