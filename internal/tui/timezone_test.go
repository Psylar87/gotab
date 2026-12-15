package tui

import (
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestZonedDashboard(t *testing.T) {
	t.Setenv("GOTAB_CRON_TZ", "1")
	table := &testTable{text: "TZ=America/Chicago\nCRON_TZ=Asia/Tokyo\n@daily first\nCRON_TZ=Unknown/Zone\n@daily second\n"}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := NewModel(editor)
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 30})
	view := func() string { return ansi.Strip(m.View()) }
	require.Contains(t, view(), "Asia/Tokyo (JST)")
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	require.Contains(t, view(), "Preview TZ")
	require.Contains(t, view(), "TZ applies to the command")
	press(m, tea.KeyEsc, tea.KeyDown)
	require.Contains(t, view(), "Invalid CRON_TZ")
	require.NotContains(t, view(), "Asia/Tokyo")
	for height := 12; height <= 30; height++ {
		m.Update(tea.WindowSizeMsg{Width: 72, Height: height})
		require.Contains(t, view(), "second")
	}
	require.False(t, editor.Dirty())
}
