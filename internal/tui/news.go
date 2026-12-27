package tui

import (
	"strings"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/Psylar87/gotab/internal/release"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type newsPanel struct {
	notes   release.Notes
	offset  int
	disable bool
	problem string
}

// ReleaseOnLaunch is only called for interactive launches after opening the
// table. A state error must never block editing or cause repeated prompts.
func (m *Model) ReleaseOnLaunch(build string, existing bool) {
	upgraded, err := config.RecordLaunch(m.preferenceDir, build, existing)
	if err != nil {
		m.InfoMsg = "Could not update state.toml. Press w for What's New."
		return
	}
	if upgraded && m.settings.ShowWhatsNew {
		m.openNews()
		if m.news != nil && m.news.notes.Version != strings.TrimPrefix(build, "v") {
			m.news = nil
		}
	}
}

func (m *Model) openNews() {
	notes, err := release.Current()
	if err != nil {
		m.ErrMsg = "Release highlights are unavailable."
		return
	}
	m.news = &newsPanel{notes: notes, disable: !m.settings.ShowWhatsNew}
}

func (m *Model) updateNews(key string) {
	p := m.news
	if isEscKey(key) {
		m.news = nil
		return
	}
	if _, _, visible := m.panel(); !visible {
		return
	}
	switch key {
	case "up", "k":
		p.offset = max(0, p.offset-1)
	case "down", "j":
		p.offset++
	case " ":
		if m.settings.ShowWhatsNew {
			p.disable = !p.disable
			p.problem = ""
		}
	case "enter":
		if p.disable && m.settings.ShowWhatsNew {
			if err := config.DisableWhatsNew(m.preferenceDir); err != nil {
				p.problem = "Can't save. Esc to close"
				return
			}
			m.settings.ShowWhatsNew = false
		}
		m.news = nil
	}
}

func (m *Model) newsFrame() string {
	p, s := m.news, m.styles
	w, h := min(60, m.Width-6), m.Height-4
	title := "What's New in gotab v" + p.notes.Version
	if lipgloss.Width(title) > w {
		title = truncateToWidth("What's New · v"+p.notes.Version, w)
	}
	divider := s.border.Render(strings.Repeat("─", w))
	var rows []string
	add := func(style lipgloss.Style, indent, text string) {
		for _, line := range strings.Split(ansi.Wrap(text, w-len(indent), ""), "\n") {
			rows = append(rows, indent+style.Render(line))
		}
	}
	add(s.name, "", p.notes.Title)
	rows = append(rows, divider)
	for i, item := range p.notes.Highlights {
		if i > 0 && h >= 19 {
			rows = append(rows, "")
		}
		add(s.key, "", "◆ "+item.Title)
		add(s.text, "  ", item.Description)
	}
	check := "[ ]"
	if p.disable {
		check = "[x]"
	}
	label := "Don't show What's New after future updates"
	if w < len(label)+4 {
		label = "Hide future popups"
	}
	toggle := s.key.Render(check) + " " + label
	keys := []string{s.key.Render("Enter") + " Continue", s.key.Render("Esc") + " Close"}
	if !m.settings.ShowWhatsNew {
		toggle = s.secondary.Render(truncateToWidth("Popups off · enable in config.toml", w))
	} else {
		keys = append([]string{s.key.Render("Space") + " Toggle"}, keys...)
	}
	footer := spreadShortcuts(w, keys)
	if lipgloss.Width(footer) > w {
		footer = "Space ✓  Enter OK  Esc ×"
		if !m.settings.ShowWhatsNew {
			footer = "Enter OK    Esc Close"
		}
	}
	bottom := []string{divider, toggle}
	if p.problem != "" {
		bottom = append([]string{s.failure.Render(p.problem)}, bottom...)
	}
	visible := h - len(bottom) - 1 // Reserve the shortcut row.
	if visible > len(rows) {
		bottom = append(bottom, "")
	}
	bottom = append(bottom, footer)
	p.offset = min(p.offset, max(0, len(rows)-visible))
	if visible < len(rows) {
		hint := s.secondary.Render("↑↓ Scroll ")
		bottom[len(bottom)-3] = hint + s.border.Render(strings.Repeat("─", w-lipgloss.Width(hint)))
	}
	end := min(p.offset+visible, len(rows))
	body := append(rows[p.offset:end:end], bottom...)
	return s.frame(title, strings.Join(body, "\n"), w)
}

func (m *Model) overlayNews(screen string) string {
	panel := m.newsFrame()
	width := lipgloss.Width(panel)
	left := (m.Width - width) / 2
	lines := strings.Split(ansi.Strip(screen), "\n")
	window := strings.Split(panel, "\n")
	top := (len(lines) - len(window)) / 2
	dim := m.styles.secondary.Faint(true)
	for i, line := range lines {
		if i < top || i >= top+len(window) {
			lines[i] = dim.Render(line)
			continue
		}
		before := ansi.Cut(line, 0, left)
		after := ansi.Cut(line, left+width, m.Width)
		lines[i] = dim.Render(fitToWidth(before, left)) + window[i-top] +
			dim.Render(strings.Repeat(" ", max(0, m.Width-left-width-lipgloss.Width(after)))+after)
	}
	return strings.Join(lines, "\n")
}
