package tui

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type environmentPanel struct {
	job          string
	stopped      bool
	vars         map[string]string
	local        cron.LocalEnvironment
	zone         string
	zoneNote     string
	custom       []string
	offset       int
	reveal       bool
	jobPath      string
	pathMismatch bool
}

func (m *Model) openEnvironment() {
	job := m.GetSelectedJob()
	if job == nil {
		return
	}
	vars, err := m.editor.Environment(job.ID)
	if err != nil {
		m.ErrMsg = err.Error()
		return
	}
	search := vars
	if job.CustomPath != "" {
		search = maps.Clone(vars)
		search["PATH"] = job.CustomPath
	}
	m.environment = environmentPanel{
		job: job.Name, stopped: job.Stopped, vars: vars,
		local:   cron.InspectLocal(job.Command, search),
		jobPath: job.CustomPath, pathMismatch: job.PathMismatch,
	}
	if job.Schedule != "@reboot" {
		m.environment.zone = "Unknown"
		if job.Zone.Location != nil {
			m.environment.zone = job.Zone.Location.String()
		}
		m.environment.zoneNote = job.Zone.Note
	}
	for _, key := range slices.Sorted(maps.Keys(vars)) {
		if !slices.Contains(standardVariables, key) {
			m.environment.custom = append(m.environment.custom, key)
		}
	}
	m.CurrentView = ViewEnvironment
}

func (m *Model) updateEnvironment(key string) {
	p := &m.environment
	w, h := m.contentAreaSize()
	page := max(1, h-3)
	switch key {
	case "esc", "e":
		m.environment = environmentPanel{}
		m.CurrentView = ViewList
		return
	case "v":
		p.reveal = !p.reveal
	case "up", "k":
		p.offset--
	case "down", "j":
		p.offset++
	case "pgup":
		p.offset -= page
	case "pgdown":
		p.offset += page
	case "home":
		p.offset = 0
	case "end":
		p.offset = len(p.lines(m.styles, w))
	}
	p.offset = max(0, min(p.offset, len(p.lines(m.styles, w))-page))
}

func environmentValue(s string) string {
	if s == "" {
		return "(empty)"
	}
	return terminalText(s)
}

// Sanitize plain text before styling. Never change the editor's original bytes.
func terminalText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '�'
		}
		return r
	}, s)
}

var standardVariables = []string{"SHELL", "HOME", "MAILTO", "TZ", "CRON_TZ", "PATH"}

