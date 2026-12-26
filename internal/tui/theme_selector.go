package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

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
	entries := builtinThemes()
	switch key {
	case "up", "k":
		m.themeCursor = (m.themeCursor + len(entries) - 1) % len(entries)
	case "down", "j":
		m.themeCursor = (m.themeCursor + 1) % len(entries)
	case "enter":
		m.themeID = entries[m.themeCursor].id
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

func (m *Model) renderThemes(w, h int) (string, string) {
	entries := builtinThemes()
	s := m.styles
	title := "Themes"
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
