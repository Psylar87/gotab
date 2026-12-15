package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

type testTable struct {
	text string
	err  error
}

func TestBackupDashboard(t *testing.T) {
	const path = "/Users/example/New-Setup/scripts/backup.zsh"
	table := &testTable{text: "0 0,10 * * * " + path + " && echo 'Backup completed for the day' >> /var/tmp/backup.log\n"}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := NewModel(editor)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	view := ansi.Strip(m.View())
	require.Equal(t, "backup.zsh", m.GetSelectedJob().Name)
	require.Equal(t, 1, strings.Count(view, path))
	require.Contains(t, view, "/var/tmp/backup.log")
	require.Contains(t, view, "Runs every day at 12:00 AM and 10:00 AM")
	require.Contains(t, view, "Space Pause")
	require.False(t, editor.Dirty())
	press(m, tea.KeySpace)
	view = ansi.Strip(m.View())
	require.Contains(t, view, "Space Resume")
	require.Contains(t, view, "○ Paused")
	for _, size := range [][2]int{{40, 15}, {80, 24}, {155, 38}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		view = m.View()
		require.Contains(t, view, "backup.zsh")
		require.Equal(t, size[0], lipgloss.Width(view))
		require.Equal(t, size[1], lipgloss.Height(view))
	}
}

func (t *testTable) Read() (string, error) { return t.text, nil }

func (t *testTable) Install(text string) error {
	if t.err == nil {
		t.text = text
	}
	return t.err
}

func TestDeleteLastJobAndRetrySave(t *testing.T) {
	const original = "# keep\n@daily echo test\n"
	table := &testTable{text: original, err: errors.New("permission denied")}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := NewModel(editor)
	confirm := func(key rune) {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{key}})
		require.Equal(t, ViewConfirm, m.CurrentView)
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	confirm('d')
	require.Empty(t, m.Jobs)
	require.Contains(t, m.View(), "Unsaved changes")
	require.Equal(t, original, table.text)
	confirm('s')
	require.Contains(t, m.View(), "permission denied")
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 32})
	require.Contains(t, m.View(), "permission denied")
	table.err = nil
	confirm('s')
	require.Equal(t, "# keep\n", table.text)
	require.NotContains(t, m.View(), "Unsaved changes")
}

func TestUnicodeDashboardResizePreservesSelection(t *testing.T) {
	table := &testTable{text: strings.Repeat("@daily echo repeated\n", 50)}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	require.NoError(t, editor.Put("", "同步 e\u0301", "echo 終了", "@weekly"))
	m := NewModel(editor)
	m.SelectedIndex = len(m.Jobs) - 1
	id := m.GetSelectedJob().ID
	for _, size := range [][2]int{{100, 30}, {40, 15}, {20, 7}, {80, 24}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		view := ansi.Strip(m.View())
		if size[0] < 30 {
			require.Contains(t, view, "Enlarge terminal")
			continue
		}
		require.Equal(t, size[1], lipgloss.Height(view))
		for _, line := range strings.Split(view, "\n") {
			require.Equal(t, size[0], lipgloss.Width(line), line)
		}
		require.Contains(t, view, "▸ + 同步 e\u0301")
		require.Equal(t, id, m.GetSelectedJob().ID)
	}
}
