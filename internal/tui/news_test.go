package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Psylar87/gotab/internal/release"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestNewsLaunchAndOptOut(t *testing.T) {
	dir, launch := preferenceFixture(t)
	notes, err := release.Current()
	require.NoError(t, err)
	build := "v" + notes.Version
	m := launch()
	m.ReleaseOnLaunch("dev", true)
	require.Nil(t, m.news)
	require.NoFileExists(t, filepath.Join(dir, "state.toml"))
	m.ReleaseOnLaunch(build, false)
	require.Nil(t, m.news)
	oldState := func() {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "state.toml"), []byte(`last_seen_version = "0.2.2"`), 0600))
	}
	oldState()
	m.ReleaseOnLaunch(build, true)
	require.NotNil(t, m.news)
	press(m, tea.KeySpace, tea.KeyEsc)
	require.Nil(t, m.news)
	m = launch()
	require.True(t, m.settings.ShowWhatsNew)
	m.ReleaseOnLaunch(build, true)
	require.Nil(t, m.news)
	pathKeysTest(t, m, "w", tea.KeySpace, tea.KeyEnter)
	require.Nil(t, m.news)
	oldState()
	m = launch()
	require.False(t, m.settings.ShowWhatsNew)
	m.ReleaseOnLaunch(build, true)
	require.Nil(t, m.news)
	pathKeysTest(t, m, "w")
	require.Contains(t, ansi.Strip(m.View()), "Popups off")
	press(m, tea.KeyEnter)
	require.False(t, launch().settings.ShowWhatsNew)
}

func TestNewsModalIsolationAndResize(t *testing.T) {
	m := jobFormFixture(t, "@daily example\n")
	m.InfoMsg = "Finished: example"
	pathKeysTest(t, m, "w")
	for _, key := range []string{"r", "q", "p", "d", "n", "s", "t", "?", "i", "b", "l", "w"} {
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		require.Nil(t, cmd)
		require.NotNil(t, m.news)
		require.Equal(t, ViewList, m.CurrentView)
	}
	require.False(t, m.editor.Dirty())
	require.Equal(t, "Finished: example", m.InfoMsg)
	for _, theme := range builtinThemes() {
		m.styles = newStyles(colorRenderer(), theme.palette)
		for _, size := range [][2]int{{80, 24}, {120, 36}, {49, 17}, {30, 10}} {
			m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			view := ansi.Strip(m.View())
			require.Contains(t, view, "What's New")
			require.Equal(t, size[1], lipgloss.Height(view))
			for _, line := range strings.Split(view, "\n") {
				require.Equal(t, size[0], lipgloss.Width(line))
			}
			if size[0] >= 80 {
				for _, item := range m.news.notes.Highlights {
					require.Contains(t, view, item.Title)
				}
			}
		}
	}
	require.Contains(t, m.View(), "Scroll")
	press(m, tea.KeyDown)
	require.NotZero(t, m.news.offset)
	m.Update(tea.WindowSizeMsg{Width: 20, Height: 5})
	press(m, tea.KeySpace, tea.KeyEnter)
	require.NotNil(t, m.news)
	press(m, tea.KeyEsc)
	require.Nil(t, m.news)
}

func TestNewsFooterSpacing(t *testing.T) {
	m := jobFormFixture(t, "@daily example\n")
	m.openNews()
	for _, size := range []struct{ height, gap int }{{36, 1}, {24, 1}, {23, 0}} {
		m.Update(tea.WindowSizeMsg{Width: 80, Height: size.height})
		view := ansi.Strip(m.View())
		require.NotContains(t, view, "↑↓ Scroll")
		_, after, found := strings.Cut(view, "after future updates")
		require.True(t, found)
		between, _, found := strings.Cut(after, "Space Toggle")
		require.True(t, found)
		require.Equal(t, size.gap+1, strings.Count(between, "\n"))
	}
}

func TestNewsReadOnlyConfig(t *testing.T) {
	dir, launch := preferenceFixture(t)
	m := launch()
	require.NoError(t, os.Chmod(filepath.Join(dir, "config.toml"), 0400))
	pathKeysTest(t, m, "w", tea.KeySpace, tea.KeyEnter)
	require.Contains(t, ansi.Strip(m.View()), "Can't save")
	press(m, tea.KeyEsc)
	require.True(t, launch().settings.ShowWhatsNew)
}
