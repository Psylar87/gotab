package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// NewModelWithPreferences enables persistence only for an explicit data directory.
// NO_COLOR is handled by the renderer independently of theme selection.
func NewModelWithPreferences(editor *cron.Editor, dir string) *Model {
	m := NewModel(editor)
	m.preferenceDir = dir
	settings, err := config.Load(dir)
	m.settings = settings
	editor.SetDisplayZone(settings.DisplayZone)
	m.Jobs = editor.Jobs()
	if err != nil {
		m.themeWarning = err.Error()
	}
	id := settings.Theme
	if override := os.Getenv("GOTAB_THEME"); override != "" {
		entry := themeByID(override)
		if entry.id == override {
			m.themeOverride = true
			m.themeID = entry.id
			m.applyTheme(entry.palette)
			return m
		}
		m.themeWarning = "Unknown GOTAB_THEME; ignoring override"
	}
	if id != "" {
		entry := themeByID(id)
		if entry.id != id {
			m.themeWarning = "Unknown theme in config.toml; using Mocha"
		}
		m.themeID = entry.id
		m.applyTheme(entry.palette)
	}
	return m
}

func (m *Model) saveTheme() {
	m.themeWarning = ""
	if m.themeOverride {
		m.InfoMsg = "Theme applied for this session only (GOTAB_THEME)"
		return
	}
	if m.preferenceDir != "" {
		if err := config.SaveTheme(m.preferenceDir, m.themeID); err != nil {
			m.themeWarning = "Theme not saved: " + err.Error()
		}
	}
}

func (m *Model) openThemes() {
	m.CurrentView = ViewThemes
	for i, entry := range builtinThemes() {
		if entry.id == m.themeID {
			m.themeCursor = i
			return
		}
	}
}

func (m *Model) updateThemes(key string) {
	if m.styles.renderer.ColorProfile() == termenv.ANSI {
		if key == "enter" || key == "esc" || key == "escape" {
			m.CurrentView = ViewList
		}
		return
	}
	entries := builtinThemes()
	switch key {
	case "up", "k":
		m.themeCursor = (m.themeCursor + len(entries) - 1) % len(entries)
	case "down", "j":
		m.themeCursor = (m.themeCursor + 1) % len(entries)
	case "enter":
		m.themeID = entries[m.themeCursor].id
		m.saveTheme()
		m.CurrentView = ViewList
		return
	case "esc", "escape":
		m.applyTheme(themeByID(m.themeID).palette)
		m.CurrentView = ViewList
		return
	default:
		return
	}
	m.applyTheme(entries[m.themeCursor].palette)
}

func (m *Model) renderNativeTheme(w, h int) (string, string) {
	s := m.styles
	active := s.name.Render("Terminal Native")
	preferred := s.name.Render(themeByID(m.themeID).label)
	label := "Preferred theme"
	if m.themeOverride {
		label = "GOTAB_THEME"
	}
	back := s.key.Render("Esc") + " Back"
	const requirement = "Other themes require 256 colors or TrueColor."
	if w < len(requirement) || h < 9 {
		return "Themes · 16 colors", strings.Join([]string{
			"Active: " + active,
			strings.TrimSuffix(label, " theme") + " (unchanged):",
			preferred,
			"Other themes require",
			"256 colors or TrueColor.",
			back,
		}, "\n")
	}
	return "Themes", strings.Join([]string{
		"Active theme     " + active,
		fitToWidth(label, 17) + preferred,
		"",
		"Your terminal is using 16 colors.",
		requirement,
		"",
		"Your theme preference is unchanged.",
		"",
		back,
	}, "\n")
}

func (m *Model) renderThemes(w, h int) (string, string) {
	s := m.styles
	if s.renderer.ColorProfile() == termenv.ANSI {
		return m.renderNativeTheme(w, h)
	}
	entries := builtinThemes()
	title := "Themes"
	if m.themeOverride {
		title += " (session)"
	}
	visible := min(len(entries), h-1)
	start := min(max(0, m.themeCursor-visible/2), len(entries)-visible)
	if visible < len(entries) {
		title += fmt.Sprintf(" · %d/%d", m.themeCursor+1, len(entries))
	}
	var lines []string
	for i := start; i < start+visible; i++ {
		entry := entries[i]
		lines = append(lines, s.themeRow(entry, w, i == m.themeCursor, entry.id == m.themeID))
	}
	if len(lines)+1 < h {
		lines = append(lines, "")
	}
	footer := s.key.Render("↑/↓ j/k") + " Navigate   " + s.key.Render("Enter") + " Apply   " + s.key.Render("Esc") + " Cancel"
	if lipgloss.Width(footer) > w {
		footer = s.key.Render("↑↓") + " " + s.key.Render("Enter") + " Apply " + s.key.Render("Esc") + " Back"
	}
	return title, strings.Join(append(lines, footer), "\n")
}

func (s *styles) themeRow(entry builtinTheme, w int, preview, applied bool) string {
	prefix, label := "  ", entry.label
	if w < 30 {
		label = strings.TrimPrefix(label, "Catppuccin ")
	}
	if preview {
		prefix = s.selection.Render("▸ ")
		label = s.selection.Bold(true).Render(label)
	}
	if entry.id == defaultThemeID {
		label += s.secondary.Render(" (Default)")
	}
	row := prefix + label
	if w >= 43 && s.renderer.ColorProfile() != termenv.Ascii {
		row += strings.Repeat(" ", w-12-lipgloss.Width(row))
		p := entry.palette
		for _, color := range []lipgloss.Color{p.accent, p.selection, p.success, p.warning, p.failure} {
			row += s.base.Foreground(color).Render("●") + " "
		}
	}
	if applied {
		row += strings.Repeat(" ", w-1-lipgloss.Width(row)) + s.success.Render("✓")
	}
	return row
}
