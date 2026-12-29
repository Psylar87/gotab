package tui

import (
	"math"
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/cellbuf"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/require"
)

func TestBuiltinThemes(t *testing.T) {
	ids := []string{
		"catppuccin-mocha", "catppuccin-macchiato",
		"catppuccin-frappe", "catppuccin-latte", "tokyo-night",
		"dracula", "nord", "gruvbox-dark", "terminal-native",
	}
	entries := builtinThemes()
	require.Len(t, entries, len(ids))
	for i, entry := range entries {
		require.Equal(t, ids[i], entry.id)
		require.NotEmpty(t, entry.label)
		require.Equal(t, entry, themeByID(entry.id))
	}
	require.Equal(t, entries[0], themeByID(""))
	require.Equal(t, entries[0], themeByID("unknown"))
}

func TestBuiltinThemeRendering(t *testing.T) {
	editor, err := cron.Open(&testTable{text: "@reboot /bin/echo sample\n"}, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	m.styles = newStyles(colorRenderer(), mocha())
	original := m.View()
	for _, entry := range builtinThemes() {
		for _, profile := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
			t.Run(entry.id+"/"+profile.Name(), func(t *testing.T) {
				m.styles.renderer.SetColorProfile(profile)
				m.applyTheme(entry.palette)
				view := m.View()
				require.Equal(t, ansi.Strip(original), ansi.Strip(view))
				switch {
				case profile == termenv.Ascii:
					require.Equal(t, ansi.Strip(original), view)
				case entry.id == "terminal-native" || profile == termenv.ANSI:
					require.Contains(t, view, "\x1b[36m▸")
					require.NotContains(t, view, "38;")
					require.NotContains(t, view, "48;")
					require.Equal(t, lipgloss.NoColor{}, m.styles.text.GetForeground())
					require.Equal(t, lipgloss.NoColor{}, m.styles.base.GetBackground())
					require.Empty(t, m.styles.whitespace)
				default:
					checkBackground(t, m)
					checkContrast(t, m.styles)
				}
			})
		}
	}
	m.styles.renderer.SetColorProfile(termenv.TrueColor)
	m.applyTheme(themeByID(defaultThemeID).palette)
	require.Equal(t, original, m.View())
}

func TestLatteErrorColors(t *testing.T) {
	r := colorRenderer()
	latte := themeByID("catppuccin-latte").palette
	r.SetColorProfile(termenv.ANSI256)
	s := newStyles(r, latte)
	require.Contains(t, s.failure.Render("error"), "38;5;125;")
	require.NotEqual(t, s.pending.Render("error"), s.failure.Render("error"))
	r.SetColorProfile(termenv.TrueColor)
	require.Equal(t, lipgloss.Color("#d20f39"), newStyles(r, latte).failure.GetForeground())
}

// Evaluate the colors actually emitted, including xterm palette conversion.
func checkContrast(t *testing.T, s *styles) {
	t.Helper()
	sample := cellbuf.NewBuffer(1, 1)
	for role, style := range map[string]lipgloss.Style{
		"text": s.text, "secondary": s.secondary, "border": s.border,
		"success": s.success, "error": s.failure, "info": s.info, "warning": s.warning,
		"key": s.key, "selection": s.selection, "pending": s.pending, "name": s.name,
	} {
		cellbuf.SetContent(sample, style.Render("x"))
		cell := sample.Cell(0, 0).Style
		require.NotNil(t, cell.Fg, role)
		require.NotNil(t, cell.Bg, role)
		fg, bg := luminance(cell.Fg), luminance(cell.Bg)
		ratio := (max(fg, bg) + 0.05) / (min(fg, bg) + 0.05)
		minimum := 4.5
		if role == "border" {
			minimum = 3
		}
		if ratio < minimum {
			t.Errorf("%s: contrast %.2f < %.1f (%v on %v)", role, ratio, minimum, cell.Fg, cell.Bg)
		}
	}
}

func luminance(c ansi.Color) float64 {
	linear := func(v uint32) float64 {
		x := float64(v) / 65535
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	r, g, b, _ := c.RGBA()
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}
