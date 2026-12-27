package tui

import (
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
	for _, label := range []string{"Modified · PATH · line 1", "PATH=/usr/bin:/bin", "PATH=/bin:/usr/bin", "1 job in the draft"} {
		require.Contains(t, view, label)
	}
	pathKeysTest(t, m, "s")
	require.Equal(t, ViewConfirm, m.CurrentView)
	require.Contains(t, m.ConfirmMessage, "including PATH")
	pathKeysTest(t, m, tea.KeyEsc)
	require.Equal(t, text, table.text)
	require.Empty(t, backups)
	pathKeysTest(t, m, tea.KeySpace, "u")
	require.Contains(t, m.View(), "2 changes")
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
	pathKeysTest(t, m, tea.KeyEsc, "s")
	require.Equal(t, ViewConfirm, m.CurrentView)
	pathKeysTest(t, m, tea.KeyEsc, "i", tea.KeyEnter)
	require.False(t, m.editor.Dirty())
	require.Zero(t, m.pendingCount())
}
