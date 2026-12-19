package tui

import (
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/require"
)

func press(m *Model, keys ...tea.KeyType) {
	for _, key := range keys {
		m.Update(tea.KeyMsg{Type: key})
	}
}

func TestScheduleBuilder(t *testing.T) {
	table := &testTable{}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := NewModel(editor)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	for _, text := range []string{"Database Backup", "/usr/local/bin/backup.sh"} {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text), Paste: true})
		press(m, tea.KeyTab)
	}
	view := m.View()
	require.Contains(t, view, "╭─ Create Job")
	require.Contains(t, view, "◉ Daily")
	require.Contains(t, view, "Runs every day at 2:00 AM")
	require.Equal(t, 80, lipgloss.Width(view))
	require.Equal(t, 24, lipgloss.Height(view))
	press(m, tea.KeyDown, tea.KeyDown, tea.KeyTab, tea.KeyDown, tea.KeyTab, tea.KeyDown)
	require.Contains(t, m.View(), "Runs every Tuesday at 3:00 AM")
	press(m, tea.KeyEnter)
	require.Len(t, m.Jobs, 1)
	require.Equal(t, "0 3 * * 2", m.Jobs[0].Schedule)
	require.Equal(t, "/usr/local/bin/backup.sh", m.Jobs[0].Command)
	require.Empty(t, table.text)
	require.Contains(t, m.View(), "Unsaved changes")
}

func TestEditKeepsOriginalExpression(t *testing.T) {
	for _, schedule := range []string{"@daily", "@reboot", "*/5  1-6 * * 1-5", "0 2 * * *", "0 0 * * 7", "15\t8 * * MON-FRI"} {
		table := &testTable{text: schedule + " echo 'a\tb'  \n"}
		editor, err := cron.Open(table, func(string) error { return nil })
		require.NoError(t, err)
		m := sizedModel(editor)
		press(m, tea.KeyEnter, tea.KeyEnter)
		require.False(t, editor.Dirty(), schedule)
	}
}
