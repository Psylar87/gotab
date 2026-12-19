package tui

import (
	"errors"
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/require"
)

func pollResult(t *testing.T, m *Model) tea.Msg {
	t.Helper()
	_, check := m.Update(checkTick{})
	require.NotNil(t, check)
	return check()
}

func TestExternalRemovalKeepsDraftUntilConfirmedReload(t *testing.T) {
	table := &testTable{text: "@daily original\n"}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	key := func(key string) { m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}) }
	press(m, tea.KeySpace)
	table.text = ""
	_, next := m.Update(pollResult(t, m))
	require.NotNil(t, next)
	require.Equal(t, ViewConflict, m.CurrentView)
	require.Contains(t, m.View(), "discard your unsaved changes")
	press(m, tea.KeyEsc)
	m.Update(pollResult(t, m))
	require.Equal(t, ViewList, m.CurrentView)
	require.Contains(t, m.View(), "External changes detected")
	require.Contains(t, m.View(), "Unsaved changes")
	key("s")
	require.Equal(t, ViewConflict, m.CurrentView)
	key("i")
	require.Equal(t, ViewConfirm, m.CurrentView)
	press(m, tea.KeyEsc)
	require.True(t, editor.Dirty())
	require.True(t, m.Jobs[0].Stopped)
	stale := pollResult(t, m)
	key("i")
	press(m, tea.KeyEnter)
	m.Update(stale)
	require.Empty(t, m.Jobs)
	require.False(t, editor.Dirty())
	require.NotContains(t, m.View(), "External changes detected")
	require.Equal(t, ViewList, m.CurrentView)
}

func TestExternalChangeDuringForm(t *testing.T) {
	table := &testTable{text: "@daily original\n"}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	press(m, tea.KeyEnter)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("X")})
	table.text = "@weekly replacement\n"
	m.Update(pollResult(t, m))
	require.Equal(t, ViewEdit, m.CurrentView)
	require.Contains(t, m.View(), "External changes detected")
	press(m, tea.KeyEnter)
	require.Equal(t, "originalX", m.Jobs[0].Name)
	require.True(t, editor.Dirty())
	table.text = "@daily original\n"
	m.Update(pollResult(t, m))
	require.False(t, m.external.changed)
	require.True(t, editor.Dirty())
}

func TestSaveConflictRejectsOlderCheck(t *testing.T) {
	table := &testTable{text: "@daily original\n"}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	press(m, tea.KeySpace)
	stale := pollResult(t, m)
	prepareSaveConfirm(m)
	table.text = "@weekly replacement\n"
	press(m, tea.KeyEnter)
	m.Update(stale)
	require.True(t, m.external.changed)
	require.True(t, editor.Dirty())
	require.Equal(t, "@weekly replacement\n", table.text)
	m.Update(checkResult{generation: m.external.generation, err: errors.New("access denied")})
	require.Contains(t, m.View(), "Check failed")
	require.True(t, m.external.changed)
	m.Update(pollResult(t, m))
	require.NotContains(t, m.View(), "Check failed")
	require.True(t, m.external.changed)
}
