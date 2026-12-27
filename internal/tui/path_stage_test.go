package tui

import (
	"os"
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func globalFixture(t *testing.T, text string) *Model {
	t.Helper()
	f := &testTable{text: text}
	e, err := cron.Open(f, func(string) error { t.Fatal("unexpected backup"); return nil })
	require.NoError(t, err)
	m := sizedModel(e)
	if cmd := m.openGlobalPaths(t.TempDir()); cmd != nil {
		m.Update(cmd())
	}
	t.Cleanup(func() { require.Equal(t, text, f.text) })
	return m
}

func TestStagePathScope(t *testing.T) {
	m := globalFixture(t, "@daily first\nPATH=/usr/bin:/bin\n@daily second\n# gotab: 550e8400-e29b-41d4-a716-446655440001 Sleeping\n# gotab-paused: @daily backup\nPATH=/bin\n@daily third")
	require.Equal(t, pathScopes, m.paths.screen)
	pathKeysTest(t, m, "j", tea.KeyEnter, "J", "s")
	require.Equal(t, pathStage, m.paths.screen)
	plain := ansi.Strip(m.View())
	for _, text := range []string{"second", "Paused · Sleeping", "2 jobs", "Priority changed", "PATH=/bin:/usr/bin"} {
		require.Contains(t, plain, text)
	}
	for _, text := range []string{"first", "third"} {
		require.NotContains(t, plain, text)
	}
	require.False(t, m.editor.Dirty())
	pathKeysTest(t, m, tea.KeyEsc, "s", tea.KeyEnter)
	require.Equal(t, ViewList, m.CurrentView)
	require.True(t, m.editor.Dirty())
	require.ErrorContains(t, m.editor.Save(), "preview-only")
	for i, want := range []string{"", "/bin:/usr/bin", "/bin:/usr/bin", "/bin"} {
		env, err := m.editor.Environment(m.Jobs[i].ID)
		require.NoError(t, err)
		require.Equal(t, want, env["PATH"])
	}
	pathKeysTest(t, m, "p", "j", tea.KeyEnter)
	require.Equal(t, "/bin:/usr/bin", m.paths.draft.Value)
}

func TestStageAssumedPath(t *testing.T) {
	m := globalFixture(t, "@daily first\n")
	require.Contains(t, m.View(), "System default (assumed)")
	pathKeysTest(t, m, "s", tea.KeyEsc)
	require.False(t, m.editor.Dirty())
	pathKeysTest(t, m, "p", "d", tea.KeyEnter)
	require.Equal(t, pathRemove, m.paths.screen)
	require.Contains(t, m.View(), "common system commands")
	pathKeysTest(t, m, "y", "s")
	require.Contains(t, m.View(), "/usr/bin removed")
	require.Contains(t, m.View(), "default may differ")
	pathKeysTest(t, m, tea.KeyEsc, "d", "y", "s")
	require.Contains(t, m.paths.problem, "at least one")
	require.False(t, m.editor.Dirty())
}

func TestStageResetAndConflicts(t *testing.T) {
	m := globalFixture(t, "PATH=/bin\n@daily first\n")
	pathKeysTest(t, m, "R")
	require.Contains(t, m.View(), "Restore system default")
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotNil(t, cmd)
	pathKeysTest(t, m, tea.KeyEsc)
	m.Update(cmd())
	require.False(t, m.editor.Dirty())
	pathKeysTest(t, m, "R")
	m.external.changed = true
	pathKeysTest(t, m, tea.KeyEnter)
	require.Contains(t, m.paths.problem, "externally")
	m.external.changed = false
	pathKeysTest(t, m, "R", tea.KeyEnter)
	require.Zero(t, m.editor.PathScopes()[0].Line)
}

func TestStageRecheck(t *testing.T) {
	m := globalFixture(t, "PATH=/bin\n@daily example")
	dir := m.paths.home + "/tools"
	require.NoError(t, os.Mkdir(dir, 0700))
	pathKeysTest(t, m, "a", "~/tools", tea.KeyEnter, "s")
	require.NoError(t, os.Chmod(dir, 0770))
	pathKeysTest(t, m, tea.KeyEnter)
	require.Contains(t, m.paths.problem, "Review again")
	require.False(t, m.editor.Dirty())
	require.NoError(t, os.Chmod(dir, 0777))
	pathKeysTest(t, m, tea.KeyEnter)
	require.Contains(t, m.paths.problem, "world-writable")
	require.False(t, m.editor.Dirty())
}

func TestPathStageLayouts(t *testing.T) {
	m := globalFixture(t, "@daily example\nPATH=/usr/bin:/bin\n@daily other\n")
	for _, keys := range [][]any{nil, {"j", tea.KeyEnter}, {"d"}, {tea.KeyEsc, "J", "s"}} {
		pathKeysTest(t, m, keys...)
		for _, size := range [][2]int{{30, 10}, {42, 16}, {60, 20}, {80, 24}, {140, 40}} {
			m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			_, body, ok := m.panel()
			require.True(t, ok, body)
			require.LessOrEqual(t, lipgloss.Width(body), size[0]-6, body)
		}
	}
}
