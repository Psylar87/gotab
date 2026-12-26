package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// An empty role inherits the terminal default. Lip Gloss accepts both RGB
// values and ANSI palette indices, so a theme need not paint a background.
type theme struct {
	background                       lipgloss.TerminalColor
	text, secondary, border          lipgloss.Color
	success, failure, info, warning  lipgloss.Color
	accent, selection, pending, name lipgloss.Color
}

func mocha() theme {
	return theme{
		// Automatic conversion picks 232 (nearly black) for Mocha.
		background: lipgloss.CompleteColor{TrueColor: "#1e1e2e", ANSI256: "235", ANSI: "0"},
		text:       "#cdd6f4",
		secondary:  "#bac2de",
		border:     "#7f849c",
		success:    "#a6e3a1",
		failure:    "#f38ba8",
		info:       "#74c7ec",
		warning:    "#f9e2af",
		accent:     "#cba6f7",
		selection:  "#74c7ec",
		pending:    "#fab387",
		name:       "#b4befe",
	}
}

// Build once per theme change. All screens use the same model-local styles.
type styles struct {
	renderer                        *lipgloss.Renderer
	whitespace                      []lipgloss.WhitespaceOption
	base, text, secondary, border   lipgloss.Style
	success, failure, info, warning lipgloss.Style
	key, selection, pending, name   lipgloss.Style
}

func newStyles(r *lipgloss.Renderer, t theme) *styles {
	s := &styles{renderer: r, base: r.NewStyle()}
	if t.background != nil {
		s.base = s.base.Background(t.background)
		s.whitespace = []lipgloss.WhitespaceOption{lipgloss.WithWhitespaceBackground(t.background)}
	}
	foreground := func(color lipgloss.Color) lipgloss.Style {
		if color == "" {
			return s.base
		}
		return s.base.Foreground(color)
	}
	s.text = foreground(t.text)
	s.secondary = foreground(t.secondary)
	s.border = foreground(t.border)
	s.success = foreground(t.success)
	s.failure = foreground(t.failure)
	s.info = foreground(t.info)
	s.warning = foreground(t.warning)
	s.key = foreground(t.accent).Bold(true)
	s.selection = foreground(t.selection)
	s.pending = foreground(t.pending)
	s.name = foreground(t.name).Bold(true)
	return s
}

// Lip Gloss ends each styled span with a full reset. Resume the row's text
// and background after those resets, leaving the outermost reset intact.
func (s *styles) rowStyle() *strings.Replacer {
	const reset = "\x1b[0m"
	resume := strings.TrimSuffix(s.text.Render(""), reset)
	return strings.NewReplacer(reset, reset+resume, ansi.ResetStyle, ansi.ResetStyle+resume)
}

func (m *Model) applyTheme(t theme) {
	m.styles = newStyles(m.styles.renderer, t)
	// These views retain styled text between renders.
	switch m.CurrentView {
	case ViewAdd, ViewEdit:
		for i := range m.form.inputs {
			m.form.inputs[i].TextStyle = m.styles.text
		}
	case ViewChanges:
		m.layoutReview()
	case ViewLogs:
		m.layoutLogs()
	}
}
