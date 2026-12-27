package tui

import (
	"os"
	"strings"
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/pathlist"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func jobFormFixture(t *testing.T, text string) *Model {
	t.Helper()
	table := &testTable{text: text}
	e, err := cron.Open(table, func(string) error { t.Fatal("unexpected backup"); return nil })
	require.NoError(t, err)
	t.Cleanup(func() { require.Equal(t, text, table.text) })
	m := sizedModel(e)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return m
}

func TestJobPathNewForm(t *testing.T) {
	m := jobFormFixture(t, "PATH=/bin\n@daily first\nPATH=/usr/bin:/bin\n")
	pathKeysTest(t, m, "n", "New job", tea.KeyTab, "backup%input", tea.KeyTab, tea.KeyEnter)
	require.Contains(t, m.View(), "Copy inherited PATH")
	require.Contains(t, m.View(), "/usr/bin:/bin")
	pathKeysTest(t, m, tea.KeyEnter, "J", "s")
	require.Contains(t, m.View(), "Review Job PATH")
	require.Contains(t, m.View(), "Search order changed")
	require.Contains(t, m.View(), "/bin:/usr/bin")
	pathKeysTest(t, m, tea.KeyEnter)
	require.Equal(t, ViewAdd, m.CurrentView)
	require.Contains(t, m.View(), "Custom · 2 directories")
	require.False(t, m.editor.Dirty())
	pathKeysTest(t, m, tea.KeyEnter)
	require.Equal(t, ViewList, m.CurrentView)
	require.Len(t, m.Jobs, 2)
	require.Equal(t, "export PATH='/bin:/usr/bin'; backup%input", m.Jobs[1].NativeCommand())
	require.Empty(t, m.pathChanges)
	pathKeysTest(t, m, "u")
	require.Contains(t, ansi.Strip(m.View()), "/bin:/usr/bin")
	pathKeysTest(t, m, tea.KeyEsc, tea.KeyEnter, tea.KeyTab, tea.KeyTab, tea.KeyEnter)
	require.Equal(t, pathList, m.paths.screen)
	require.Contains(t, m.View(), "Restore inheritance")
	pathKeysTest(t, m, "R", tea.KeyEnter, tea.KeyEnter)
	require.Empty(t, m.Jobs[1].CustomPath)
	require.Equal(t, "backup%input", m.Jobs[1].Command)
}

func TestJobPathImportAndCancel(t *testing.T) {
	m := jobFormFixture(t, "@daily task\n")
	// On merged-/usr systems /bin aliases /usr/bin, disabling the second row.
	t.Setenv("PATH", t.TempDir()+":/usr/bin:/bad%input")
	pathKeysTest(t, m, tea.KeyEnter, tea.KeyTab, tea.KeyTab, tea.KeyEnter)
	require.Contains(t, m.View(), "/usr/bin:/bin (assumed)")
	pathKeysTest(t, m, "j", tea.KeyEnter, "s")
	require.Equal(t, pathList, m.paths.screen)
	require.NotEmpty(t, m.paths.problem)
	pathKeysTest(t, m, "a", "/bad%input", tea.KeyEnter)
	require.Contains(t, m.paths.problem, "%")
	pathKeysTest(t, m, tea.KeyEsc, "i", "j", "j", tea.KeySpace)
	require.Zero(t, m.paths.imports.count)
	pathKeysTest(t, m, "k", tea.KeySpace)
	require.Equal(t, 1, m.paths.imports.count)
	pathKeysTest(t, m, tea.KeyEnter, tea.KeyEnter, "s", tea.KeyEnter)
	require.Equal(t, pathStage, m.paths.screen)
	require.Contains(t, m.View(), "y Apply")
	pathKeysTest(t, m, "y")
	require.Equal(t, "/usr/bin", m.form.customPath())
	pathKeysTest(t, m, tea.KeyEsc)
	require.False(t, m.editor.Dirty())
	require.Empty(t, m.Jobs[0].CustomPath)
}

