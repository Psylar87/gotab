package tui

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

type environmentPanel struct {
	job    string
	vars   map[string]string
	custom []string
	offset int
	reveal bool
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
	m.environment = environmentPanel{job: job.Name, vars: vars}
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
		p.offset = len(p.lines(w))
	}
	p.offset = max(0, min(p.offset, len(p.lines(w))-page))
}

func environmentValue(s string) string {
	if s == "" {
		return "(empty)"
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '�'
		}
		return r
	}, s)
}

func brewHint(dir string) string {
	switch strings.TrimRight(dir, "/") {
	case "/opt/homebrew/bin", "/opt/homebrew/sbin":
		return "  · Homebrew (Apple Silicon)"
	case "/usr/local/bin", "/usr/local/sbin":
		return "  · Homebrew prefix (Intel Mac)"
	case "/home/linuxbrew/.linuxbrew/bin", "/home/linuxbrew/.linuxbrew/sbin":
		return "  · Homebrew (Linux)"
	}
	return ""
}

var standardVariables = []string{"SHELL", "HOME", "MAILTO", "TZ", "CRON_TZ", "PATH"}

func (p environmentPanel) lines(w int) []string {
	const indent = 11
	var lines []string
	add := func(label, value string) {
		for _, part := range strings.Split(ansi.Wrap(value, max(1, w-indent), ""), "\n") {
			lines = append(lines, StyleHelp.Render(fitToWidth(label, indent))+part)
			label = ""
		}
	}
	lines = append(lines, StyleInfo.Render(truncateToWidth("Crontab declarations", w)), "")
	for _, key := range standardVariables {
		value, set := p.vars[key]
		if !set {
			if key != "TZ" && key != "CRON_TZ" {
				add(key, "Not declared")
			}
			continue
		}
		switch {
		case key == "MAILTO" && value == "":
			add(key, "Disabled (empty)")
		case key == "PATH":
			label := key
			for _, dir := range strings.Split(value, ":") {
				add(label, environmentValue(dir)+brewHint(dir))
				label = ""
			}
		default:
			add(key, environmentValue(value))
		}
	}
	if _, set := p.vars["PATH"]; !set {
		lines = append(lines, strings.Split(ansi.Wrap("Cron may omit Homebrew paths. Use an absolute executable path or set PATH in crontab.", w, ""), "\n")...)
	}
	if len(p.custom) > 0 {
		lines = append(lines, "", StyleInfo.Render("Other variables"))
	}
	for _, key := range p.custom {
		value := "(hidden)"
		if p.reveal {
			value = environmentValue(p.vars[key])
		}
		lines = append(lines, strings.Split(ansi.Wrap(key+" = "+value, w, ""), "\n")...)
	}
	lines = append(lines, "")
	note := "Manual runs use sh and gotab’s environment, not these declarations."
	for _, line := range strings.Split(ansi.Wrap(note, w, ""), "\n") {
		lines = append(lines, StyleHelp.Render(line))
	}
	return lines
}

func (p environmentPanel) render(w, h int) string {
	all := p.lines(w)
	page := max(1, h-3)
	start := max(0, min(p.offset, len(all)-page))
	end := min(len(all), start+page)
	position := ""
	if len(all) > page {
		position = fmt.Sprintf("  %d–%d/%d", start+1, end, len(all))
	}
	title := styleName.Render(truncateToWidth(environmentValue(p.job), w-len(position))) + position
	lines := append([]string{title}, all[start:end]...)
	action := "Reveal"
	if p.reveal {
		action = "Hide"
	}
	help := "↑↓ Scroll   v " + action + " custom values   Esc Back"
	if w < 44 {
		help = "↑↓  v " + action + "  Esc Back"
	}
	if len(p.custom) == 0 {
		help = "↑↓ Scroll   Esc Back"
	}
	return strings.Join(append(lines, "", StyleHelp.Render(help)), "\n")
}