func (p environmentPanel) lines(s *styles, w int) []string {
	w = max(w, 24)
	pad := ""
	if w >= 48 {
		pad = "  "
	}
	indent := 12 + len(pad)
	var lines []string
	rule := s.border.Render(strings.Repeat("─", w))
	section := func(title string) {
		lines = append(lines, rule, s.name.Render(title))
	}
	note := func(value string, style lipgloss.Style) {
		for _, part := range strings.Split(ansi.Wrap(value, w-len(pad), ""), "\n") {
			lines = append(lines, pad+style.Render(part))
		}
	}
	declared := s.success.Render("Declared")
	detected := s.info.Render("Detected")
	inferred := s.warning.Render("Default*")
	add := func(label, value, source string) {
		width := w - indent
		if w >= 42 && source != "" {
			width -= 10
		}
		for _, part := range strings.Split(ansi.Wrap(value, width, ""), "\n") {
			line := s.secondary.Render(fitToWidth(pad+label, indent)) + part
			if source != "" && w >= 42 {
				line += strings.Repeat(" ", max(0, w-lipgloss.Width(line)-lipgloss.Width(source))) + source
				source = ""
			}
			lines = append(lines, line)
			label = ""
		}
		if source != "" {
			lines = append(lines, strings.Repeat(" ", indent)+source)
		}
	}
	addPath := func(label, value, source string) {
		for _, dir := range strings.Split(value, ":") {
			add(label, environmentValue(dir), source)
			label, source = "", ""
		}
	}
	if p.pathMismatch {
		lines = append(lines, rule)
		note("⚠ Unverified PATH override", s.warning.Bold(true))
		note("This job may have been edited outside gotab.", s.text)
		note("Your original command is intact. Review it before making changes.", s.text)
	} else if p.jobPath != "" {
		section("Job PATH")
		addPath("Custom", p.jobPath, "")
		note("Scheduled and manual runs both apply this PATH.", s.secondary)
	}
	section("Environment Variables")
	hasDefaults := false
	for _, key := range standardVariables {
		value, set := p.vars[key]
		label := key
		if key == "PATH" && p.jobPath != "" {
			label = "Cron PATH"
		}
		if !set {
			if key == "HOME" && p.local.Home != "" {
				add(key, environmentValue(p.local.Home), detected)
				continue
			}
			defaults := map[string]string{"SHELL": "/bin/sh", "HOME": "User home", "MAILTO": "Current user", "PATH": "System default"}
			if fallback, ok := defaults[key]; ok {
				add(label, fallback, inferred)
				hasDefaults = true
			}
			continue
		}
		switch {
		case key == "MAILTO" && value == "":
			add(key, "Disabled (empty)", declared)
		case key == "PATH":
			addPath(label, value, declared)
		default:
			add(key, environmentValue(value), declared)
		}
	}
	if p.zone != "" {
		add("Preview TZ", terminalText(p.zone), "")
		if p.zoneNote != "" {
			note(terminalText(p.zoneNote), s.warning)
		}
		if _, declared := p.vars["TZ"]; declared {
			note("TZ applies to the command, not the schedule preview.", s.secondary)
		}
	}
	if len(p.custom) > 0 {
		section("Other Declarations")
	}
	for _, key := range p.custom {
		value := "(hidden)"
		if p.reveal {
			value = environmentValue(p.vars[key])
		}
		note(key+" = "+value, s.text)
	}
	if prefix := p.local.BrewPrefix; prefix != "" {
		section("Homebrew")
		add("Prefix", environmentValue(prefix), detected)
		add("Bin", environmentValue(filepath.Join(prefix, "bin")), "")
		status := "Not explicitly configured"
		if _, ok := p.vars["PATH"]; ok || p.jobPath != "" {
			status = "Does not list Homebrew bin"
			if p.local.BrewInPath {
				status = "Includes Homebrew bin"
			}
		}
		label := "Cron PATH"
		if p.jobPath != "" {
			label = "Job PATH"
		}
		add(label, status, "")
		if tool := p.local.MissingTool; tool != "" {
			note(fmt.Sprintf("%s may be missing from cron's PATH. Try %s.", environmentValue(filepath.Base(tool)), environmentValue(tool)), s.warning)
		}
	}
	lines = append(lines, rule)
	if hasDefaults {
		note("* Expected defaults vary by cron implementation.", s.secondary)
	}
	note("Manual runs start with sh and gotab's environment.", s.secondary)
	return lines
}

func (p environmentPanel) render(s *styles, w, h int) string {
	all := p.lines(s, w)
	page := max(1, h-3)
	start := max(0, min(p.offset, len(all)-page))
	end := min(len(all), start+page)
	position := ""
	if len(all) > page {
		position = fmt.Sprintf("  %d–%d/%d", start+1, end, len(all))
	}
	status := s.jobStatus(p.stopped)
	if w-lipgloss.Width(status+position) < 10 {
		position = ""
	}
	title := s.name.Render(fitToWidth(environmentValue(p.job), w-lipgloss.Width(status+position))) + status + s.secondary.Render(position)
	lines := append([]string{title}, all[start:end]...)
	action := "Reveal"
	if p.reveal {
		action = "Hide"
	}
	help := "Esc Back"
	if len(p.custom) > 0 {
		if w >= 44 {
			action += " custom values"
		}
		help = "v " + action + "  " + help
	}
	if len(all) > page {
		if w >= lipgloss.Width(help)+12 {
			help = "↑↓ Scroll   " + help
		} else {
			help = "↑↓  " + help
		}
	}
	return strings.Join(append(lines, "", s.secondary.Render(help)), "\n")
}
