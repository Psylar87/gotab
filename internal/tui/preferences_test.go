package tui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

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
	require.FileExists(t, filepath.Join(dir, "config.toml"))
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

func TestEveryThemeThroughTOML(t *testing.T) {
	_, launch := preferenceFixture(t)
	t.Setenv("NO_COLOR", "1")
	for i, theme := range builtinThemes() {
		m := launch()
		m.openThemes()
		m.themeCursor = i
		press(m, tea.KeyEnter)
		require.Empty(t, m.themeWarning)
		require.Equal(t, theme.id, launch().themeID)
	}
}

func TestSystemTimeZoneRefreshInForm(t *testing.T) {
	_, launch := preferenceFixture(t)
	m := launch()
	m.beginForm(nil)
	zone := time.FixedZone("Test", 7200)
	m.Update(checkResult{system: zone})
	require.Equal(t, zone, m.form.zone.Location)
	require.Nil(t, m.form.zone.Display)
	require.False(t, m.editor.Dirty())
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
	settings, err := config.Load(dir)
	require.NoError(t, err)
	require.Equal(t, "future-theme", settings.Theme)
}

func TestPreferenceFailureIsNonfatal(t *testing.T) {
	dir, launch := preferenceFixture(t)
	path := filepath.Join(dir, "config.toml")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	m := launch()
	require.Contains(t, m.View(), "invalid config.toml")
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

func TestConfiguredNewJob(t *testing.T) {
	dir, launch := preferenceFixture(t)
	t.Setenv("GOTAB_THEME", "nord")
	for freq, want := range map[string]string{"daily": "45 9 * * *", "hourly": "45 * * * *", "weekly": "45 9 * * 1", "monthly": "45 9 1 * *", "reboot": "@reboot", "custom": ""} {
		text := "[scheduling]\ndefault_frequency='" + freq + "'\ndefault_time='09:45'\ntimezone='UTC'\n[editor]\nexternal_check_interval=12"
		require.NoError(t, os.WriteFile(filepath.Join(dir, "config.toml"), []byte(text), 0600))
		m := launch()
		require.Equal(t, "nord", m.themeID)
		require.Equal(t, 12*time.Second, m.settings.CheckInterval)
		m.beginForm(nil)
		require.Equal(t, want, m.form.schedule())
		require.Equal(t, time.UTC, m.form.zone.Display)
		require.False(t, m.editor.Dirty())
	}
}

func TestConfigPreservesCronAndPath(t *testing.T) {
	dir, _ := preferenceFixture(t)
	t.Setenv("GOTAB_CRON_TZ", "1")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[scheduling]\ndefault_frequency='reboot'\ntimezone='UTC'"), 0600))
	const original = "PATH=/usr/bin:/bin\n@daily echo first\nCRON_TZ=Asia/Tokyo\n@weekly echo second\n"
	table := &testTable{text: original}
	var backup string
	editor, err := cron.Open(table, func(s string) error { backup = s; return nil })
	require.NoError(t, err)
	m := NewModelWithPreferences(editor, dir)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	require.Nil(t, m.Jobs[1].Zone.Display)
	require.Equal(t, "Asia/Tokyo", m.Jobs[1].Zone.Location.String())
	fixed := time.FixedZone("Test", 3600)
	m.Update(checkResult{system: fixed})
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	next, err := previewNext(m.Jobs[0], now)
	require.NoError(t, err)
	require.Equal(t, "23:00 UTC", next.Format("15:04 MST"))
	press(m, tea.KeyEnter, tea.KeyEnter)
	require.False(t, editor.Dirty())
	pathKeysTest(t, m, "p", "J", "s", tea.KeyEnter, "u")
	require.Contains(t, m.View(), "1 PATH change")
	require.Equal(t, original, table.text)
	pathKeysTest(t, m, "s", tea.KeyEnter)
	require.Equal(t, original, backup)
	require.Equal(t, "PATH=/bin:/usr/bin\n@daily echo first\nCRON_TZ=Asia/Tokyo\n@weekly echo second\n", table.text)
}
