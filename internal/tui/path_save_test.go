package tui

import (
	"os"
	"strings"
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestDashboardPathSave(t *testing.T) {
	const text = "PATH=/usr/bin:/bin\n@daily first\n"
	table := &testTable{text: text}
	var backups []string
	e, err := cron.Open(table, func(s string) error { backups = append(backups, s); return nil })
	require.NoError(t, err)
	m := sizedModel(e)
	pathKeysTest(t, m, "p", "J", "s", tea.KeyEnter)
	require.Equal(t, ViewList, m.CurrentView)
	require.Contains(t, m.View(), "Unsaved changes: 1")
	pathKeysTest(t, m, "u")
	view := ansi.Strip(m.View())
	for _, label := range []string{"Modified · PATH", "Line 1", "1 PATH change", "PATH=/usr/bin:/bin", "PATH=/bin:/usr/bin", "Affects", "1 job", "Priority changed"} {
		require.Contains(t, view, label)
	}
	pathKeysTest(t, m, "s")
	require.Equal(t, ViewConfirm, m.CurrentView)
	require.Contains(t, m.ConfirmMessage, "including PATH")
	pathKeysTest(t, m, tea.KeyEsc)
	require.Equal(t, text, table.text)
	require.Empty(t, backups)
	pathKeysTest(t, m, tea.KeySpace, "u")
	require.Contains(t, m.View(), "1 PATH change · 1 job change")
	require.Contains(t, m.View(), "Paused")
	pathKeysTest(t, m, "s", tea.KeyEnter)
	require.Equal(t, []string{text}, backups)
	require.Contains(t, table.text, "PATH=/bin:/usr/bin\n")
	require.False(t, e.Dirty())
	pathKeysTest(t, m, "u")
	require.Contains(t, m.View(), "No pending changes")
}

func TestPathResetConfirmationAndReload(t *testing.T) {
	m := globalFixture(t, "PATH=/bin\n@daily first\n")
	pathKeysTest(t, m, "R", tea.KeyEnter, "u")
	require.Contains(t, m.View(), "Deleted · PATH")
	require.Contains(t, m.View(), "System default")
	require.Contains(t, m.View(), "default may omit")
	pathKeysTest(t, m, tea.KeyEsc, "s")
	require.Equal(t, ViewConfirm, m.CurrentView)
	pathKeysTest(t, m, tea.KeyEsc, "i", tea.KeyEnter)
	require.False(t, m.editor.Dirty())
	require.Zero(t, m.pendingCount())
}

func TestReviewRetainsStagedWarnings(t *testing.T) {
	m := globalFixture(t, "PATH=/bin\n@daily example\n")
	dir := m.paths.home + "/tools"
	require.NoError(t, os.Mkdir(dir, 0700))
	require.NoError(t, os.Chmod(dir, 0770))
	pathKeysTest(t, m, "a", "~/tools", tea.KeyEnter, tea.KeyEnter, "s", tea.KeyEnter)
	require.Equal(t, ViewList, m.CurrentView)
	require.NoError(t, os.Chmod(dir, 0700))
	pathKeysTest(t, m, "u")
	// Temporary directory lengths vary by OS; the warning may wrap mid-word.
	var lines string
	for _, row := range m.reviewRows {
		lines += strings.TrimPrefix(ansi.Strip(row), "  ")
	}
	require.Contains(t, lines, "Group-writable directory")
	require.Contains(t, lines, "Group members may add or replace programs")
	require.ErrorContains(t, m.editor.Save(), "checks changed")
	require.True(t, m.editor.Dirty())
}
