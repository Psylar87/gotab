package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/require"
)

func preferenceFixture(t *testing.T) (string, func() *Model) {
	t.Helper()
	t.Setenv("GOTAB_THEME", "")
	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, 0700))
	return dir, func() *Model {
		editor, err := cron.Open(&testTable{}, func(string) error {
			t.Fatal("theme selection attempted a crontab backup")
			return nil
		})
		require.NoError(t, err)
		m := NewModelWithPreferences(editor, dir)
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		return m
	}
}

func TestSavedTheme(t *testing.T) {
	dir, launch := preferenceFixture(t)
	m := launch()
	require.Equal(t, defaultThemeID, m.themeID)
	m.openThemes()
	press(m, tea.KeyUp, tea.KeyEsc)
	require.NoFileExists(t, filepath.Join(dir, "config.json"))
	m.openThemes()
	press(m, tea.KeyUp, tea.KeyEnter)
	require.Empty(t, m.themeWarning)
	require.False(t, m.editor.Dirty())
	m = launch()
	require.Equal(t, "terminal-native", m.themeID)
	require.Empty(t, m.styles.whitespace)
	m.openThemes()
	press(m, tea.KeyDown, tea.KeyEsc)
	require.Equal(t, "terminal-native", launch().themeID)
	m.openThemes()
	press(m, tea.KeyDown, tea.KeyEnter)
	require.Equal(t, defaultThemeID, launch().themeID)
}

func TestTemporaryTheme(t *testing.T) {
	dir, launch := preferenceFixture(t)
	require.NoError(t, config.SaveTheme(dir, "nord"))
	t.Setenv("GOTAB_THEME", "dracula")
	m := launch()
	require.Equal(t, "dracula", m.themeID)
	m.openThemes()
	require.Contains(t, m.View(), "(session)")
	press(m, tea.KeyUp, tea.KeyEnter)
	require.Equal(t, "tokyo-night", m.themeID)
	require.Contains(t, m.View(), "session only")
	t.Setenv("GOTAB_THEME", "invalid")
	m = launch()
	require.Equal(t, "nord", m.themeID)
	require.Contains(t, m.View(), "Unknown GOTAB_THEME")
	t.Setenv("GOTAB_THEME", "")
	require.NoError(t, config.SaveTheme(dir, "future-theme"))
	m = launch()
	require.Equal(t, defaultThemeID, m.themeID)
	require.Contains(t, m.View(), "Unknown theme")
	id, err := config.LoadTheme(dir)
	require.NoError(t, err)
	require.Equal(t, "future-theme", id)
}

func TestPreferenceFailureIsNonfatal(t *testing.T) {
	dir, launch := preferenceFixture(t)
	path := filepath.Join(dir, "config.json")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	m := launch()
	require.Contains(t, m.View(), "invalid config.json")
	m.openThemes()
	press(m, tea.KeyUp, tea.KeyEnter)
	require.Equal(t, ViewList, m.CurrentView)
	require.Equal(t, "terminal-native", m.themeID)
	require.Contains(t, m.View(), "Theme not saved")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "{", string(data))
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	require.Equal(t, ViewAdd, m.CurrentView)
}
