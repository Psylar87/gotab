package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/require"
)

func TestANSI16PreservesTheme(t *testing.T) {
	dir, launch := preferenceFixture(t)
	require.NoError(t, config.SaveTheme(dir, "catppuccin-latte"))
	path := filepath.Join(dir, "config.toml")
	before, err := os.ReadFile(path)
	require.NoError(t, err)
	for _, override := range []string{"", "dracula"} {
		t.Setenv("GOTAB_THEME", override)
		m := launch()
		preferred := "catppuccin-latte"
		if override != "" {
			preferred = override
		}
		r := colorRenderer()
		r.SetColorProfile(termenv.ANSI)
		m.styles = newStyles(r, themeByID(m.themeID).palette)
		require.Contains(t, m.renderHelp(56, 20), "View theme")
		native := m.View()
		m.applyTheme(themeByID("terminal-native").palette)
		require.Equal(t, native, m.View())
		for _, exit := range []tea.KeyType{tea.KeyEnter, tea.KeyEsc} {
			m.openThemes()
			m.Update(tea.WindowSizeMsg{Width: 30, Height: 10})
			require.Contains(t, m.View(), "Terminal Native")
			require.Contains(t, m.View(), themeByID(preferred).label)
			press(m, tea.KeyDown, exit)
			require.Equal(t, ViewList, m.CurrentView)
			require.Equal(t, preferred, m.themeID)
		}
		after, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, before, after)
		for _, profile := range []termenv.Profile{termenv.ANSI256, termenv.TrueColor} {
			next := launch()
			r.SetColorProfile(profile)
			next.styles = newStyles(r, themeByID(next.themeID).palette)
			require.Equal(t, preferred, next.themeID)
			require.Equal(t, themeByID(preferred).palette.background, next.styles.base.GetBackground())
		}
	}
}

func TestNativeThemeLayout(t *testing.T) {
	_, launch := preferenceFixture(t)
	m := launch()
	r := colorRenderer()
	r.SetColorProfile(termenv.ANSI)
	m.styles = newStyles(r, mocha())
	m.openThemes()
	for _, override := range []bool{false, true} {
		m.themeOverride = override
		for _, entry := range builtinThemes() {
			m.themeID = entry.id
			for _, size := range [][2]int{{30, 10}, {49, 24}, {80, 12}, {80, 24}} {
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				title, body, visible := m.panel()
				require.True(t, visible)
				require.LessOrEqual(t, lipgloss.Width(body), size[0]-6)
				plain := strings.Join(strings.Fields(ansi.Strip(title+" "+body)), " ")
				for _, text := range []string{"Active", "Terminal Native", entry.label,
					"16 colors", "Other themes require 256 colors or TrueColor.", "unchanged", "Esc Back"} {
					require.Contains(t, plain, text)
				}
				require.Equal(t, override, strings.Contains(plain, "GOTAB_THEME"))
				require.Equal(t, !override, strings.Contains(plain, "Preferred"))
				if size == [2]int{80, 24} {
					require.Contains(t, plain, "Active theme Terminal Native")
					require.Contains(t, plain, "Your theme preference is unchanged.")
				}
			}
		}
	}
}

func TestThemeSelectorSession(t *testing.T) {
	table := &testTable{text: strings.Repeat("@reboot echo sample\n", 25)}
	before := table.text
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	m.styles = newStyles(colorRenderer(), mocha())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	key := func(k string) {
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
		require.Nil(t, cmd)
	}
	key("?")
	require.Contains(t, m.View(), "Change theme")
	press(m, tea.KeyEsc)
	m.SelectedIndex = 20
	press(m, tea.KeySpace)
	original := m.View()
	offset := m.ScrollOffset
	require.Positive(t, offset)
	require.True(t, editor.Dirty())
	key("t")
	require.Equal(t, ViewThemes, m.CurrentView)
	require.Contains(t, ansi.Strip(m.View()), "▸ Catppuccin Mocha (Default)")
	require.Equal(t, 45, strings.Count(m.View(), "●"))
	checkBackground(t, m)
	press(m, tea.KeyUp)
	view := ansi.Strip(m.View())
	require.Contains(t, view, "▸ Terminal Native")
	require.NotContains(t, m.View(), "48;")
	for line := range strings.SplitSeq(view, "\n") {
		require.Equal(t, strings.Contains(line, "Mocha"), strings.Contains(line, "✓"))
	}
	key("j")
	require.Zero(t, m.themeCursor)
	key("k")
	press(m, tea.KeyDown, tea.KeyEsc)
	require.Equal(t, original, m.View())
	key("t")
	press(m, tea.KeyUp, tea.KeyEnter)
	require.Equal(t, ViewList, m.CurrentView)
	require.Equal(t, "terminal-native", m.themeID)
	require.NotContains(t, m.View(), "48;")
	key("t")
	require.Contains(t, ansi.Strip(m.View()), "▸ Terminal Native")
	key("j")
	require.Contains(t, m.View(), "48;2;30;30;46")
	key("r")
	key("s")
	m.Update(runResult{name: "Sample"})
	press(m, tea.KeySpace, tea.KeyEsc)
	require.Equal(t, ViewList, m.CurrentView)
	require.Equal(t, "Finished: Sample", m.InfoMsg)
	require.NotContains(t, m.View(), "48;")
	require.Equal(t, 20, m.SelectedIndex)
	require.Equal(t, offset, m.ScrollOffset)
	require.Len(t, editor.Changes(), 1)
	require.Equal(t, before, table.text)
	require.Equal(t, defaultThemeID, NewModel(editor).themeID)
}

func TestThemeSelectorLayout(t *testing.T) {
	editor, err := cron.Open(&testTable{}, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	m.styles = newStyles(colorRenderer(), mocha())
	require.NotContains(t, m.View(), "Themes")
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("t")})
	require.Equal(t, ViewThemes, m.CurrentView)
	for _, profile := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.Ascii} {
		m.styles.renderer.SetColorProfile(profile)
		for _, width := range []int{30, 36, 48, 49, 80} {
			m.Update(tea.WindowSizeMsg{Width: width, Height: 10})
			for range builtinThemes() {
				title, body, visible := m.panel()
				require.True(t, visible)
				require.Contains(t, title, "/9")
				require.Contains(t, body, "▸")
				require.Contains(t, body, "Esc")
				require.LessOrEqual(t, lipgloss.Width(body), width-6)
				if profile == termenv.Ascii {
					require.Equal(t, ansi.Strip(body), body)
					require.NotContains(t, body, "●")
				}
				press(m, tea.KeyDown)
			}
		}
	}
	press(m, tea.KeyUp)
	m.Update(tea.WindowSizeMsg{Width: 20, Height: 8})
	press(m, tea.KeyEnter, tea.KeyEsc)
	require.Equal(t, ViewList, m.CurrentView)
	require.Equal(t, defaultThemeID, m.themeID)
}