func TestJobPathLimitsAndCancellation(t *testing.T) {
	for _, text := range []string{"SHELL=/bin/fish\n@daily example\n", "unknown line\n@daily example\n", "# gotab-path: bad\n@daily example\n"} {
		m := jobFormFixture(t, text)
		pathKeysTest(t, m, tea.KeyEnter, tea.KeyTab, tea.KeyTab, tea.KeyEnter)
		require.Equal(t, ViewEdit, m.CurrentView)
		require.NotEmpty(t, m.form.problem)
		require.False(t, m.editor.Dirty())
	}
	m := jobFormFixture(t, "PATH=\n@daily example\n")
	pathKeysTest(t, m, tea.KeyEnter, tea.KeyTab, tea.KeyTab, tea.KeyEnter)
	require.Contains(t, m.View(), "▸ Start empty")
	pathKeysTest(t, m, tea.KeyEnter, "a", "/usr/bin:/bin", tea.KeyEnter, tea.KeyEnter)
	require.Equal(t, "/usr/bin:/bin", m.paths.draft.Value)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
	require.NotNil(t, cmd)
	pathKeysTest(t, m, tea.KeyEsc, tea.KeyEnter)
	m.Update(cmd())
	require.Equal(t, ViewEdit, m.CurrentView)
	require.Nil(t, m.form.path)
	require.False(t, m.editor.Dirty())
}

func TestJobPathRecheckAndExternalChange(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, 0700))
	m := jobFormFixture(t, "PATH="+dir+"\n@daily example\n")
	pathKeysTest(t, m, tea.KeyEnter, tea.KeyTab, tea.KeyTab, tea.KeyEnter, tea.KeyEnter, "s")
	require.Equal(t, pathStage, m.paths.screen)
	require.NoError(t, os.Chmod(dir, 0770))
	pathKeysTest(t, m, tea.KeyEnter)
	require.Contains(t, m.paths.problem, "Review again")
	require.Nil(t, m.form.path)
	pathKeysTest(t, m, tea.KeyEnter)
	require.Equal(t, ViewEdit, m.CurrentView)
	m.external.changed = true
	pathKeysTest(t, m, tea.KeyEnter)
	require.Contains(t, m.form.problem, "externally")
	require.False(t, m.editor.Dirty())
}

func TestJobPathRestoreUnsafeOverride(t *testing.T) {
	dir := t.TempDir()
	m := jobFormFixture(t, "PATH=/usr/bin:/bin\n@daily example\n")
	j := m.Jobs[0]
	result, err := pathlist.Check([]string{dir})
	require.NoError(t, err)
	require.NoError(t, m.editor.PutWithPath(j.ID, j.Name, j.Command, j.Schedule, result))
	m.ReloadJobs()
	require.NoError(t, os.Chmod(dir, 0777))
	pathKeysTest(t, m, tea.KeyEnter, tea.KeyTab, tea.KeyTab, tea.KeyEnter)
	require.Contains(t, m.paths.problem, "world-writable")
	require.Contains(t, m.View(), "Restore inheritance")
	pathKeysTest(t, m, "R", tea.KeyEnter, tea.KeyEnter)
	require.Equal(t, ViewList, m.CurrentView)
	require.False(t, m.editor.Dirty())
}

func TestJobPathScreensFit(t *testing.T) {
	m := jobFormFixture(t, "PATH=/usr/bin:/bin\n@daily task\n")
	pathKeysTest(t, m, tea.KeyEnter, tea.KeyTab, tea.KeyTab, tea.KeyEnter)
	for _, key := range []string{"", "enter", "s"} {
		if key == "enter" {
			pathKeysTest(t, m, tea.KeyEnter)
		} else if key != "" {
			pathKeysTest(t, m, key)
		}
		for _, theme := range builtinThemes() {
			m.applyTheme(theme.palette)
			for _, size := range [][2]int{{30, 15}, {40, 18}, {80, 24}, {140, 40}} {
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				_, body, ok := m.panel()
				require.True(t, ok, body)
				require.LessOrEqual(t, lipgloss.Width(body), size[0]-6, body)
				require.Contains(t, strings.TrimSpace(ansi.Strip(body)), "Esc")
			}
		}
	}
}
